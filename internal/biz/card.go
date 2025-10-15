package biz

import (
	"context"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"
	vgpu "nova/protos/vgpu/v1"

	"github.com/go-kratos/kratos/v2/log"
)

type Card struct {
	Alias        string
	GpuID        string
	Memory       int32
	Manufacturer string
	Model        string
	NodeName     string
	NodeMode     string
	VgpuTotal    int32
	CoreTotal    int32
	MemoryTotal  int32
	TemplateName string
	DevicePlugin string
	IsInUse      bool
}

type ListCardParams struct {
	AliasID      string
	AliasIDs     []string
	Type         string
	NodeName     string
	NodeNames    []string
	Provider     string
	Uuid         string
	ResourcePool string
}

type SetCardTemplateParams struct {
	TemplateName string   `validate:"required"`
	AliasIDs     []string `validate:"required,dive,required"`
}

type ListCardFromVGPUReq struct {
	AliasID   string
	AliasIDs  []string
	Type      string
	NodeName  string
	NodeNames []string
	Provider  string
}

type ListFromVGPUResp struct {
	List []*ListCardItem
}

func NewListCardResp() *ListFromVGPUResp {
	return &ListFromVGPUResp{
		List: []*ListCardItem{},
	}
}

type ListCardItem struct {
	Uuid            string   `json:"uuid,omitempty"`
	NodeName        string   `json:"node_name,omitempty"`
	Type            string   `json:"type,omitempty"`
	Manufacturer    string   `json:"manufacturer,omitempty"`
	VgpuUsed        int32    `json:"vgpu_used,omitempty"`
	VgpuTotal       int32    `json:"vgpu_total,omitempty"`
	CoreUsed        int32    `json:"core_used,omitempty"`
	CoreTotal       int32    `json:"core_total,omitempty"`
	MemoryUsed      int32    `json:"memory_used,omitempty"`
	MemoryTotal     int32    `json:"memory_total,omitempty"`
	NodeUid         string   `json:"node_uid,omitempty"`
	SchedulerPolicy string   `json:"scheduler_policy,omitempty"`
	Health          bool     `json:"health,omitempty"`
	IsExternal      bool     `json:"is_external,omitempty"`
	Alias           string   `json:"alias,omitempty"`
	P2P             []string `json:"p2p,omitempty"`
	Id              string   `json:"id,omitempty"`
	IsEnabled       bool     `json:"is_enabled,omitempty"`
}

type CardUsecase struct {
	rpc         rpc.IRpcClient
	handleError *cerrors.HandleError
}

func NewCardUsecase(rpc rpc.IRpcClient, logger log.Logger) *CardUsecase {
	return &CardUsecase{
		rpc:         rpc,
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *CardUsecase) Detail(ctx context.Context, aliasID string) (*Card, error) {
	vGPUNodeClient, err := r.rpc.VgpuNodeClient()
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	gpusReply, err := vGPUNodeClient.GetGPU(ctx, &vgpu.GetGpuReq{
		AliasId: aliasID,
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	return &Card{
		Alias:        gpusReply.Alias,
		GpuID:        gpusReply.Id,
		Memory:       gpusReply.MemoryTotal,
		Manufacturer: gpusReply.Manufacturer,
		Model:        gpusReply.Type,
		NodeName:     gpusReply.NodeName,
		NodeMode:     gpusReply.Mode,
		VgpuTotal:    gpusReply.VgpuTotal,
		CoreTotal:    gpusReply.CoreTotal,
		MemoryTotal:  gpusReply.MemoryTotal,
		TemplateName: gpusReply.Template,
		DevicePlugin: gpusReply.DevicePlugin,
		IsInUse:      gpusReply.VgpuUsed > 0,
	}, nil
}

func (r *CardUsecase) List(ctx context.Context, params ListCardParams) ([]*Card, error) {
	vGPUNodeClient, err := r.rpc.VgpuNodeClient()
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	gpusReply, err := vGPUNodeClient.GetAllGPUs(ctx, &vgpu.GetAllGpusReq{
		Filters: &vgpu.GetAllGpusReq_Filters{
			AliasId:      params.AliasID,
			AliasIds:     params.AliasIDs,
			Type:         params.Type,
			NodeName:     params.NodeName,
			NodeNames:    params.NodeNames,
			Provider:     params.Provider,
			Uuid:         params.Uuid,
			ResourcePool: params.ResourcePool,
		},
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	cards := make([]*Card, 0)
	for _, g := range gpusReply.List {
		cards = append(cards, &Card{
			Alias:        g.Alias,
			GpuID:        g.Id,
			Memory:       g.MemoryTotal,
			Manufacturer: g.Manufacturer,
			Model:        g.Type,
			NodeName:     g.NodeName,
			NodeMode:     g.Mode,
			VgpuTotal:    g.VgpuTotal,
			CoreTotal:    g.CoreTotal,
			MemoryTotal:  g.MemoryTotal,
			TemplateName: g.Template,
			DevicePlugin: g.DevicePlugin,
			IsInUse:      g.VgpuUsed > 0,
		})
	}
	return cards, nil
}

func (r *CardUsecase) UpdateCardTemplate(ctx context.Context, params SetCardTemplateParams) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	templateClient, err := r.rpc.VgpuTemplateClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	_, err = templateClient.UpdateTemplateToCardAndApply(ctx, &vgpu.SetTemplateToCardRequest{
		TemplateToCard: map[string]*vgpu.CardUUIDs{
			params.TemplateName: {
				Values: params.AliasIDs,
			},
		},
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}
