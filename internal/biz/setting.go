package biz

import (
	"context"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
)

const (
	SettingKeyPreemptionMode = "preemption_mode"
)

type Setting struct {
	UUID      uuid.UUID
	OwnerType string
	OwnerName string
	Key       string
	Value     string
	IsDeleted bool
}

type SettingRepo interface {
	Create(ctx context.Context, setting *Setting) (*Setting, error)
	Update(ctx context.Context, setting *Setting) error
	Delete(ctx context.Context, uuid uuid.UUID) error
	DetailByUUID(ctx context.Context, uuid uuid.UUID) (*Setting, error)
	DetailByOwnerKey(ctx context.Context, owner Owner, key string) (*Setting, error)
	List(ctx context.Context, owner Owner) ([]*Setting, error)
}

type SettingUsecase struct {
	repo        SettingRepo
	handleError *cerrors.HandleError
	rpc         rpc.IRpcClient
}

func NewSettingUsecase(
	repo SettingRepo,
	logger log.Logger,
	rpc rpc.IRpcClient,
) *SettingUsecase {
	return &SettingUsecase{
		repo:        repo,
		handleError: cerrors.NewHandleError(logger),
		rpc:         rpc,
	}
}

type CreateSettingParams struct {
	OwnerType string `validate:"required"`
	OwnerName string `validate:"required"`
	Key       string `validate:"required"`
	Value     string `validate:"required"`
}

type UpdateSettingParams struct {
	UUID  string `validate:"required,uuid"`
	Value string `validate:"required"`
}

type DetailByUUIDSettingParams struct {
	UUID string `validate:"required,uuid"`
}

type DetailByOwnerKeySettingParams struct {
	OwnerType string `validate:"required"`
	OwnerName string `validate:"required"`
	Key       string `validate:"required"`
}

func (r *SettingUsecase) Create(ctx context.Context, params CreateSettingParams) (*Setting, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	setting := &Setting{
		UUID:      uuid.New(),
		OwnerType: params.OwnerType,
		OwnerName: params.OwnerName,
		Key:       params.Key,
		Value:     params.Value,
		IsDeleted: false,
	}
	return r.repo.Create(ctx, setting)
}

func (r *SettingUsecase) Update(ctx context.Context, params UpdateSettingParams) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	setting, err := r.repo.DetailByUUID(ctx, uuid.MustParse(params.UUID))
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	setting.Value = params.Value
	return r.repo.Update(ctx, setting)
}

func (r *SettingUsecase) DetailByUUID(ctx context.Context, params DetailByUUIDSettingParams) (*Setting, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.DetailByUUID(ctx, uuid.MustParse(params.UUID))
}

func (r *SettingUsecase) DetailByOwnerKey(ctx context.Context, params DetailByOwnerKeySettingParams) (*Setting, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.DetailByOwnerKey(ctx, Owner{OwnerType: params.OwnerType, OwnerName: params.OwnerName}, params.Key)
}

func (r *SettingUsecase) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Delete(ctx, uuid)
}

func (r *SettingUsecase) List(ctx context.Context, owner Owner) ([]*Setting, error) {
	return r.repo.List(ctx, owner)
}
