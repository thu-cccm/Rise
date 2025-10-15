package biz

import (
	"context"
	"errors"
	"strings"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type BillingLevel string

const (
	BillingLevelSystem    BillingLevel = "system"
	BillingLevelWorkspace BillingLevel = "workspace"
)

type BillingResource string

const (
	BillingResourceCPU    BillingResource = "cpu"
	BillingResourceMemory BillingResource = "memory"
	BillingResourceGPU    BillingResource = "gpu_memory"
	BillingResourceModel  BillingResource = "model"
)

type BillingGpuMode string

const (
	BillingGpuModeShared    BillingGpuMode = "shared"
	BillingGpuModeDedicated BillingGpuMode = "dedicated"
)

type Billing struct {
	ID            int64
	UUID          uuid.UUID
	Level         BillingLevel    `validate:"required,oneof=system workspace"`
	Resource      BillingResource `validate:"required,oneof=cpu memory gpu_memory model,map_required=gpu_memory Data.GPU"`
	Name          string          `validate:"required"`
	Description   string
	WorkspaceName string `validate:"required_if=Level workspace,excluded_unless=Level workspace"`
	Data          BillingData
	Cost          int64
	Period        time.Duration `validate:"required,min=1m"`
	IsDeleted     bool

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (b *Billing) UniqueEqual(other *Billing) bool {
	if b.Resource != other.Resource {
		return false
	}
	if b.Resource == BillingResourceGPU {
		return b.Data.GPU.GpuMode == other.Data.GPU.GpuMode &&
			b.Data.GPU.Manufacturer == other.Data.GPU.Manufacturer &&
			b.Data.GPU.CardType == other.Data.GPU.CardType
	}
	return true
}

type BillingData struct {
	GPU   *BillingDataGPU
	Model *BillingDataModel
}

func (b *Billing) GetCostByMinute(minutes int64) int64 {
	return b.Cost * minutes / int64(b.Period/time.Minute)
}

type BillingDataGPU struct {
	GpuMode      BillingGpuMode `validate:"oneof=shared dedicated"`
	Manufacturer string         `validate:"required"`
	CardType     string         `validate:"required"`
}

type BillingDataModel struct {
	Manufacturer string `validate:"required"`
	Model        string `validate:"required"`
}

type ChangeBillingVO struct {
	UUID        uuid.UUID `validate:"required"`
	Name        string    `validate:"required"`
	Description string
	Cost        int64
	Period      time.Duration `validate:"required,min=1m"`
}

type ListBillingParams struct {
	/* RecycleParams Required */
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
	/* RecycleParams Required */

	Level         *wrappers.StringValue `validate:"omitempty,oneof=system workspace"`
	Resource      *wrappers.StringValue `validate:"omitempty,oneof=cpu memory gpu_memory model"`
	Name          *wrappers.StringValue
	WorkspaceName *wrappers.StringValue
	ResourceList  []*wrappers.StringValue
}

type ExistBillingParams struct {
	UUID          string
	Level         BillingLevel    `validate:"required,oneof=system workspace"`
	Resource      BillingResource `validate:"required,oneof=cpu memory gpu_memory model,map_required=gpu_memory Data.GPU"`
	WorkspaceName string          `validate:"required_if=Level workspace,excluded_unless=Level workspace"`
	Data          BillingData
}

func (b *ExistBillingParams) UniqueEqual(other *Billing) bool {
	if b.Resource != other.Resource {
		return false
	}
	if b.Resource == BillingResourceGPU {
		return b.Data.GPU.GpuMode == other.Data.GPU.GpuMode &&
			b.Data.GPU.Manufacturer == other.Data.GPU.Manufacturer &&
			b.Data.GPU.CardType == other.Data.GPU.CardType
	}
	return true
}

type CreateModelBillingReq struct {
	Name                string
	Level               string
	WorkspaceName       string
	Description         string
	Manufacturer        string
	Model               string
	PromptTokenCost     int64
	CompletionTokenCost int64
}

type ModelBillingExistReq struct {
	Name          string
	Level         string `validate:"required,oneof=system workspace"`
	WorkspaceName string `validate:"required_if=Level workspace,excluded_unless=Level workspace"`
	Manufacturer  string
	Model         string
}

type BillingRepo interface {
	Create(ctx context.Context, billing *Billing) error
	Update(ctx context.Context, billing *Billing) error
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Detail(ctx context.Context, uuid uuid.UUID) (*Billing, error)
	Total(ctx context.Context, params *ListBillingParams) (int, error)
	List(ctx context.Context, params *ListBillingParams, page *kit.PageRequest) ([]*Billing, error)
	Delete(ctx context.Context, uuid uuid.UUID) error
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
	BatchUpsert(ctx context.Context, bizBillings []*Billing) error
	GetAllBillingsByResource(ctx context.Context, resource BillingResource) ([]*Billing, error)
}

type BillingUsecase struct {
	repo        BillingRepo
	handleError *cerrors.HandleError
	log         *log.Helper
}

func NewBillingUsecase(
	repo BillingRepo,
	logger log.Logger,
) *BillingUsecase {
	return &BillingUsecase{
		repo:        repo,
		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *BillingUsecase) GenBillingUUID(level, workspaceName string, resource BillingResource, gpu *BillingDataGPU) uuid.UUID {
	fields := make([]string, 0)
	fields = append(fields, level, string(resource), workspaceName)

	if resource == BillingResourceGPU {
		fields = append(fields, gpu.Manufacturer, gpu.CardType, string(gpu.GpuMode))
	}
	return kit.GeneratorUUID(fields...)
}

func (r *BillingUsecase) Create(ctx context.Context, billing *Billing) (*Billing, error) {
	if err := kit.Validate(billing); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	params := &ExistBillingParams{
		Level:         billing.Level,
		Resource:      billing.Resource,
		Data:          billing.Data,
		WorkspaceName: billing.WorkspaceName,
	}
	if exist, err := r.Exist(ctx, params); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	} else if exist {
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("billing already exists"))
	}

	billing.UUID = r.GenBillingUUID(string(billing.Level), billing.WorkspaceName, billing.Resource, billing.Data.GPU)

	if err := r.upsert(ctx, billing); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Detail(ctx, billing.UUID)
}

func (r *BillingUsecase) Total(ctx context.Context, params *ListBillingParams) (int, error) {
	if err := kit.Validate(params); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Total(ctx, params)
}

func (r *BillingUsecase) List(
	ctx context.Context,
	params *ListBillingParams,
	page *kit.PageRequest,
) ([]*Billing, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	return r.repo.List(ctx, params, page)
}

func (r *BillingUsecase) Detail(ctx context.Context, uuid uuid.UUID) (*Billing, error) {
	return r.repo.Detail(ctx, uuid)
}

func (r *BillingUsecase) Change(ctx context.Context, vo *ChangeBillingVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	billing, err := r.repo.Detail(ctx, vo.UUID)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	billing.Name = vo.Name
	billing.Description = vo.Description
	billing.Cost = vo.Cost
	billing.Period = vo.Period

	existBillingParam := &ExistBillingParams{}
	err = copier.Copy(existBillingParam, billing)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	exist, err := r.Exist(ctx, existBillingParam)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if exist {
		return r.handleError.ErrInvalidInput(ctx, errors.New("对应计费策略已经存在"))
	}

	if err := r.upsert(ctx, billing); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return nil
}

func (r *BillingUsecase) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Delete(ctx, uuid)
}

func (r *BillingUsecase) Exist(ctx context.Context, params *ExistBillingParams) (bool, error) {
	if err := kit.Validate(params); err != nil {
		return false, r.handleError.ErrInvalidInput(ctx, err)
	}

	if params.UUID != "" {
		billing, err := r.repo.Detail(ctx, uuid.MustParse(params.UUID))
		if err != nil {
			return false, r.handleError.ErrInternal(ctx, err)
		}
		if !r.verifyUniqueFieldModification(params, billing) {
			return false, nil
		}
	}

	return r.repo.Exist(ctx, r.GenBillingUUID(string(params.Level), params.WorkspaceName, params.Resource, params.Data.GPU))
}

func (r *BillingUsecase) verifyUniqueFieldModification(params *ExistBillingParams, billing *Billing) bool {
	if params.Level != billing.Level {
		return true
	}
	if params.WorkspaceName != billing.WorkspaceName {
		return true
	}
	if params.Resource != billing.Resource {
		return true
	}
	if params.Resource == BillingResourceGPU {
		if !(params.Data.GPU.GpuMode == billing.Data.GPU.GpuMode &&
			params.Data.GPU.Manufacturer == billing.Data.GPU.Manufacturer &&
			params.Data.GPU.CardType == billing.Data.GPU.CardType) {
			return true
		}
	}
	return false
}

func (r *BillingUsecase) upsert(ctx context.Context, billing *Billing) error {
	if billing.ID > 0 {
		return r.repo.Update(ctx, billing)
	}

	return r.repo.Create(ctx, billing)
}

func (r *BillingUsecase) batchUpsert(ctx context.Context, billings []*Billing) error {
	return r.repo.BatchUpsert(ctx, billings)
}

func (r *BillingUsecase) CreateModelBilling(ctx context.Context, req *CreateModelBillingReq) error {
	promptBilling := &Billing{
		UUID:          kit.GeneratorUUID(req.Level + req.WorkspaceName + req.Manufacturer + req.Model + PromptToken),
		Level:         BillingLevel(req.Level),
		WorkspaceName: req.WorkspaceName,
		Resource:      ModelType,
		Name:          req.Name + PromptToken,
		Description:   req.Description,
		Data: BillingData{
			Model: &BillingDataModel{
				Manufacturer: req.Manufacturer,
				Model:        req.Model,
			},
		},
		Cost:   req.PromptTokenCost,
		Period: time.Minute * 1,
	}
	completionBilling := &Billing{
		UUID:          kit.GeneratorUUID(req.Level + req.WorkspaceName + req.Manufacturer + req.Model + CompletionToken),
		Level:         BillingLevel(req.Level),
		WorkspaceName: req.WorkspaceName,
		Resource:      ModelType,
		Name:          req.Name + CompletionToken,
		Description:   req.Description,
		Data: BillingData{
			GPU: nil,
			Model: &BillingDataModel{
				Manufacturer: req.Manufacturer,
				Model:        req.Model,
			},
		},
		Cost:   req.CompletionTokenCost,
		Period: time.Minute * 1,
	}
	list := []*Billing{promptBilling, completionBilling}
	return r.BatchCreate(ctx, list)
}

func (r *BillingUsecase) BatchCreate(ctx context.Context, billings []*Billing) error {
	for _, billing := range billings {
		if err := kit.Validate(billing); err != nil {
			return r.handleError.ErrInvalidInput(ctx, err)
		}
		params := &ModelBillingExistReq{
			Name:          billing.Name,
			Manufacturer:  billing.Data.Model.Manufacturer,
			Model:         billing.Data.Model.Model,
			Level:         string(billing.Level),
			WorkspaceName: billing.WorkspaceName,
		}
		if exist, err := r.ModelBillingExist(ctx, params); err != nil {
			return r.handleError.ErrInternal(ctx, err)
		} else if exist {
			return r.handleError.ErrInvalidInput(ctx, errors.New("billing already exists"))
		}
	}
	err := r.batchUpsert(ctx, billings)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (r *BillingUsecase) ModelBillingExist(ctx context.Context, params *ModelBillingExistReq) (bool, error) {
	if err := kit.Validate(params); err != nil {
		return false, r.handleError.ErrInvalidInput(ctx, err)
	}

	promptTokenUUID := kit.GeneratorUUID(params.Level + params.WorkspaceName + params.Manufacturer + params.Model + PromptToken)
	completionTokenUUID := kit.GeneratorUUID(params.Level + params.WorkspaceName + params.Manufacturer + params.Model + CompletionToken)

	promptTokenBilling, err := r.repo.Detail(ctx, promptTokenUUID)
	if err != nil && !strings.Contains(err.Error(), "not found") {
		return false, r.handleError.ErrInternal(ctx, err)
	}
	if promptTokenBilling != nil && !promptTokenBilling.IsDeleted {
		return true, nil
	}

	completionTokenBilling, err := r.repo.Detail(ctx, completionTokenUUID)
	if err != nil && !strings.Contains(err.Error(), "not found") {
		return false, r.handleError.ErrInternal(ctx, err)
	}
	if completionTokenBilling != nil && !completionTokenBilling.IsDeleted {
		return true, nil
	}

	return false, nil
}

/* Recycle Implementation */
func (r *BillingUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return false
	}
	return detail.IsDeleted
}

func (r *BillingUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *BillingUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.repo.RecoverBatch(ctx, uuids)
}

func (r *BillingUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListBillingParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *Billing) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */
