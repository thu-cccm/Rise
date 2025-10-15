package biz

import (
	"context"
	"errors"
	"fmt"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
)

type RegistryType string

const (
	RegistryTypeHarbor RegistryType = "harbor"
	RegistryTypeSWR    RegistryType = "swr"
	RegistryTypeJFrog  RegistryType = "jfrog"
)

type AesKey []byte

var PasswordKey AesKey = []byte("life_is_patience")

type ListRegistryParams struct {
	/* RecycleParams Required */
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
	/* RecycleParams Required */

	Name      *wrappers.StringValue
	IsEnabled *wrappers.BoolValue
}

type Registry struct {
	ID                 int64
	UUID               uuid.UUID
	Name               string       `validate:"required,alias_name"`
	Type               RegistryType `validate:"required,oneof=harbor swr jfrog"`
	Domain             string       `validate:"required,domain"`
	IsDeleted          bool
	IsEnabled          bool
	InsecureSkipVerify bool
	CreatedAt          time.Time
	Edges              RegistryEdges
}

type RegistryEdges struct {
	Repositories []*Repository
	Images       []*Image
}

type RegistryBaseInfoVo struct {
	UUID               uuid.UUID `validate:"required"`
	Name               string    `validate:"required,alias_name"`
	Domain             string    `validate:"required,domain"`
	InsecureSkipVerify bool
	IsEnabled          bool
}

type ExistRegistryParams struct {
	Name string `validate:"required,alias_name"`
}

type ListProjectParams struct {
	RegistryUuid string `validate:"required"`
	SecretUuid   string `validate:"required"`
}

type ListOCIRepositoryParams struct {
	RegistryUuid string `validate:"required"`
	SecretUuid   string `validate:"required"`
	ProjectName  string `validate:"required"`
}

type RegistryRepo interface {
	Create(ctx context.Context, registry *Registry) error
	Update(ctx context.Context, bizRegistry *Registry) error
	Detail(ctx context.Context, uuid uuid.UUID) (*Registry, error)
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Total(ctx context.Context, params *ListRegistryParams) (int, error)
	List(ctx context.Context, params *ListRegistryParams, page *kit.PageRequest) ([]*Registry, error)
	Delete(ctx context.Context, uuid uuid.UUID) error
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*Registry, error)
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
}

type RegistryUsecase struct {
	repo          RegistryRepo
	secretUsecase *SecretUsecase
	ociFactory    OCIFactory
	handleError   *cerrors.HandleError
	log           *log.Helper
}

func NewRegistryUsecase(repo RegistryRepo, secretUsecase *SecretUsecase, ociFactory OCIFactory, logger log.Logger) *RegistryUsecase {
	return &RegistryUsecase{
		repo:          repo,
		secretUsecase: secretUsecase,
		ociFactory:    ociFactory,
		log:           kit.LogHelper(logger),
		handleError:   cerrors.NewHandleError(logger),
	}
}

func (r *RegistryUsecase) GenerateUUID(name string) uuid.UUID {
	return kit.GeneratorUUID(name)
}

func (r *RegistryUsecase) Create(ctx context.Context, registry *Registry) (*Registry, error) {
	if err := kit.Validate(registry); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	exist, err := r.Exist(ctx, &ExistRegistryParams{Name: registry.Name})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if exist {
		return nil, r.handleError.ErrAlreadyExists(ctx, fmt.Errorf("name=%s", registry.Name))
	}

	uuid := r.GenerateUUID(registry.Name)
	registry.UUID = uuid
	registry.IsDeleted = false
	registry.IsEnabled = true

	if err := r.upsert(ctx, registry); err != nil {
		return nil, err
	}

	return r.repo.Detail(ctx, uuid)
}

func (r *RegistryUsecase) ChangeBaseInfo(ctx context.Context, info *RegistryBaseInfoVo) error {
	if err := kit.Validate(info); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	res, err := r.repo.Detail(ctx, info.UUID)
	if err != nil {
		return err
	}
	res.Name = info.Name
	res.Domain = info.Domain
	res.IsEnabled = info.IsEnabled
	res.InsecureSkipVerify = info.InsecureSkipVerify
	return r.upsert(ctx, res)
}

func (r *RegistryUsecase) Total(ctx context.Context, param *ListRegistryParams) (int, error) {
	if err := kit.Validate(param); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Total(ctx, param)
}

func (r *RegistryUsecase) List(ctx context.Context, param *ListRegistryParams, page *kit.PageRequest) ([]*Registry, error) {
	if err := kit.Validate(param); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.List(ctx, param, page)
}

func (r *RegistryUsecase) Delete(ctx context.Context, uuid uuid.UUID) error {
	registry, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if len(registry.Edges.Repositories) > 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("registry has repositories"))
	}
	return r.repo.Delete(ctx, uuid)
}

func (r *RegistryUsecase) Detail(ctx context.Context, uuid uuid.UUID) (*Registry, error) {
	return r.repo.Detail(ctx, uuid)
}

func (r *RegistryUsecase) Exist(ctx context.Context, params *ExistRegistryParams) (bool, error) {
	if err := kit.Validate(params); err != nil {
		return false, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Exist(ctx, r.GenerateUUID(params.Name))
}

func (r *RegistryUsecase) upsert(ctx context.Context, registry *Registry) error {
	if registry.ID > 0 {
		return r.repo.Update(ctx, registry)
	}

	return r.repo.Create(ctx, registry)
}

func (r *RegistryUsecase) ListProject(ctx context.Context, params *ListProjectParams) ([]string, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	secret, err := r.secretUsecase.Detail(ctx, uuid.MustParse(params.SecretUuid))
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	registry, err := r.repo.Detail(ctx, uuid.MustParse(params.RegistryUuid))
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	oci, err := r.ociFactory.GetOCI(registry.Type)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	return oci.GetProjects(ctx, registry, secret, "")
}

func (r *RegistryUsecase) ListRepository(ctx context.Context, params *ListOCIRepositoryParams) ([]string, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	registry, err := r.repo.Detail(ctx, uuid.MustParse(params.RegistryUuid))
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	oci, err := r.ociFactory.GetOCI(registry.Type)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	secret, err := r.secretUsecase.Detail(ctx, uuid.MustParse(params.SecretUuid))
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	return oci.GetRepositories(ctx, registry, secret, params.ProjectName)
}

/* Recycle Implementation */

func (r *RegistryUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.DetailWithEdges(ctx, uuid)
	if err != nil {
		return false
	}
	if !detail.IsDeleted {
		return false
	}
	if len(detail.Edges.Repositories) > 0 {
		return false
	}

	return true
}

func (r *RegistryUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *RegistryUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.repo.RecoverBatch(ctx, uuids)
}

func (r *RegistryUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListRegistryParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *Registry) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */
