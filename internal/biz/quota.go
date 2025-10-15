package biz

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	vgpu "nova/protos/vgpu/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
)

const (
	OwnerTypeWorkspace = "workspace"
	OwnerTypeProject   = "project"

	QuotaOccupyStatusConsumed = "consumed"
	QuotaOccupyStatusReleased = "released"

	QuotaOccupyActionConsume = "consume"
	QuotaOccupyActionRelease = "release"

	QuotaOccupyReasonCreateInstance  = "create instance"
	QuotaOccupyReasonReclaimInstance = "reclaim instance"
	QuotaOccupyReasonRecoverInstance = "recover instance"

	QuotaOccupyReasonCreateInference   = "create inference"
	QuotaOccupyReasonReclaimInference  = "reclaim inference"
	QuotaOccupyReasonRecoverInference  = "recover inference"
	QuotaOccupyReasonUpgradeInference  = "upgrade inference"
	QuotaOccupyReasonRollbackInference = "rollback inference"

	ObjectTypeInstance  = "instance"
	ObjectTypeInference = "inference"
)

type Quota struct {
	ID        int64
	ParentID  int64
	UUID      uuid.UUID
	OwnerName string
	OwnerType string
	Vcpus     int64
	RAM       int64
	UsedVcpus int64
	UsedRAM   int64
	Gpu       TypedGPUQuota
	IsDeleted bool
	CreatedAt time.Time
	UpdatedAt time.Time
	Edges     QuotaEdges
}

type QuotaEdges struct {
	Children           []*Quota
	Parent             *Quota
	QuotaOccupyRecords []*QuotaOccupyRecord
}

