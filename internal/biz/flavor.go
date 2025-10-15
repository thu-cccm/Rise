package biz

import (
	"context"
	"fmt"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
)

const (
	FlavorTypeCPU = "cpu"

	// 约定: gpu类型必须是"_gpu结尾"
	FlavorTypePrivateGPU = "private_gpu"
	FlavorTypeShareGPU   = "shared_gpu"
)

const (
	NvidiaManufacturer string = "NVIDIA"
	AscendManufacturer string = "Ascend"
)

var flavorTypeText = map[string]string{
	FlavorTypeCPU:        "CPU",
	FlavorTypePrivateGPU: "独享GPU",
	FlavorTypeShareGPU:   "共享GPU",
}

type Flavor struct {
	ID               int64
	UUID             uuid.UUID
	Name             string `validate:"required,alias_name"`
	Description      string
	Vcpus            int64  `validate:"required,gt=0"`
	RAM              int64  `validate:"required,gt=0"`
	Disk             int64  `validate:"required,gt=0"`
	Type             string `validate:"required,oneof=cpu private_gpu shared_gpu"`
	Arch             string `validate:"omitempty,oneof=amd64 arm64"`
	CardManufacturer string
	CardType         string
	GpuFlavorName    string `validate:"required_if=Type private_gpu,required_if=Type shared_gpu"`
	GpuFlavorInfo    GpuFlavor
	IsDeleted        bool
	IsEnabled        bool
	Edges            FlavorEdges
}

// IsNvidia 判断是否为Nvidia GPU
func (i *Flavor) IsNvidia() bool {
	return i.CardManufacturer == NvidiaManufacturer
}

// IsAscend 判断是否为Ascend GPU
func (i *Flavor) IsAscend() bool {
	return i.CardManufacturer == AscendManufacturer
}

func (i *Flavor) IsPrivateGPU() bool {
	return i.Type == FlavorTypePrivateGPU
}

func (i *Flavor) IsShareGPU() bool {
	return i.Type == FlavorTypeShareGPU
}

type GpuFlavorUsageMode string

const (
	GpuFlavorUsageModeShared    GpuFlavorUsageMode = "shared"
	GpuFlavorUsageModeMig       GpuFlavorUsageMode = "mig"
	GpuFlavorUsageModeDedicated GpuFlavorUsageMode = "dedicated"
)

type FlavorEdges struct {
	Instances    []*Instance
	TrainingJobs []*TrainingJob
}

type GpuFlavor struct {
	CardManufacturer string
	CardType         string
	CoresPerVGpu     int64 `validate:"gte=0"`
	MemoryPerVGpu    int64 `validate:"gte=0"`
	VgpuCount        int64 `validate:"gte=0"`
	UsageMode        GpuFlavorUsageMode
}
type ChangeFlavorVO struct {
	Name        string `validate:"required,alias_name"`
	Description string
}

func (i *Flavor) TypeText() string {
	if _, ok := flavorTypeText[i.Type]; ok {
		return flavorTypeText[i.Type]
	}

	return i.Type
}

type ListFlavorParams struct {
	/* RecycleParams Required */
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
	/* RecycleParams Required */

	Name      *wrappers.StringValue
	Type      *wrappers.StringValue `validate:"omitempty,oneof=cpu private_gpu shared_gpu"`
	IsEnabled *wrappers.BoolValue
	Arch      *wrappers.StringValue `validate:"omitempty,oneof=amd64 arm64"`

	CardManufacturer *wrappers.StringValue
	CardType         *wrappers.StringValue
}

type ExistFlavorParams struct {
	Name string `validate:"required,alias_name"`
}

type FlavorRepo interface {
	Create(ctx context.Context, flavor *Flavor) error
	Update(ctx context.Context, flavor *Flavor) error
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Detail(ctx context.Context, uuid uuid.UUID) (*Flavor, error)
	Total(ctx context.Context, params *ListFlavorParams) (int, error)
	List(ctx context.Context, params *ListFlavorParams, page *kit.PageRequest) ([]*Flavor, error)
	Delete(ctx context.Context, uuid uuid.UUID) error
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*Flavor, error)
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
}

