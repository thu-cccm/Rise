package service

import (
	"context"

	"nova/internal/biz"
	"nova/internal/kit"
	"nova/internal/kit/cerrors"

	pb "nova/protos/nova/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/jinzhu/copier"
)

type RecycleStrategyService struct {
	uc          *biz.RecycleStrategyUsecase
	handleError *cerrors.HandleError
	pb.UnimplementedRecycleStrategyServiceServer
}

func NewRecycleStrategyService(
	uc *biz.RecycleStrategyUsecase,
	logger log.Logger,
) *RecycleStrategyService {
	return &RecycleStrategyService{
		uc:          uc,
		handleError: cerrors.NewHandleError(logger),
	}
}

func (s *RecycleStrategyService) RecycleResourcesByMonitor(ctx context.Context) error {
	err := s.uc.RecycleResourcesByMonitor(ctx)
	if err != nil {
		return s.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (s *RecycleStrategyService) UpsertRecycleStrategy(ctx context.Context, req *pb.RecycleStrategy) (*pb.Empty, error) {
	vo := &biz.RecycleStrategyVO{}
	if err := copier.Copy(vo, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	err := s.uc.UpsertRecycleStrategy(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Empty{}, nil
}

func (s *RecycleStrategyService) TotalCount(
	ctx context.Context,
	req *pb.RecycleStrategyFilters,
) (*pb.Total, error) {
	params := &biz.ListRecycleStrategyParams{}
	if req != nil {
		if err := copier.Copy(params, req); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	total, err := s.uc.Total(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *RecycleStrategyService) Search(ctx context.Context, req *pb.RecycleStrategyReq) (*pb.RecycleStrategys, error) {
	params := &biz.ListRecycleStrategyParams{}
	if req.GetFilters() != nil {
		if err := copier.Copy(params, req.GetFilters()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}
	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.uc.List(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.RecycleStrategys{
		List: []*pb.RecycleStrategy{},
	}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *RecycleStrategyService) DeleteRecycleStrategy(ctx context.Context, req *pb.RecycleStrategy) (*pb.Empty, error) {
	err := s.uc.DeleteRecycleStrategy(ctx, biz.RecycleStrategyLevel(req.GetLevel()), req.GetWorkspaceName(), req.GetName(), req.GetCategory())
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Empty{}, nil
}

func (s *RecycleStrategyService) ExistRecycleStrategy(ctx context.Context, req *pb.RecycleStrategy) (*pb.ExistRecycleStrategyResp, error) {
	exist, err := s.uc.Exist(ctx, biz.RecycleStrategyLevel(req.GetLevel()), req.GetWorkspaceName(), req.GetName(), req.GetCategory())
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.ExistRecycleStrategyResp{Exist: exist}, nil
}
