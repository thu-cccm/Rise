package service

import (
	"context"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type FlavorService struct {
	flavor *biz.FlavorUsecase
	pb.UnimplementedFlavorServiceServer
}

func NewFlavorService(flavor *biz.FlavorUsecase) *FlavorService {
	return &FlavorService{
		flavor: flavor,
	}
}

func (s *FlavorService) Create(ctx context.Context, req *pb.CreateFlavorReq) (*pb.Flavor, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	bizFlavor := &biz.Flavor{}
	err := copier.Copy(bizFlavor, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	flavor, err := s.flavor.Create(ctx, bizFlavor)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Flavor{}

	if err := copier.Copy(result, flavor); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *FlavorService) TotalCount(ctx context.Context, req *pb.FlavorFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListFlavorParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.flavor.Total(ctx, param)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *FlavorService) List(ctx context.Context, req *pb.FlavorReq) (*pb.Flavors, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListFlavorParams{}
	if err := copier.Copy(param, filters); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.flavor.List(ctx, param, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.Flavors{List: []*pb.Flavor{}}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *FlavorService) Delete(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.flavor.Delete(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *FlavorService) ChangeNameAndDescription(ctx context.Context, req *pb.ChangeNameAndDescriptionReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	vo := biz.ChangeFlavorVO{
		Name:        req.GetName(),
		Description: req.GetDescription(),
	}
	if err := s.flavor.ChangeNameAndDescription(ctx, uuid, vo); err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *FlavorService) Enabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	if err := s.flavor.Enabled(ctx, uuid); err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *FlavorService) Disabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	if err := s.flavor.Disabled(ctx, uuid); err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *FlavorService) Exist(ctx context.Context, req *pb.ExistFlavorReq) (*pb.ExistFlavorResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}
	exist, err := s.flavor.Exist(ctx, &biz.ExistFlavorParams{
		Name: req.GetName(),
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.ExistFlavorResp{Exist: exist}, nil
}