type QuotaOccupyRecord struct {
	ID          int64
	UUID        uuid.UUID
	Status      string
	Reasons     []string
	ObjectType  string
	ObjectUUID  uuid.UUID
	Basis       *QuotaDeductionBasis
	ProjectName string
	QuotaID     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Owner struct {
	OwnerType string `validate:"required"`
	OwnerName string `validate:"required"`
}

type CreateQuotaParams struct {
	OwnerType string `validate:"required"`
	OwnerName string `validate:"required"`
	ParentID  int64  `validate:"gte=0"`
}

type RefreshWorkspaceQuotaParams struct {
	WorkspaceName  string `validate:"required"`
	AllocationMode string `validate:"required"`
}

type TypedGPUQuota struct {
	Shared  GPUQuotas
	Private GPUQuotas
}

type GPUQuota struct {
	Manufacturer  string `validate:"required"`
	CardType      string `validate:"required"`
	VgpuCount     int64  `validate:"gte=0"`
	Cores         int64  `validate:"gte=0"`
	Memory        int64  `validate:"gte=0"`
	UsedVgpuCount int64  `validate:"gte=0"`
	UsedCores     int64  `validate:"gte=0"`
	UsedMemory    int64  `validate:"gte=0"`
}

type OwnerTypeAndNames struct {
	OwnerType  string   `validate:"required"`
	OwnerNames []string `validate:"required"`
}

func (g GPUQuota) Equal(other GPUQuota) bool {
	return g.Manufacturer == other.Manufacturer &&
		g.CardType == other.CardType
}

type GPUQuotas []*GPUQuota

func (g GPUQuotas) Less(i, j int) bool {
	if g[i].Manufacturer != g[j].Manufacturer {
		return g[i].Manufacturer < g[j].Manufacturer
	}
	if g[i].CardType != g[j].CardType {
		return g[i].CardType < g[j].CardType
	}
	return false
}

func (g GPUQuotas) Unique() bool {
	uniques := make(map[struct {
		Manufacturer string
		CardType     string
	}]struct{})
	for _, gpu := range g {
		key := struct {
			Manufacturer string
			CardType     string
		}{
			Manufacturer: gpu.Manufacturer,
			CardType:     gpu.CardType,
		}
		if _, ok := uniques[key]; ok {
			return false
		}
		uniques[key] = struct{}{}
	}
	return true
}

func (g GPUQuotas) Len() int {
	return len(g)
}

func (g GPUQuotas) Swap(i, j int) {
	g[i], g[j] = g[j], g[i]
}

type ListQuotaParams struct {
	Creator       *wrappers.StringValue
	WorkspaceName *wrappers.StringValue
}

type AddGPUQuotaParams struct {
	QuotaUUID         string `validate:"required,uuid"`
	GpuAllocationMode string `validate:"required"`
	Manufacturer      string `validate:"required"`
	CardType          string `validate:"required"`
	Cores             int64  `validate:"gte=0"`
	Memory            int64  `validate:"gte=0"`
	VgpuCount         int64  `validate:"gte=0"`
}

type RemoveGPUQuotaParams struct {
	QuotaUUID         string `validate:"required,uuid"`
	GpuAllocationMode string `validate:"required"`
	CardType          string `validate:"required"`
}

type ChangeQuotaCPUParams struct {
	QuotaUUID string `validate:"required,uuid"`
	Vcpus     int64  `validate:"gte=0"`
	RAM       int64  `validate:"gte=0"`
}

type HasEnoughRemainingParams struct {
	ProjectName string    `validate:"required"`
	FlavorUUID  uuid.UUID `validate:"required,uuid"`
	Replicas    int64     `validate:"required,gt=0"`
}

type ConsumeQuotaParams struct {
	ObjectType  string               `validate:"required"`
	ObjectUUID  uuid.UUID            `validate:"required"`
	ProjectName string               `validate:"required"`
	Reason      string               `validate:"required"`
	Basis       *QuotaDeductionBasis `validate:"required"`
}

type ReleaseQuotaParams struct {
	ObjectType  string               `validate:"required"`
	ObjectUUID  uuid.UUID            `validate:"required"`
	ProjectName string               `validate:"required"`
	Reason      string               `validate:"required"`
	Basis       *QuotaDeductionBasis `validate:"required"`
}

type QuotaDeductionBasis struct {
	Replica       int64  `validate:"required,gt=0"`
	Type          string `validate:"required,oneof=cpu private_gpu shared_gpu"`
	Vcpus         int64  `validate:"required,gt=0"`
	RAM           int64  `validate:"required,gt=0"`
	GpuFlavorInfo GpuFlavor
}

type QuotaRepo interface {
	Create(ctx context.Context, quota *Quota) error
	Delete(ctx context.Context, owner Owner) error
	Update(ctx context.Context, quota *Quota) error
	Detail(ctx context.Context, owner Owner) (*Quota, error)
	DetailByUUID(ctx context.Context, uuid uuid.UUID) (*Quota, error)
	GetRecordByObject(ctx context.Context, objectType string, objectUUID uuid.UUID) (*QuotaOccupyRecord, error)
	UpsertRecord(ctx context.Context, quotaRecord *QuotaOccupyRecord) error
	ListByTypeAndNames(ctx context.Context, owner OwnerTypeAndNames) ([]*Quota, error)
}

type QuotaUsecase struct {
	repo        QuotaRepo
	flavor      FlavorRepo
	card        *CardUsecase
	handleError *cerrors.HandleError
	rpc         rpc.IRpcClient
}

func NewQuotaUsecase(
	repo QuotaRepo,
	flavor FlavorRepo,
	card *CardUsecase,
	logger log.Logger,
	rpc rpc.IRpcClient,
) *QuotaUsecase {
	return &QuotaUsecase{
		repo:        repo,
		flavor:      flavor,
		card:        card,
		handleError: cerrors.NewHandleError(logger),
		rpc:         rpc,
	}
}

func (r *QuotaUsecase) Create(ctx context.Context, params CreateQuotaParams) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	quota := &Quota{
		UUID:      uuid.New(),
		OwnerType: params.OwnerType,
		OwnerName: params.OwnerName,
		ParentID:  params.ParentID,
		Gpu:       TypedGPUQuota{Shared: GPUQuotas{}, Private: GPUQuotas{}},
		IsDeleted: false,
	}
	return r.repo.Create(ctx, quota)
}

func (r *QuotaUsecase) Detail(ctx context.Context, owner Owner) (*Quota, error) {
	if err := kit.Validate(owner); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Detail(ctx, owner)
}

func (r *QuotaUsecase) Delete(ctx context.Context, owner Owner) error {
	if err := kit.Validate(owner); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Delete(ctx, owner)
}

// RefreshWorkspaceQuota refreshes the GPU quota for a workspace based on its allocated cards
func (r *QuotaUsecase) RefreshWorkspaceQuota(ctx context.Context, params *RefreshWorkspaceQuotaParams) error {
	// Validate input parameters
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	// Get existing quota for workspace
	quota, err := r.getWorkspaceQuota(ctx, params.WorkspaceName)
	if err != nil {
		return err
	}

	// Get allocated cards for workspace
	cards, err := r.getWorkspaceCards(ctx, params)
	if err != nil {
		return err
	}

	// Group cards by model
	cardModelMap := r.groupCardsByModel(cards)

	// Get vGPU templates
	templates, err := r.getVGPUTemplates(ctx)
	if err != nil {
		return err
	}

	// Calculate quotas based on cards and templates
	quotas, err := r.calculateGPUQuotas(ctx, cardModelMap, templates)
	if err != nil {
		return err
	}

	sort.Sort(quotas)

	originQuotas := quota.Gpu.Shared
	if params.AllocationMode == GpuAllocationModeDedicated {
		originQuotas = quota.Gpu.Private
	}
	for _, quota := range quotas {
		for _, originQuota := range originQuotas {
			if originQuota.Manufacturer == quota.Manufacturer && originQuota.CardType == quota.CardType {
				quota.UsedVgpuCount = originQuota.UsedVgpuCount
				quota.UsedCores = originQuota.UsedCores
				quota.UsedMemory = originQuota.UsedMemory
				break
			}
		}
	}

	// Update quota in storage
	if params.AllocationMode == GpuAllocationModeShared {
		quota.Gpu.Shared = quotas
	} else {
		quota.Gpu.Private = quotas
	}

	return r.repo.Update(ctx, quota)
}

func (r *QuotaUsecase) getWorkspaceQuota(ctx context.Context, workspaceName string) (*Quota, error) {
	quota, err := r.repo.Detail(ctx, Owner{
		OwnerType: OwnerTypeWorkspace,
		OwnerName: workspaceName,
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	return quota, nil
}

func (r *QuotaUsecase) getWorkspaceCards(ctx context.Context, params *RefreshWorkspaceQuotaParams) ([]*Card, error) {
	cards, err := r.card.List(ctx, ListCardParams{
		ResourcePool: fmt.Sprintf("%s-%s", params.WorkspaceName, params.AllocationMode),
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	return cards, nil
}

func (r *QuotaUsecase) groupCardsByModel(cards []*Card) map[string][]*Card {
	cardModelMap := make(map[string][]*Card)
	for _, card := range cards {
		if _, ok := cardModelMap[card.Model]; !ok {
			cardModelMap[card.Model] = make([]*Card, 0)
		}
		cardModelMap[card.Model] = append(cardModelMap[card.Model], card)
	}
	return cardModelMap
}

func (r *QuotaUsecase) getVGPUTemplates(ctx context.Context) (map[string]*vgpu.TemplateInfo, error) {
	templateClient, err := r.rpc.VgpuTemplateClient()
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	templates, err := templateClient.List(ctx, nil)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	templateMap := make(map[string]*vgpu.TemplateInfo)
	for _, template := range templates.List {
		templateMap[template.Name] = template
	}
	return templateMap, nil
}

func (r *QuotaUsecase) calculateGPUQuotas(ctx context.Context, cardModelMap map[string][]*Card, templates map[string]*vgpu.TemplateInfo) (GPUQuotas, error) {
	quotas := GPUQuotas{}
	for model, cards := range cardModelMap {
		vgpuCount := 0
		cores := 0
		memory := 0

		for _, card := range cards {
			if card.TemplateName == "" {
				vgpuCount++
				cores += 100
				memory += int(card.Memory)
			} else {
				template, ok := templates[card.TemplateName]
				if !ok {
					return nil, r.handleError.ErrInternal(ctx, fmt.Errorf("template %s not found", card.TemplateName))
				}
				vgpuCount += int(template.DeviceSplitCount)
				cores += int(template.DeviceCoreScaling * 100)
				memory += int(template.DeviceMemoryScaling * float32(card.Memory))
			}
		}
		quotas = append(quotas, &GPUQuota{
			Manufacturer: cards[0].Manufacturer,
			CardType:     model,
			VgpuCount:    int64(vgpuCount),
			Cores:        int64(cores),
			Memory:       int64(memory),
		})
	}
	return quotas, nil
}

func (r *QuotaUsecase) ChangeQuotaCPU(ctx context.Context, params ChangeQuotaCPUParams) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	detail, err := r.repo.DetailByUUID(ctx, uuid.MustParse(params.QuotaUUID))
	if err != nil {
		return err
	}
	detail.Vcpus = params.Vcpus
	detail.RAM = params.RAM
	return r.repo.Update(ctx, detail)
}

func (r *QuotaUsecase) AddGPUQuota(ctx context.Context, params AddGPUQuotaParams) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	quota, err := r.repo.DetailByUUID(ctx, uuid.MustParse(params.QuotaUUID))
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	if quota.Edges.Parent != nil {
		if err := r.checkParentQuota(ctx, quota.Edges.Parent, params); err != nil {
			return err
		}
	}

	newGPUQuota := &GPUQuota{
		Manufacturer: params.Manufacturer,
		CardType:     params.CardType,
		VgpuCount:    params.VgpuCount,
		Cores:        params.Cores,
		Memory:       params.Memory,
	}

	if params.GpuAllocationMode == GpuAllocationModeShared {
		quota.Gpu.Shared = r.updateOrAppendGPUQuota(quota.Gpu.Shared, newGPUQuota)
	} else {
		quota.Gpu.Private = r.updateOrAppendGPUQuota(quota.Gpu.Private, newGPUQuota)
	}

	return r.repo.Update(ctx, quota)
}

func (r *QuotaUsecase) updateOrAppendGPUQuota(quotas GPUQuotas, newQuota *GPUQuota) GPUQuotas {
	for i, gpu := range quotas {
		if gpu.CardType == newQuota.CardType && gpu.Manufacturer == newQuota.Manufacturer {
			quotas[i].VgpuCount = newQuota.VgpuCount
			quotas[i].Cores = newQuota.Cores
			quotas[i].Memory = newQuota.Memory
			return quotas
		}
	}
	return append(quotas, newQuota)
}

func (r *QuotaUsecase) checkParentQuota(ctx context.Context, parent *Quota, params AddGPUQuotaParams) error {
	if params.GpuAllocationMode == GpuAllocationModeShared {
		for _, gpu := range parent.Gpu.Shared {
			if gpu.Manufacturer == params.Manufacturer && gpu.CardType == params.CardType {
				if gpu.VgpuCount >= params.VgpuCount && gpu.Cores >= params.Cores && gpu.Memory >= params.Memory {
					return nil
				}
			}
		}
	} else {
		for _, gpu := range parent.Gpu.Private {
			if gpu.Manufacturer == params.Manufacturer && gpu.CardType == params.CardType {
				if gpu.VgpuCount >= params.VgpuCount && gpu.Cores >= params.Cores && gpu.Memory >= params.Memory {
					return nil
				}
			}
		}
	}
	return r.handleError.ErrInvalidInput(ctx, fmt.Errorf("parent quota %s has no enough GPU quota", parent.OwnerName))
}

func (r *QuotaUsecase) RemoveGPUQuota(ctx context.Context, params RemoveGPUQuotaParams) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	quota, err := r.repo.DetailByUUID(ctx, uuid.MustParse(params.QuotaUUID))
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	if params.GpuAllocationMode == GpuAllocationModeShared {
		quota.Gpu.Shared = r.removeGPUQuota(quota.Gpu.Shared, params)
	} else {
		quota.Gpu.Private = r.removeGPUQuota(quota.Gpu.Private, params)
	}

	return r.repo.Update(ctx, quota)
}

func (r *QuotaUsecase) removeGPUQuota(quotas GPUQuotas, params RemoveGPUQuotaParams) GPUQuotas {
	for i, gpu := range quotas {
		if gpu.CardType == params.CardType {
			return slices.Delete(quotas, i, i+1)
		}
	}
	return quotas
}

func (r *QuotaUsecase) HasEnoughRemaining(ctx context.Context, params HasEnoughRemainingParams) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	flavor, err := r.flavor.Detail(ctx, params.FlavorUUID)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	quota, err := r.repo.Detail(ctx, Owner{
		OwnerType: OwnerTypeProject,
		OwnerName: params.ProjectName,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	basis := &QuotaDeductionBasis{
		Replica:       params.Replicas,
		Type:          flavor.Type,
		Vcpus:         flavor.Vcpus,
		RAM:           flavor.RAM,
		GpuFlavorInfo: flavor.GpuFlavorInfo,
	}

	if err = r.checkQuotaEnough(ctx, quota, basis); err != nil {
		return err
	}

	return nil
}

func (r *QuotaUsecase) checkQuotaEnough(ctx context.Context, quota *Quota, basis *QuotaDeductionBasis) error {
	remainVcpus, remainRAM := r.getRemainCPUAndRAM(quota)
	if remainVcpus < basis.Vcpus*basis.Replica {
		return r.handleError.ErrQuotaNotEnough(ctx, fmt.Errorf("CPU剩余%d核", remainVcpus))
	}
	if remainRAM < basis.RAM*basis.Replica {
		return r.handleError.ErrQuotaNotEnough(ctx, fmt.Errorf("内存剩余%dGiB", remainRAM/1024))
	}

	if basis.Type == FlavorTypeCPU {
		return nil
	}

	remainVgpuCount, remainGpuCores, remainGpuMemory := r.getRemainGPU(quota, basis)
	if remainVgpuCount < basis.GpuFlavorInfo.VgpuCount*basis.Replica {
		return r.handleError.ErrQuotaNotEnough(ctx, fmt.Errorf("GPU数量剩余%d", remainVgpuCount))
	}
	if remainGpuCores < basis.GpuFlavorInfo.CoresPerVGpu*basis.GpuFlavorInfo.VgpuCount*basis.Replica {
		return r.handleError.ErrQuotaNotEnough(ctx, fmt.Errorf("GPU算力剩余%d", remainGpuCores))
	}
	if remainGpuMemory < basis.GpuFlavorInfo.MemoryPerVGpu*basis.GpuFlavorInfo.VgpuCount*basis.Replica {
		return r.handleError.ErrQuotaNotEnough(ctx, fmt.Errorf("GPU显存剩余%dGiB", remainGpuMemory/1024))
	}

	return nil
}

func (r *QuotaUsecase) getRemainCPUAndRAM(quota *Quota) (remainVcpus int64, remainRAM int64) {
	remainVcpus = quota.Vcpus - quota.UsedVcpus
	remainRAM = quota.RAM - quota.UsedRAM

	if quota.Edges.Parent != nil {
		parentQuota := quota.Edges.Parent
		parentRemainVcpus := parentQuota.Vcpus - parentQuota.UsedVcpus
		parentRemainRAM := parentQuota.RAM - parentQuota.UsedRAM
		if quota.Vcpus == 0 {
			remainVcpus = parentRemainVcpus
		} else {
			remainVcpus = min(remainVcpus, parentRemainVcpus)
		}
		if quota.RAM == 0 {
			remainRAM = parentRemainRAM
		} else {
			remainRAM = min(remainRAM, parentRemainRAM)
		}
	}
	return
}

func (r *QuotaUsecase) getRemainGPU(quota *Quota, basis *QuotaDeductionBasis) (remainVgpuCount int64, remainGpuCores int64, remainGpuMemory int64) {
	gpuQuotas := quota.Gpu.Shared
	if basis.Type == FlavorTypePrivateGPU {
		gpuQuotas = quota.Gpu.Private
	}

	foundVgpuCount, foundVgpuCores, foundVgpuMemory := false, false, false
	for _, gpu := range gpuQuotas {
		if gpu.Manufacturer == basis.GpuFlavorInfo.CardManufacturer && gpu.CardType == basis.GpuFlavorInfo.CardType {
			if gpu.VgpuCount > 0 {
				remainVgpuCount = gpu.VgpuCount - gpu.UsedVgpuCount
				foundVgpuCount = true
			}
			if gpu.Cores > 0 {
				remainGpuCores = gpu.Cores - gpu.UsedCores
				foundVgpuCores = true
			}
			if gpu.Memory > 0 {
				remainGpuMemory = gpu.Memory - gpu.UsedMemory
				foundVgpuMemory = true
			}
			break
		}
	}

	if quota.Edges.Parent == nil {
		return
	}

	parentGpuQuotas := quota.Edges.Parent.Gpu.Shared
	if basis.Type == FlavorTypePrivateGPU {
		parentGpuQuotas = quota.Edges.Parent.Gpu.Private
	}

	for _, gpu := range parentGpuQuotas {
		if gpu.Manufacturer == basis.GpuFlavorInfo.CardManufacturer && gpu.CardType == basis.GpuFlavorInfo.CardType {
			parentRemainVgpuCount := gpu.VgpuCount - gpu.UsedVgpuCount
			parentRemainGpuCores := gpu.Cores - gpu.UsedCores
			parentRemainGpuMemory := gpu.Memory - gpu.UsedMemory
			if !foundVgpuCount {
				remainVgpuCount = parentRemainVgpuCount
			} else {
				remainVgpuCount = min(remainVgpuCount, parentRemainVgpuCount)
			}
			if !foundVgpuCores {
				remainGpuCores = parentRemainGpuCores
			} else {
				remainGpuCores = min(remainGpuCores, parentRemainGpuCores)
			}
			if !foundVgpuMemory {
				remainGpuMemory = parentRemainGpuMemory
			} else {
				remainGpuMemory = min(remainGpuMemory, parentRemainGpuMemory)
			}
			break
		}
	}
	return
}

func (r *QuotaUsecase) updateGPUQuotas(quota, parentQuota *Quota, flavor *QuotaDeductionBasis, action string) error {
	gpuQuotas := quota.Gpu.Shared
	parentGpuQuotas := parentQuota.Gpu.Shared
	if flavor.Type == FlavorTypePrivateGPU {
		gpuQuotas = quota.Gpu.Private
		parentGpuQuotas = parentQuota.Gpu.Private
	}

	// Calculate GPU resource usage
	vgpuUsage := flavor.GpuFlavorInfo.VgpuCount
	coresUsage := flavor.GpuFlavorInfo.CoresPerVGpu * vgpuUsage
	memoryUsage := flavor.GpuFlavorInfo.MemoryPerVGpu * vgpuUsage

	// Update project quota
	for _, gpu := range gpuQuotas {
		if gpu.Manufacturer == flavor.GpuFlavorInfo.CardManufacturer &&
			gpu.CardType == flavor.GpuFlavorInfo.CardType {
			if action == QuotaOccupyActionConsume {
				gpu.UsedVgpuCount += vgpuUsage * flavor.Replica
				gpu.UsedCores += coresUsage * flavor.Replica
				gpu.UsedMemory += memoryUsage * flavor.Replica
			} else {
				gpu.UsedVgpuCount = int64(math.Max(0, float64(gpu.UsedVgpuCount-vgpuUsage*flavor.Replica)))
				gpu.UsedCores = int64(math.Max(0, float64(gpu.UsedCores-coresUsage*flavor.Replica)))
				gpu.UsedMemory = int64(math.Max(0, float64(gpu.UsedMemory-memoryUsage*flavor.Replica)))
			}
			break
		}
	}

	// Update parent quota
	for _, gpu := range parentGpuQuotas {
		if gpu.Manufacturer == flavor.GpuFlavorInfo.CardManufacturer &&
			gpu.CardType == flavor.GpuFlavorInfo.CardType {
			if action == QuotaOccupyActionConsume {
				gpu.UsedVgpuCount += vgpuUsage * flavor.Replica
				gpu.UsedCores += coresUsage * flavor.Replica
				gpu.UsedMemory += memoryUsage * flavor.Replica
			} else {
				gpu.UsedVgpuCount = int64(math.Max(0, float64(gpu.UsedVgpuCount-vgpuUsage*flavor.Replica)))
				gpu.UsedCores = int64(math.Max(0, float64(gpu.UsedCores-coresUsage*flavor.Replica)))
				gpu.UsedMemory = int64(math.Max(0, float64(gpu.UsedMemory-memoryUsage*flavor.Replica)))
			}
			break
		}
	}

	return nil
}

func (r *QuotaUsecase) ConsumeQuota(ctx context.Context, params *ConsumeQuotaParams) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	isExpectedStatus, err := r.isQuotaRecordStatus(ctx, params.ObjectType, params.ObjectUUID, QuotaOccupyStatusConsumed)
	if err != nil {
		return err
	}
	if isExpectedStatus {
		return nil
	}

	// Check if the quota is enough
	quota, err := r.repo.Detail(ctx, Owner{
		OwnerType: OwnerTypeProject,
		OwnerName: params.ProjectName,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if err := r.checkQuotaEnough(ctx, quota, params.Basis); err != nil {
		return err
	}

	// Get project quota and validate parent exists
	quota, parentQuota, err := r.getQuotaWithParent(ctx, params.ProjectName)
	if err != nil {
		return err
	}

	// Handle quota occupy record
	quotaRecord, err := r.prepareQuotaRecord(ctx, params, quota, params.Basis, QuotaOccupyStatusConsumed)
	if err != nil {
		return err
	}

	// Update resource quotas
	if err := r.updateResourceQuotas(quota, parentQuota, params.Basis, QuotaOccupyActionConsume); err != nil {
		return err
	}

	// Save all changes
	if err := r.saveQuotaChanges(ctx, quota, parentQuota, quotaRecord); err != nil {
		return err
	}

	return nil
}

func (r *QuotaUsecase) ReleaseQuota(ctx context.Context, params *ReleaseQuotaParams) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	isExpectedStatus, err := r.isQuotaRecordStatus(ctx, params.ObjectType, params.ObjectUUID, QuotaOccupyStatusReleased)
	if err != nil {
		return err
	}
	if isExpectedStatus {
		return nil
	}

	// Get project quota and validate parent exists
	quota, parentQuota, err := r.getQuotaWithParent(ctx, params.ProjectName)
	if err != nil {
		return err
	}

	// Handle quota occupy record
	quotaRecord, err := r.prepareQuotaRecord(ctx, params, quota, params.Basis, QuotaOccupyStatusReleased)
	if err != nil {
		return err
	}

	// Update resource quotas
	if err := r.updateResourceQuotas(quota, parentQuota, params.Basis, QuotaOccupyActionRelease); err != nil {
		return err
	}

	// Save all changes
	if err := r.saveQuotaChanges(ctx, quota, parentQuota, quotaRecord); err != nil {
		return err
	}

	return nil
}

// Helper methods for quota operations

func (r *QuotaUsecase) getQuotaWithParent(ctx context.Context, projectName string) (*Quota, *Quota, error) {
	quota, err := r.repo.Detail(ctx, Owner{
		OwnerType: OwnerTypeProject,
		OwnerName: projectName,
	})
	if err != nil {
		return nil, nil, r.handleError.ErrInternal(ctx, err)
	}

	parentQuota := quota.Edges.Parent
	if parentQuota == nil {
		return nil, nil, r.handleError.ErrInvalidInput(ctx, fmt.Errorf("quota %s has no parent", quota.OwnerName))
	}

	return quota, parentQuota, nil
}

func (r *QuotaUsecase) isQuotaRecordStatus(ctx context.Context, objectType string, objectUUID uuid.UUID, expectedStatus string) (bool, error) {
	if objectType == "" {
		return false, r.handleError.ErrInvalidInput(ctx, errors.New("objectType is required"))
	}
	quotaRecord, _ := r.repo.GetRecordByObject(ctx, objectType, objectUUID)
	if quotaRecord == nil {
		return false, nil
	}
	if quotaRecord.Status == expectedStatus {
		return true, nil
	}
	return false, nil
}

func (r *QuotaUsecase) prepareQuotaRecord(ctx context.Context, params any, quota *Quota, flavor *QuotaDeductionBasis, status string) (*QuotaOccupyRecord, error) {
	var objectUUID uuid.UUID
	var objectType string
	var projectName string
	var reason string

	switch p := params.(type) {
	case *ConsumeQuotaParams:
		objectType, objectUUID = p.ObjectType, p.ObjectUUID
		projectName = p.ProjectName
		reason = p.Reason
	case *ReleaseQuotaParams:
		objectType, objectUUID = p.ObjectType, p.ObjectUUID
		projectName = p.ProjectName
		reason = p.Reason
	default:
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("invalid params type"))
	}

	if objectType == "" {
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("invalid params"))
	}

	quotaRecord, _ := r.repo.GetRecordByObject(ctx, objectType, objectUUID)
	if quotaRecord != nil {
		if quotaRecord.Status == status {
			return nil, r.handleError.ErrInvalidInput(ctx, fmt.Errorf("%s %s has already %s quota, cannot %s", objectType, objectUUID, status, reason))
		}
		quotaRecord.Reasons = append(quotaRecord.Reasons, reason)
		quotaRecord.Status = status
		quotaRecord.Basis = flavor
	} else if status == QuotaOccupyStatusReleased {
		return nil, r.handleError.ErrInvalidInput(ctx, fmt.Errorf("%s %s has not been consumed, cannot release", objectType, objectUUID))
	} else {
		quotaRecord = &QuotaOccupyRecord{
			UUID:        kit.GeneratorUUID(),
			ObjectType:  objectType,
			ObjectUUID:  objectUUID,
			Basis:       flavor,
			ProjectName: projectName,
			QuotaID:     quota.ID,
			Status:      status,
			Reasons:     []string{reason},
		}
	}

	return quotaRecord, nil
}

func (r *QuotaUsecase) updateResourceQuotas(quota *Quota, parentQuota *Quota, flavor *QuotaDeductionBasis, action string) error {
	// Update CPU and RAM quotas
	if action == QuotaOccupyActionConsume {
		if quota.Vcpus != 0 {
			quota.UsedVcpus += flavor.Vcpus * flavor.Replica
		}
		parentQuota.UsedVcpus += flavor.Vcpus * flavor.Replica

		if quota.RAM != 0 {
			quota.UsedRAM += flavor.RAM * flavor.Replica
		}
		parentQuota.UsedRAM += flavor.RAM * flavor.Replica
	} else {
		if quota.Vcpus != 0 {
			quota.UsedVcpus = int64(math.Max(0, float64(quota.UsedVcpus-flavor.Vcpus*flavor.Replica)))
		}
		parentQuota.UsedVcpus = int64(math.Max(0, float64(parentQuota.UsedVcpus-flavor.Vcpus*flavor.Replica)))

		if quota.RAM != 0 {
			quota.UsedRAM = int64(math.Max(0, float64(quota.UsedRAM-flavor.RAM*flavor.Replica)))
		}
		parentQuota.UsedRAM = int64(math.Max(0, float64(parentQuota.UsedRAM-flavor.RAM*flavor.Replica)))
	}

	// Update GPU quotas if needed
	if flavor.Type != FlavorTypeCPU {
		if err := r.updateGPUQuotas(quota, parentQuota, flavor, action); err != nil {
			return err
		}
	}

	return nil
}

func (r *QuotaUsecase) saveQuotaChanges(ctx context.Context, quota *Quota, parentQuota *Quota, quotaRecord *QuotaOccupyRecord) error {
	if err := r.repo.Update(ctx, quota); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	if err := r.repo.Update(ctx, parentQuota); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	if err := r.repo.UpsertRecord(ctx, quotaRecord); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return nil
}

func (r *QuotaUsecase) ListByTypeAndNames(ctx context.Context, owner OwnerTypeAndNames) ([]*Quota, error) {
	return r.repo.ListByTypeAndNames(ctx, owner)
}
