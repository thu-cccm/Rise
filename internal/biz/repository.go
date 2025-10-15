package biz

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/kit/middleware/auth"
	"nova/internal/kit/resperms"
	"nova/internal/rpc"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

type Repository struct {
	ID            int64
	UUID          uuid.UUID
	Name          string
	AliasName     string
	Category      string
	RegistryID    int64
	SecretID      int64
	Description   string
	Type          string
	Creator       string
	WorkspaceName string
	Namespace     string
	IsDeleted     bool
	IsSynced      bool

	CreatedAt time.Time
	SyncedAt  time.Time

	Edges RepositoryEdges
}

type RepositoryEdges struct {
	Registry *Registry
	Images   []*Image
	Secret   *Secret
}

type CreateRepositoryVO struct {
	Name          string    `validate:"required,image_name"`
	AliasName     string    `validate:"required,alias_name"`
	Category      string    `validate:"required"`
	RegistryUUID  uuid.UUID `validate:"required"`
	SecretUUID    uuid.UUID `validate:"required"`
	Description   string
	Type          string `validate:"required,oneof=public tenant"`
	Creator       string `validate:"required"`
	WorkspaceName string `validate:"required_if=Type tenant"`
	Namespace     string `validate:"required_if=Type tenant"`
}

type ChangeRepositoryVO struct {
	UUID        uuid.UUID `validate:"required"`
	AliasName   string    `validate:"required,alias_name"`
	Description string
	Category    string `validate:"required"`
	SecretUUID  uuid.UUID
}

type ValidateRepositoryVO struct {
	Name         string    `validate:"required,image_name"`
	SecretUUID   uuid.UUID `validate:"required"`
	RegistryUUID uuid.UUID `validate:"required"`
}

type ListRepositoryParams struct {
	/* RecycleParams Required */
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
	/* RecycleParams Required */

	Name          *wrappers.StringValue
	Namespace     *wrappers.StringValue
	WorkspaceName *wrappers.StringValue
	Creator       *wrappers.StringValue
	Type          *wrappers.StringValue `validate:"omitempty,oneof=public tenant"`
	IsSynced      *wrappers.BoolValue
	IsEnabled     *wrappers.BoolValue
	Arch          *wrappers.StringValue `validate:"omitempty,oneof=arm64 amd64"`
	Category      *wrappers.StringValue
	TrainEnabled  *wrappers.BoolValue
	LabelUUIDs    []string `validate:"dive,uuid"`

	NamespaceList []string
}

type RepositoryRepo interface {
	Create(ctx context.Context, repository *Repository) error
	Update(ctx context.Context, repository *Repository) error
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Detail(ctx context.Context, uuid uuid.UUID) (*Repository, error)
	DetailWithImageEdges(ctx context.Context, uuid uuid.UUID) (*Repository, error)
	Total(ctx context.Context, params *ListRepositoryParams) (int, error)
	List(ctx context.Context, params *ListRepositoryParams, page *kit.PageRequest) ([]*Repository, error)
	Delete(ctx context.Context, uuid uuid.UUID) error
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*Repository, error)
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
	UpsertImagesDetail(ctx context.Context, repository *Repository, infos []ImageInfo) error
	UnSyncedAllImages(ctx context.Context, id int64) error
	DeleteUnSyncedImages(ctx context.Context, id int64) error
}

type RepositoryUsecase struct {
	repo        RepositoryRepo
	registry    *RegistryUsecase
	secret      *SecretUsecase
	rpc         rpc.IRpcClient
	ociFactory  OCIFactory
	handleError *cerrors.HandleError
	log         *log.Helper
}

func NewRepositoryUsecase(
	logger log.Logger,
	rpc rpc.IRpcClient,
	repo RepositoryRepo,
	registry *RegistryUsecase,
	secret *SecretUsecase,
	ociFactory OCIFactory,
) *RepositoryUsecase {
	return &RepositoryUsecase{
		repo:        repo,
		rpc:         rpc,
		registry:    registry,
		secret:      secret,
		ociFactory:  ociFactory,
		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

func (repository *Repository) GetAccount() (string, string, error) {
	secret := repository.Edges.Secret

	if secret.Type == SecretTypeAccount {
		account := secret.Data.Account
		return account.Username, account.Password, nil
	} else if secret.Type == SecretTypeSWR {
		swr := secret.Data.SWR
		h := hmac.New(sha256.New, []byte(swr.SecretKey))
		_, err := h.Write([]byte(swr.AccessKey))
		if err != nil {
			return "", "", err
		}
		username := fmt.Sprintf("%s@%s", swr.RegionID, swr.AccessKey)
		password := hex.EncodeToString(h.Sum(nil))
		return username, password, nil
	}

	return "", "", errors.New("secret type not support")
}

func (r *RepositoryUsecase) GenerateUUID(repository *Repository) uuid.UUID {
	return kit.GeneratorUUID(repository.Name, repository.WorkspaceName, repository.Namespace)
}

func (r *RepositoryUsecase) Create(ctx context.Context, vo *CreateRepositoryVO) (u *Repository, err error) {
	if err := kit.Validate(vo); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 校验Namespace
	if vo.Type != Public {
		if err := resperms.CheckUserProject(ctx, vo.Namespace); err != nil {
			return nil, r.handleError.ErrPermissionDenied(ctx, err)
		}
	}

	repository := &Repository{
		Name:          vo.Name,
		AliasName:     vo.AliasName,
		Category:      vo.Category,
		Description:   vo.Description,
		Type:          vo.Type,
		Creator:       vo.Creator,
		WorkspaceName: vo.WorkspaceName,
		Namespace:     vo.Namespace,
	}

	repository.UUID = r.GenerateUUID(repository)
	exist, err := r.repo.Exist(ctx, repository.UUID)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if exist {
		return nil, r.handleError.ErrAlreadyExists(ctx, fmt.Errorf("name=%s", repository.Name))
	}
	repository.IsDeleted = false

	registry, err := r.registry.Detail(ctx, vo.RegistryUUID)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	repository.RegistryID = registry.ID

	secret, err := r.secret.Detail(ctx, vo.SecretUUID)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	repository.SecretID = secret.ID

	if !secret.IsEnabled {
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("secret is not enabled"))
	}
	if repository.Type == PublicImage && secret.Scope == string(taskv1.StorageEngineScopeTenant) {
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("public repository can not use tenant secret"))
	}

	if err := r.validateSecret(ctx, repository, registry, secret); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	if err = r.upsert(ctx, repository); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Detail(ctx, repository.UUID)
}

func (r *RepositoryUsecase) ChangeInfo(ctx context.Context, vo ChangeRepositoryVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	repository, err := r.repo.Detail(ctx, vo.UUID)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, repository); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	repository.AliasName = vo.AliasName
	repository.Description = vo.Description
	repository.Category = vo.Category

	if vo.SecretUUID != uuid.Nil {
		secret, err := r.secret.Detail(ctx, vo.SecretUUID)
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
		repository.SecretID = secret.ID
	}
	return r.upsert(ctx, repository)
}

func (r *RepositoryUsecase) Delete(ctx context.Context, uuid uuid.UUID) error {
	repository, err := r.repo.DetailWithImageEdges(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if len(repository.Edges.Images) > 0 {
		for _, image := range repository.Edges.Images {
			if len(image.Edges.Instances)+len(image.Edges.TrainingJobs) > 0 {
				return r.handleError.ErrInvalidInput(ctx, errors.New("repository has related instances or training jobs"))
			}
		}
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, repository); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	return r.repo.Delete(ctx, uuid)
}

func (r *RepositoryUsecase) Detail(ctx context.Context, uuid uuid.UUID) (*Repository, error) {
	repository, err := r.repo.DetailWithImageEdges(ctx, uuid)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	// 验证操作权限
	if err := r.validateOperatePermission(ctx, repository); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	return repository, nil
}

func (r *RepositoryUsecase) ValidateRepository(ctx context.Context, vo ValidateRepositoryVO) (bool, string, error) {
	if err := kit.Validate(vo); err != nil {
		return false, "", r.handleError.ErrInternal(ctx, err)
	}

	registry, err := r.registry.Detail(ctx, vo.RegistryUUID)
	if err != nil {
		return false, "", err
	}
	secret, err := r.secret.Detail(ctx, vo.SecretUUID)
	if err != nil {
		return false, "", err
	}

	repository := &Repository{
		Name: vo.Name,
		Edges: RepositoryEdges{
			Registry: registry,
			Secret:   secret,
		},
	}

	return r.validateRepository(ctx, repository, registry, secret)
}

func (r *RepositoryUsecase) List(
	ctx context.Context,
	param *ListRepositoryParams,
	page *kit.PageRequest,
) ([]*Repository, error) {
	if err := kit.Validate(param); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	// 处理命名空间参数
	if err := r.handleNamespaceParams(ctx, param); err != nil {
		return nil, err
	}

	if param.Type != nil && param.Type.GetValue() == PublicImage {
		param.WorkspaceName = nil
		param.Namespace = nil
	}

	return r.repo.List(ctx, param, page)
}

func (r *RepositoryUsecase) TotalCount(ctx context.Context, param *ListRepositoryParams) (int, error) {
	if err := kit.Validate(param); err != nil {
		return 0, r.handleError.ErrInternal(ctx, err)
	}

	// 处理命名空间参数
	if err := r.handleNamespaceParams(ctx, param); err != nil {
		return 0, err
	}

	return r.repo.Total(ctx, param)
}

func (r *RepositoryUsecase) SyncRepositoryDetail(ctx context.Context, uuid uuid.UUID) error {
	repo, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}
	oci, err := r.ociFactory.GetOCI(repo.Edges.Registry.Type)
	if err != nil {
		return err
	}
	infos, err := oci.GetRepositoryDetails(ctx, repo, repo.Edges.Registry, repo.Edges.Secret)
	if err != nil {
		return err
	}
	return r.upsertImagesDetail(ctx, repo, infos)
}

func (r *RepositoryUsecase) upsertImagesDetail(ctx context.Context, repo *Repository, infos []ImageInfo) error {
	err := r.repo.UnSyncedAllImages(ctx, repo.ID)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	err = r.repo.UpsertImagesDetail(ctx, repo, infos)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return r.repo.DeleteUnSyncedImages(ctx, repo.ID)
}

func (r *RepositoryUsecase) upsert(ctx context.Context, repository *Repository) error {
	if repository.ID > 0 {
		return r.repo.Update(ctx, repository)
	}

	return r.repo.Create(ctx, repository)
}

func (r *RepositoryUsecase) validateSecret(
	ctx context.Context,
	repository *Repository,
	registry *Registry,
	secret *Secret,
) error {
	if err := r.validateType(registry, secret); err != nil {
		return err
	}

	ok, msg, err := r.validateRepository(ctx, repository, registry, secret)
	if err != nil || !ok {
		return errors.New(msg)
	}

	return nil
}

func (r *RepositoryUsecase) validateType(registry *Registry, secret *Secret) error {
	misMatchErr := errors.New("secret type does not match registry type")
	if registry.Type == RegistryTypeHarbor {
		if secret.Type != SecretTypeAccount {
			return misMatchErr
		}
	} else if registry.Type == RegistryTypeSWR {
		if secret.Type != SecretTypeSWR {
			return misMatchErr
		}
	}

	return nil
}

func (r *RepositoryUsecase) validateRepository(
	ctx context.Context,
	repository *Repository,
	registry *Registry,
	secret *Secret,
) (bool, string, error) {
	oci, err := r.ociFactory.GetOCI(registry.Type)
	if err != nil {
		return false, err.Error(), err
	}

	err = oci.CheckRepositoryAuth(ctx, repository, registry, secret)
	if err != nil {
		return false, "repository auth is invalid", nil
	}

	// infos, err := oci.GetRepositoryDetails(ctx, repository, registry, secret)
	// if len(infos) == 0 || err != nil {
	// 	return false, "repository is not exist", nil
	// }

	return true, "", nil
}

// TODO DELETE BEGIN

func (r *RepositoryUsecase) ChangeTenantInfo(ctx context.Context, uuid uuid.UUID, AliasName string, description string) error {
	repository, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if repository.Type != TenantImage {
		return r.handleError.ErrPermissionDenied(ctx, nil)
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, repository); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	repository.Description = description
	repository.AliasName = AliasName
	return r.upsert(ctx, repository)
}

func (r *RepositoryUsecase) DeleteTenant(ctx context.Context, uuid uuid.UUID) error {
	repo, err := r.repo.Detail(ctx, uuid)
	if err != nil || repo.Type != TenantImage {
		return r.handleError.ErrNotFound(ctx, fmt.Errorf("repository not found: %w", err))
	}

	if len(repo.Edges.Images) > 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("repository has images"))
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, repo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	return r.repo.Delete(ctx, uuid)
}

func (r *RepositoryUsecase) SyncTenantRepositoryDetail(ctx context.Context, uuid uuid.UUID) error {
	repo, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}
	if repo.Type != TenantImage {
		return r.handleError.ErrPermissionDenied(ctx, nil)
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, repo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	oci, err := r.ociFactory.GetOCI(repo.Edges.Registry.Type)
	if err != nil {
		return err
	}
	infos, err := oci.GetRepositoryDetails(ctx, repo, repo.Edges.Registry, repo.Edges.Secret)
	if err != nil {
		return err
	}
	return r.upsertImagesDetail(ctx, repo, infos)
}

// TODO DELETE END

func (r *RepositoryUsecase) RelatedAccounts(ctx context.Context, uuid uuid.UUID) (*SecretData, error) {
	// 获取仓库详情
	repository, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, repository); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 检查仓库边缘关系是否存在
	if repository.Edges.Secret == nil {
		return nil, r.handleError.ErrInternal(ctx, errors.New("repository secret not found"))
	}

	// 返回密钥数据
	secretData := repository.Edges.Secret.Data
	return &secretData, nil
}

func (r *RepositoryUsecase) handleNamespaceParams(
	ctx context.Context,
	params *ListRepositoryParams,
) error {
	// 获取用户信息
	userInfo, err := auth.GetUserInfo(ctx)
	if err != nil {
		return r.handleError.ErrInternal(ctx, fmt.Errorf("获取用户信息失败: %w", err))
	}
	// 如果未指定命名空间，使用用户所有项目
	if params.Namespace == nil {
		params.NamespaceList = append(userInfo.Projects, "")
		return nil
	}

	// 如果指定了命名空间，检查权限
	if params.Namespace.Value != "" {
		if err := resperms.CheckUserProject(ctx, params.Namespace.Value); err != nil {
			return r.handleError.ErrPermissionDenied(ctx, err)
		}
	}

	return nil
}

// 验证操作数据项的权限
func (r *RepositoryUsecase) validateOperatePermission(ctx context.Context, dataItem *Repository) error {
	switch dataItem.Type {
	case Public:
		return resperms.IsAdminPermission(ctx)
	default:
		return resperms.CheckUserProject(ctx, dataItem.Namespace)
	}
}

/* Recycle Implementation */
func (r *RepositoryUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.DetailWithImageEdges(ctx, uuid)
	if err != nil {
		return false
	}
	if !detail.IsDeleted {
		return false
	}
	if len(detail.Edges.Images) > 0 {
		return false
	}

	return true
}

func (r *RepositoryUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *RepositoryUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.repo.RecoverBatch(ctx, uuids)
}

func (r *RepositoryUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListRepositoryParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *Repository) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */
