package service

import (
	"context"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/jinzhu/copier"
)

type StatusConditionService struct {
	usecase *biz.StatusConditionUsecase
	pb.UnimplementedStatusConditionServiceServer
}

func NewStatusConditionService(usecase *biz.StatusConditionUsecase) *StatusConditionService {
	return &StatusConditionService{
		usecase: usecase,
	}
}

func (s *StatusConditionService) List(ctx context.Context, req *pb.ListStatusConditionReq) (*pb.StatusConditions, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	if req.GetFilters() == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	params := &biz.ListStatusConditionParams{}
	if err := copier.Copy(params, req.GetFilters()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	conditions, err := s.usecase.List(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.StatusConditions{}
	if err := copier.CopyWithOption(
		&result.List,
		conditions,
		multiConverterOption(timeToStrConverter()),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *StatusConditionService) TotalCount(ctx context.Context, req *pb.StatusConditionFilters) (*pb.Total, error) {
	param := &biz.ListStatusConditionParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError("%s", err.Error())
	}

	total, err := s.usecase.Total(ctx, param)
	if err != nil {
		return nil, pb.ErrorDomainError("%s", err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}
