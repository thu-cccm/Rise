package service

import (
	"context"

	"nova/internal/biz"

	pb "nova/protos/nova/v1"

	"github.com/jinzhu/copier"
)

type ResourcePoolService struct {
	resourcePool *biz.ResourcePoolUsecase
	card         *biz.CardUsecase
	pb.UnimplementedResourcePoolServiceServer
}

func NewResourcePoolService(resourcePool *biz.ResourcePoolUsecase, card *biz.CardUsecase) *ResourcePoolService {
	return &ResourcePoolService{
		resourcePool: resourcePool,
		card:         card,
	}
}

func (s *ResourcePoolService) List(ctx context.Context, req *pb.WorkspaceName) (*pb.ResourcePools, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	resourcePools, err := s.resourcePool.List(ctx, &biz.ListResourcePoolParams{WorkspaceName: req.WorkspaceName})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	res := &pb.ResourcePools{}
	err = copier.Copy(&res.List, &resourcePools)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return res, nil
}

func (s *ResourcePoolService) ListUnallocated(ctx context.Context, req *pb.WorkspaceName) (*pb.Cards, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	cards, err := s.resourcePool.ListUnallocated(ctx, biz.WorkspaceName{WorkspaceName: req.WorkspaceName})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	res := &pb.Cards{}
	err = copier.Copy(&res.List, &cards)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return res, nil
}

func (s *ResourcePoolService) AllocateToResourcePool(ctx context.Context, req *pb.AllocateToResourcePoolReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.resourcePool.AllocateToResourcePool(ctx, &biz.AllocateToResourcePoolParams{
		ResourcePoolName: req.ResourcePoolName,
		AliasIDs:         req.AliasIDs,
		TemplateName:     req.TemplateName,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *ResourcePoolService) DeallocateFromResourcePool(ctx context.Context, req *pb.DeallocateFromResourcePoolReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.resourcePool.DeallocateFromResourcePool(ctx, &biz.DeallocateFromResourcePoolParams{
		ResourcePoolName: req.ResourcePoolName,
		AliasIDs:         req.AliasIDs,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *ResourcePoolService) UpdateCardTemplate(ctx context.Context, req *pb.UpdateCardTemplateReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.resourcePool.UpdateCardTemplate(ctx, &biz.UpdateCardTemplateParams{
		ResourcePoolName: req.ResourcePoolName,
		AliasID:          req.AliasID,
		TemplateName:     req.TemplateName,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *ResourcePoolService) GetCardModels(ctx context.Context, req *pb.GetCardModelsReq) (*pb.CardModels, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	cardModels, err := s.resourcePool.GetCardModels(ctx, biz.GetCardModelsParams{
		WorkspaceName:      req.WorkspaceName,
		GpuAllocationTypes: req.GpuAllocationTypes,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	res := &pb.CardModels{
		List: make([]*pb.CardModel, 0),
	}
	for _, cardModel := range cardModels {
		res.List = append(res.List, &pb.CardModel{
			Manufacturer: cardModel.Manufacturer,
			Models:       cardModel.Models,
		})
	}
	return res, nil
}