type FlavorUsecase struct {
	repo        FlavorRepo
	handleError *cerrors.HandleError
	log         *log.Helper
}

func NewFlavorUsecase(
	logger log.Logger,
	repo FlavorRepo,
) *FlavorUsecase {
	return &FlavorUsecase{
		repo:        repo,
		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *FlavorUsecase) GenerateUUID(name string) uuid.UUID {
	return kit.GeneratorUUID(name)
}

func (r *FlavorUsecase) Create(ctx context.Context, flavor *Flavor) (u *Flavor, err error) {
	if err := kit.Validate(flavor); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	existFlavorParams := &ExistFlavorParams{
		Name: flavor.Name,
	}
	exist, err := r.Exist(ctx, existFlavorParams)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if exist {
		return nil, r.handleError.ErrAlreadyExists(ctx, fmt.Errorf("name=%s", flavor.Name))
	}

	if flavor.Arch == "" {
		flavor.Arch = OSArchAMD64
	}

	if flavor.IsPrivateGPU() || flavor.IsShareGPU() {
		flavor.CardManufacturer = flavor.GpuFlavorInfo.CardManufacturer
		flavor.CardType = flavor.GpuFlavorInfo.CardType
	}

	flavor.UUID = r.GenerateUUID(flavor.Name)
	flavor.IsDeleted = false

	if err = r.upsert(ctx, flavor); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Detail(ctx, flavor.UUID)
}

func (r *FlavorUsecase) ChangeNameAndDescription(
	ctx context.Context,
	uuid uuid.UUID,
	vo ChangeFlavorVO,
) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	flavor, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	flavor.Name = vo.Name
	flavor.Description = vo.Description
	return r.upsert(ctx, flavor)
}

func (r *FlavorUsecase) Enabled(ctx context.Context, uuid uuid.UUID) error {
	flavor, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if flavor.IsEnabled {
		return nil
	}
	flavor.IsEnabled = true
	return r.upsert(ctx, flavor)
}

func (r *FlavorUsecase) Disabled(ctx context.Context, uuid uuid.UUID) error {
	flavor, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if !flavor.IsEnabled {
		return nil
	}
	flavor.IsEnabled = false
	return r.upsert(ctx, flavor)
}

func (r *FlavorUsecase) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Delete(ctx, uuid)
}

func (r *FlavorUsecase) Detail(ctx context.Context, uuid uuid.UUID) (u *Flavor, err error) {
	return r.repo.Detail(ctx, uuid)
}

func (r *FlavorUsecase) List(ctx context.Context, param *ListFlavorParams, page *kit.PageRequest) (us []*Flavor, err error) {
	if err := kit.Validate(param); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.List(ctx, param, page)
}

func (r *FlavorUsecase) Total(ctx context.Context, param *ListFlavorParams) (int, error) {
	if err := kit.Validate(param); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Total(ctx, param)
}

func (r *FlavorUsecase) upsert(ctx context.Context, flavor *Flavor) error {
	if flavor.ID > 0 {
		return r.repo.Update(ctx, flavor)
	}

	return r.repo.Create(ctx, flavor)
}

func (r *FlavorUsecase) Exist(ctx context.Context, params *ExistFlavorParams) (bool, error) {
	err := kit.Validate(params)
	if err != nil {
		return false, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Exist(ctx, r.GenerateUUID(params.Name))
}

/* Recycle Implementation */
func (r *FlavorUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.DetailWithEdges(ctx, uuid)
	if err != nil {
		return false
	}
	if !detail.IsDeleted {
		return false
	}
	if len(detail.Edges.Instances)+len(detail.Edges.TrainingJobs) > 0 {
		return false
	}

	return true
}

func (r *FlavorUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *FlavorUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.repo.RecoverBatch(ctx, uuids)
}

func (r *FlavorUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListFlavorParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *Flavor) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */
