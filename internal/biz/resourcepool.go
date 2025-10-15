package biz

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	vgpu "nova/protos/vgpu/v1"

	"github.com/go-kratos/kratos/v2/log"
)

const (
	GpuAllocationModeDefault   = "default"
	GpuAllocationModeShared    = "shared"
	GpuAllocationModeDedicated = "dedicated"
)

var GpuAllocationModes = []string{
	GpuAllocationModeDefault,
	GpuAllocationModeShared,
	GpuAllocationModeDedicated,
}

type ResourcePool struct {
	Name              string
	WorkspaceName     string
	GpuAllocationMode string
	Cards             []*Card
}

type AllocateToResourcePoolParams struct {
	ResourcePoolName string   `validate:"required"`
	AliasIDs         []string `validate:"required,dive,required"`
	TemplateName     string
}

type DeallocateFromResourcePoolParams struct {
	ResourcePoolName string   `validate:"required"`
	AliasIDs         []string `validate:"required,dive,required"`
}

type UpdateCardTemplateParams struct {
	ResourcePoolName string `validate:"required"`
	AliasID          string `validate:"required"`
	TemplateName     string `validate:"required"`
}

type ListResourcePoolParams struct {
	WorkspaceName string `validate:"required"`
}

type CheckFlavorResourcePoolAvailableParams struct {
	ResourcePoolName string `validate:"required"`
	Flavor           *Flavor
}

type GetCardModelsParams struct {
	WorkspaceName      string
	GpuAllocationTypes []string
}

type CardModels struct {
	Manufacturer string   `json:"manufacturer,omitempty"`
	Models       []string `json:"models,omitempty"`
}

type ResourcePoolUsecase struct {
	card        *CardUsecase
	quota       *QuotaUsecase
	handleError *cerrors.HandleError
	rpc         rpc.IRpcClient
}

func NewResourcePoolUsecase(card *CardUsecase, quota *QuotaUsecase, rpc rpc.IRpcClient, logger log.Logger) *ResourcePoolUsecase {
	return &ResourcePoolUsecase{
		card:        card,
		quota:       quota,
		handleError: cerrors.NewHandleError(logger),
		rpc:         rpc,
	}
}

func splitByLastDash(poolName string) (string, string) {
	idx := strings.LastIndex(poolName, "-")
	if idx == -1 {
		return poolName, ""
	}
	return poolName[:idx], poolName[idx+1:]
}

func (uc *ResourcePoolUsecase) Detail(ctx context.Context, resourcePoolName string) (*ResourcePool, error) {
	vGpuPoolClient, err := uc.rpc.VgpuPoolClient()
	if err != nil {
		return nil, uc.handleError.ErrInternal(ctx, err)
	}
	pool, err := vGpuPoolClient.GetPool(ctx, &vgpu.GetPoolRequest{
		Name: resourcePoolName,
	})
	if err != nil {
		return nil, uc.handleError.ErrNotFound(ctx, err)
	}
	workspaceName, gpuAllocationMode := splitByLastDash(pool.Name)
	resourcePool := &ResourcePool{
		Name:              pool.Name,
		WorkspaceName:     workspaceName,
		GpuAllocationMode: gpuAllocationMode,
	}
	cards, err := uc.card.List(ctx, ListCardParams{
		ResourcePool: pool.Name,
	})
	if err != nil {
		return nil, uc.handleError.ErrInternal(ctx, err)
	}
	resourcePool.Cards = cards
	return resourcePool, nil
}

func (uc *ResourcePoolUsecase) List(ctx context.Context, params *ListResourcePoolParams) ([]*ResourcePool, error) {
	if err := kit.Validate(params); err != nil {
		return nil, uc.handleError.ErrInvalidInput(ctx, err)
	}
	vGpuPoolClient, err := uc.rpc.VgpuPoolClient()
	if err != nil {
		return nil, uc.handleError.ErrInternal(ctx, err)
	}
	pools, err := vGpuPoolClient.GetAllPools(ctx, nil)
	if err != nil {
		return nil, uc.handleError.ErrInternal(ctx, err)
	}

	resourcePools := make([]*ResourcePool, 0)
	for _, pool := range pools.Pools {
		if !strings.HasPrefix(pool.Name, params.WorkspaceName+"-") {
			continue
		}
		resourcePool := &ResourcePool{
			Name:              pool.Name,
			WorkspaceName:     params.WorkspaceName,
			GpuAllocationMode: strings.TrimPrefix(pool.Name, params.WorkspaceName+"-"),
		}
		cards, err := uc.card.List(ctx, ListCardParams{
			ResourcePool: pool.Name,
		})
		if err != nil {
			return nil, uc.handleError.ErrInternal(ctx, err)
		}
		resourcePool.Cards = cards
		resourcePools = append(resourcePools, resourcePool)
	}
	return resourcePools, nil
}

func (uc *ResourcePoolUsecase) ListUnallocated(ctx context.Context, workspaceName WorkspaceName) ([]*Card, error) {
	if err := kit.Validate(workspaceName); err != nil {
		return nil, uc.handleError.ErrInvalidInput(ctx, err)
	}
	cards, err := uc.card.List(ctx, ListCardParams{
		ResourcePool: workspaceName.WorkspaceName + "-" + GpuAllocationModeDefault,
	})
	if err != nil {
		return nil, uc.handleError.ErrInternal(ctx, err)
	}
	return cards, nil
}

func (uc *ResourcePoolUsecase) AllocateToResourcePool(ctx context.Context, params *AllocateToResourcePoolParams) error {
	if err := kit.Validate(params); err != nil {
		return uc.handleError.ErrInvalidInput(ctx, err)
	}

	resourcePool, err := uc.Detail(ctx, params.ResourcePoolName)
	if err != nil {
		return uc.handleError.ErrNotFound(ctx, err)
	}

	vgpuPoolClient, err := uc.rpc.VgpuPoolClient()
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	// Update resource pool
	_, err = vgpuPoolClient.MigrateCardsInPool(ctx, &vgpu.MigrateResourcePoolRequest{
		From:        resourcePool.WorkspaceName + "-" + GpuAllocationModeDefault,
		To:          params.ResourcePoolName,
		CardAliasID: params.AliasIDs,
	})
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	// Update card template
	if params.TemplateName != "" {
		err = uc.card.UpdateCardTemplate(ctx, SetCardTemplateParams{
			TemplateName: params.TemplateName,
			AliasIDs:     params.AliasIDs,
		})
		if err != nil {
			return uc.handleError.ErrInternal(ctx, err)
		}
	}

	// Refresh workspace quota
	err = uc.quota.RefreshWorkspaceQuota(ctx, &RefreshWorkspaceQuotaParams{
		WorkspaceName:  resourcePool.WorkspaceName,
		AllocationMode: resourcePool.GpuAllocationMode,
	})
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	return nil
}

func (uc *ResourcePoolUsecase) DeallocateFromResourcePool(ctx context.Context, params *DeallocateFromResourcePoolParams) error {
	if err := kit.Validate(params); err != nil {
		return uc.handleError.ErrInvalidInput(ctx, err)
	}
	resourcePool, err := uc.Detail(ctx, params.ResourcePoolName)
	if err != nil {
		return uc.handleError.ErrNotFound(ctx, err)
	}

	cards, err := uc.card.List(ctx, ListCardParams{
		AliasIDs:     params.AliasIDs,
		ResourcePool: resourcePool.Name,
	})
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	for _, card := range cards {
		if card.IsInUse {
			return uc.handleError.ErrInvalidInput(ctx, fmt.Errorf("%s card is in use", card.Alias))
		}
	}

	vgpuPoolClient, err := uc.rpc.VgpuPoolClient()
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	_, err = vgpuPoolClient.MigrateCardsInPool(ctx, &vgpu.MigrateResourcePoolRequest{
		From:        resourcePool.Name,
		To:          resourcePool.WorkspaceName + "-" + GpuAllocationModeDefault,
		CardAliasID: params.AliasIDs,
	})
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	err = uc.quota.RefreshWorkspaceQuota(ctx, &RefreshWorkspaceQuotaParams{
		WorkspaceName:  resourcePool.WorkspaceName,
		AllocationMode: resourcePool.GpuAllocationMode,
	})
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (uc *ResourcePoolUsecase) UpdateCardTemplate(ctx context.Context, params *UpdateCardTemplateParams) error {
	if err := kit.Validate(params); err != nil {
		return uc.handleError.ErrInvalidInput(ctx, err)
	}
	resourcePool, err := uc.Detail(ctx, params.ResourcePoolName)
	if err != nil {
		return uc.handleError.ErrNotFound(ctx, err)
	}
	err = uc.card.UpdateCardTemplate(ctx, SetCardTemplateParams{
		TemplateName: params.TemplateName,
		AliasIDs:     []string{params.AliasID},
	})
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}
	err = uc.quota.RefreshWorkspaceQuota(ctx, &RefreshWorkspaceQuotaParams{
		WorkspaceName:  resourcePool.WorkspaceName,
		AllocationMode: resourcePool.GpuAllocationMode,
	})
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (uc *ResourcePoolUsecase) initWorkspaceResourcePool(ctx context.Context, workspaceName WorkspaceName) error {
	if err := kit.Validate(workspaceName); err != nil {
		return uc.handleError.ErrInvalidInput(ctx, err)
	}
	resourcePools, err := uc.List(ctx, &ListResourcePoolParams{
		WorkspaceName: workspaceName.WorkspaceName,
	})
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	vgpuPoolClient, err := uc.rpc.VgpuPoolClient()
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	existingModes := make(map[string]struct{}, len(resourcePools))
	for _, pool := range resourcePools {
		existingModes[pool.GpuAllocationMode] = struct{}{}
	}
	for _, mode := range GpuAllocationModes {
		if _, exists := existingModes[mode]; !exists {
			_, err = vgpuPoolClient.CreatePool(ctx, &vgpu.CreatePoolRequest{
				Name: fmt.Sprintf("%s-%s", workspaceName.WorkspaceName, mode),
			})
			if err != nil {
				return uc.handleError.ErrInternal(ctx, err)
			}
		}
	}
	return nil
}

func (uc *ResourcePoolUsecase) deleteWorkspaceResourcePool(ctx context.Context, workspaceName WorkspaceName) error {
	if err := kit.Validate(workspaceName); err != nil {
		return uc.handleError.ErrInvalidInput(ctx, err)
	}

	resourcePools, err := uc.List(ctx, &ListResourcePoolParams{
		WorkspaceName: workspaceName.WorkspaceName,
	})
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	vgpuPoolClient, err := uc.rpc.VgpuPoolClient()
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	for _, resourcePool := range resourcePools {
		_, err = vgpuPoolClient.DeletePool(ctx, &vgpu.DeletePoolRequest{
			Name: resourcePool.Name,
		})
		if err != nil {
			return uc.handleError.ErrInternal(ctx, err)
		}
	}

	return nil
}

func (uc *ResourcePoolUsecase) CheckFlavorAvailable(ctx context.Context, params CheckFlavorResourcePoolAvailableParams) error {
	if err := kit.Validate(params); err != nil {
		return uc.handleError.ErrInvalidInput(ctx, err)
	}

	resourcePool, err := uc.Detail(ctx, params.ResourcePoolName)
	if err != nil {
		return uc.handleError.ErrNotFound(ctx, err)
	}

	nodeNames := make([]string, 0)
	nodeCards := make(map[string][]*Card)
	for _, card := range resourcePool.Cards {
		if _, ok := nodeCards[card.NodeName]; !ok {
			nodeCards[card.NodeName] = make([]*Card, 0)
		}
		nodeCards[card.NodeName] = append(nodeCards[card.NodeName], card)
		if !slices.Contains(nodeNames, card.NodeName) {
			nodeNames = append(nodeNames, card.NodeName)
		}
	}

	nodeClient, err := uc.rpc.VgpuNodeClient()
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	nodes, err := nodeClient.GetNodes(ctx, &vgpu.GetNodesReq{
		Filters:     &vgpu.NodeFilters{},
		PageRequest: &vgpu.PageRequest{},
	})
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	nodeMap := make(map[string]*vgpu.NodeReply)
	for _, node := range nodes.List {
		nodeMap[node.Name] = node
	}

	gpus, err := nodeClient.GetAllGPUs(ctx, &vgpu.GetAllGpusReq{
		Filters: &vgpu.GetAllGpusReq_Filters{
			NodeNames: nodeNames,
		},
	})
	if err != nil {
		return uc.handleError.ErrInternal(ctx, err)
	}

	gpuMap := make(map[string]*vgpu.GPUReply)
	for _, gpu := range gpus.List {
		gpuMap[gpu.Alias] = gpu
	}

	if params.Flavor.GpuFlavorInfo.UsageMode == GpuFlavorUsageModeMig {
		return uc.checkMigFlavor(ctx, params.Flavor, nodeCards, nodeMap, gpuMap)
	}
	return uc.checkCommonFlavor(ctx, params.Flavor, nodeCards, nodeMap, gpuMap)
}

func (uc *ResourcePoolUsecase) checkCommonFlavor(ctx context.Context, flavor *Flavor, nodeCards map[string][]*Card, nodeMap map[string]*vgpu.NodeReply, gpuMap map[string]*vgpu.GPUReply) error {
	for nodeName, cards := range nodeCards {
		node, ok := nodeMap[nodeName]
		if !ok || !node.IsSchedulable || !node.IsReady {
			continue
		}
		needBatchCount := flavor.GpuFlavorInfo.VgpuCount
		if len(cards) < int(needBatchCount) {
			continue
		}
		for _, card := range cards {
			gpuReply, ok := gpuMap[card.Alias]
			if !ok || !gpuReply.Health || !gpuReply.IsOnline {
				continue
			}
			canSchedule := false
			if card.Model == flavor.CardType {
				usedMemory := int64(gpuReply.MemoryUsed)
				usedCore := int64(gpuReply.CoreUsed)
				usedVGpu := int64(gpuReply.VgpuUsed)

				if usedMemory+flavor.GpuFlavorInfo.MemoryPerVGpu > int64(card.MemoryTotal) {
					continue
				}
				if usedCore+flavor.GpuFlavorInfo.CoresPerVGpu > int64(card.CoreTotal) {
					continue
				}
				if usedVGpu+1 > int64(card.VgpuTotal) {
					continue
				}
				canSchedule = true
			}
			if canSchedule {
				needBatchCount--
				if needBatchCount == 0 {
					return nil
				}
			}
		}
	}
	return errors.New("所有节点都不能满足规格需求")
}

func (uc *ResourcePoolUsecase) checkMigFlavor(_ context.Context, flavor *Flavor, nodeCards map[string][]*Card, nodeMap map[string]*vgpu.NodeReply, gpuMap map[string]*vgpu.GPUReply) error {
	for nodeName, cards := range nodeCards {
		node, ok := nodeMap[nodeName]
		if node.Mode != "mig" {
			continue
		}
		if !ok || !node.IsSchedulable || !node.IsReady {
			continue
		}
		needBatchCount := flavor.GpuFlavorInfo.VgpuCount
		if len(cards) < int(needBatchCount) {
			continue
		}
		for _, card := range cards {
			gpu, ok := gpuMap[card.Alias]
			if !ok || !gpu.Health || !gpu.IsOnline {
				continue
			}
			canSchedule := false
			if gpu.Mode == "mig" && gpu.Type == flavor.CardType {
				if len(gpu.MigTemplateUsage) == 0 {
					canSchedule = true
				} else {
					for _, migTemplate := range gpu.MigTemplateUsage {
						if !migTemplate.Inuse && migTemplate.Name == flavor.GpuFlavorName {
							canSchedule = true
							break
						}
					}
				}
			}
			if canSchedule {
				needBatchCount--
				if needBatchCount == 0 {
					return nil
				}
			}
		}
	}
	return errors.New("所有节点都不能满足规格需求")
}

func (uc *ResourcePoolUsecase) GetCardModels(ctx context.Context, params GetCardModelsParams) ([]*CardModels, error) {
	if params.WorkspaceName == "" {
		return []*CardModels{}, nil
	}
	resourcePools, err := uc.List(ctx, &ListResourcePoolParams{
		WorkspaceName: params.WorkspaceName,
	})
	if err != nil {
		return nil, uc.handleError.ErrInternal(ctx, err)
	}

	manufacturerMap := make(map[string][]string)

	for _, resourcePool := range resourcePools {
		if slices.Contains(params.GpuAllocationTypes, resourcePool.GpuAllocationMode) {
			for _, card := range resourcePool.Cards {
				if _, ok := manufacturerMap[card.Manufacturer]; !ok {
					manufacturerMap[card.Manufacturer] = make([]string, 0)
				}
				manufacturerMap[card.Manufacturer] = append(manufacturerMap[card.Manufacturer], card.Model)
			}
		}
	}

	res := make([]*CardModels, 0)
	for manufacturer, models := range manufacturerMap {
		res = append(res, &CardModels{
			Manufacturer: manufacturer,
			Models:       kit.Uniq(models),
		})
	}
	return res, nil
}
