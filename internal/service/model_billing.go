package service

import (
	"context"

	"github.com/jinzhu/copier"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"nova/internal/biz"
	"nova/internal/kit"
	"nova/internal/kit/middleware/auth"
	pb "nova/protos/nova/v1"
)

type ModelBillingService struct {
	mb *biz.ModelBillingUsecase
	m  *biz.ModelUsecase
	pb.UnimplementedModelBillingServiceServer
}

func NewModelBillingService(mb *biz.ModelBillingUsecase, m *biz.ModelUsecase) *ModelBillingService {
	return &ModelBillingService{
		mb: mb,
		m:  m,
	}
}

func (s *ModelBillingService) List(ctx context.Context, req *pb.ListModelBillingsReq) (*pb.ModelBillings, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	params := &biz.ListModelBillingSearchParams{}
	filters := req.GetFilters()
	if filters != nil {
		copier.Copy(params, filters)
	}
	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	modelBillings, err := s.mb.List(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.ModelBillings{}
	if err := copier.CopyWithOption(&result.List, modelBillings, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}

func (s *ModelBillingService) TotalCount(ctx context.Context, req *pb.ListModelBillingSearchParams) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	params := &biz.ListModelBillingSearchParams{}
	copier.Copy(&params, req)

	total, err := s.mb.Total(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Total{Total: int64(total)}, nil
}

func (s *ModelBillingService) ListByUser(ctx context.Context, req *pb.ListModelBillingsByUserReq) (*pb.ModelBillings, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	userinfo, err := auth.GetUserInfo(ctx)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	params := &biz.ListModelBillingSearchParams{}
	filters := req.GetFilters()
	if filters != nil {
		copier.Copy(params, filters)
	}
	params.Username = &wrapperspb.StringValue{Value: userinfo.Username}
	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	modelBillings, err := s.mb.List(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.ModelBillings{}
	if err := copier.CopyWithOption(&result.List, modelBillings, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}

func (s *ModelBillingService) TotalCountByUser(ctx context.Context, req *pb.ListModelBillingByUserSearchParams) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	userinfo, err := auth.GetUserInfo(ctx)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	params := &biz.ListModelBillingSearchParams{}
	copier.Copy(params, req)
	params.Username = &wrapperspb.StringValue{Value: userinfo.Username}

	total, err := s.mb.Total(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Total{Total: int64(total)}, nil
}

func (s *ModelBillingService) TopNSystemCallTimes(ctx context.Context, req *pb.TopNSystemsReq) (*pb.TopN, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelSystem, Resource: biz.ModelBillingResourceCallTimes}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TopN(ctx, params, 5)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) TopNSystemWorkspaceCallTimes(ctx context.Context, req *pb.TopNSystemsReq) (*pb.TopN, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelSystemWorkspace, Resource: biz.ModelBillingResourceCallTimes}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TopN(ctx, params, 5)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) TopNSystemAmount(ctx context.Context, req *pb.TopNSystemsReq) (*pb.TopN, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelSystem, Resource: biz.ModelBillingResourceAmount}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TopNAmount(ctx, params, 5)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) TopNSystemWorkspaceAmount(ctx context.Context, req *pb.TopNSystemsReq) (*pb.TopN, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelSystemWorkspace, Resource: biz.ModelBillingResourceAmount}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TopNAmount(ctx, params, 5)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) TimelineAggregateAmountSystem(ctx context.Context, req *pb.TimelineAggregateSystemReq) (*pb.TimelineAggregateAmounts, error) {
	model := &biz.TimelineAggregateModel{
		Level:        biz.ModelBillingLevelSystem,
		TimelineUnit: biz.ModelBillingTimelineUnit(req.TimelineUnit),
	}
	if req != nil {
		if err := copier.CopyWithOption(model, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TimelineAggregate(ctx, model)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TimelineAggregateAmounts{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) TimelineAggregateAmountSystemWorkspace(ctx context.Context, req *pb.TimelineAggregateSystemWorkspaceReq) (*pb.TimelineAggregateAmounts, error) {
	model := &biz.TimelineAggregateModel{
		Level:        biz.ModelBillingLevelSystemWorkspace,
		TimelineUnit: biz.ModelBillingTimelineUnit(req.TimelineUnit),
	}
	if req != nil {
		if err := copier.CopyWithOption(model, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TimelineAggregate(ctx, model)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TimelineAggregateAmounts{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) ListSystemModelDetail(ctx context.Context, req *pb.ListSystemModelDetailReq) (*pb.ListSystemModelDetailResp, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelSystem}
	if req != nil {
		if err := copier.CopyWithOption(params, req.Filters, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.mb.AggregateList(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.ListSystemModelDetailResp{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) SystemModelDetailTotal(ctx context.Context, req *pb.ListModelDetailSearchParams) (*pb.Total, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelSystem}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	total, err := s.mb.AggregateTotal(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *ModelBillingService) ListSystemWorkspaceModelDetail(ctx context.Context, req *pb.ListSystemWorkspaceModelDetailReq) (*pb.ListSystemWorkspaceModelDetailResp, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelSystemWorkspace}
	if req != nil {
		if err := copier.CopyWithOption(params, req.Filters, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.mb.AggregateList(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.ListSystemWorkspaceModelDetailResp{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) SystemModelWorkspaceDetailTotal(ctx context.Context, req *pb.ListSystemWorkspaceModelDetailSearchParams) (*pb.Total, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelSystemWorkspace}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	total, err := s.mb.AggregateTotal(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *ModelBillingService) TopNModelWorkspaceCallTimes(ctx context.Context, req *pb.TopNModelWorkspaceReq) (*pb.TopN, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelModel, Resource: biz.ModelBillingResourceCallTimes}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TopN(ctx, params, 5)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) TopNModelWorkspaceAmount(ctx context.Context, req *pb.TopNModelWorkspaceReq) (*pb.TopN, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelModel, Resource: biz.ModelBillingResourceAmount}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TopNAmount(ctx, params, 5)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) TimelineAggregateAmountModelWorkspace(ctx context.Context, req *pb.TimelineAggregateModelWorkspaceReq) (*pb.TimelineAggregateAmounts, error) {
	model := &biz.TimelineAggregateModel{
		Level: biz.ModelBillingLevelModel,
	}
	if req != nil {
		if err := copier.CopyWithOption(model, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TimelineAggregate(ctx, model)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TimelineAggregateAmounts{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) GetModelOverview(ctx context.Context, req *pb.OverviewReq) (*pb.ModelOverviewResp, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelModel}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.ModelOverview(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.ModelOverviewResp{}
	if err := copier.Copy(&result, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) ListModelWorkspaceDetail(ctx context.Context, req *pb.ListModelWorkspaceDetailReq) (*pb.ListModelWorkspaceDetailResp, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelModel}
	if req != nil {
		if err := copier.CopyWithOption(params, req.Filters, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.mb.AggregateList(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.ListModelWorkspaceDetailResp{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) ModelWorkspaceDetailTotal(ctx context.Context, req *pb.ListModelWorkspaceDetailSearchParams) (*pb.Total, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelModel}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	total, err := s.mb.AggregateTotal(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *ModelBillingService) TopNWorkspaceUserCallTimes(ctx context.Context, req *pb.TopNWorkspaceUserReq) (*pb.TopN, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelWorkspaceUser, Resource: biz.ModelBillingResourceCallTimes}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TopN(ctx, params, 5)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) TopNWorkspaceUserModelCallTimes(ctx context.Context, req *pb.TopNWorkspaceUserReq) (*pb.TopN, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelWorkspaceModel, Resource: biz.ModelBillingResourceCallTimes}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TopN(ctx, params, 5)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) TopNWorkspaceUserAmount(ctx context.Context, req *pb.TopNWorkspaceUserReq) (*pb.TopN, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelWorkspaceUser, Resource: biz.ModelBillingResourceAmount}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TopNAmount(ctx, params, 5)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) TopNWorkspaceUserModelAmount(ctx context.Context, req *pb.TopNWorkspaceUserReq) (*pb.TopN, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelWorkspaceModel, Resource: biz.ModelBillingResourceAmount}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TopNAmount(ctx, params, 5)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) TimelineAggregateAmountWorkspaceUser(ctx context.Context, req *pb.TimelineAggregateWorkspaceModelReq) (*pb.TimelineAggregateAmounts, error) {
	model := &biz.TimelineAggregateModel{
		Level: biz.ModelBillingLevelWorkspaceModel,
	}
	if req != nil {
		if err := copier.CopyWithOption(model, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TimelineAggregate(ctx, model)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TimelineAggregateAmounts{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) GetWorkspaceModelOverview(ctx context.Context, req *pb.OverviewReq) (*pb.WorkspaceOverviewResp, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelWorkspaceUser}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.ModelOverview(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.WorkspaceOverviewResp{}
	if err := copier.Copy(&result, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) ListWorkspaceUserDetail(ctx context.Context, req *pb.ListWorkspaceUserDetailReq) (*pb.ListWorkspaceUserDetailResp, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelWorkspaceUser}
	if req != nil {
		if err := copier.CopyWithOption(params, req.Filters, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.mb.AggregateList(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.ListWorkspaceUserDetailResp{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) WorkspaceUserDetailTotal(ctx context.Context, req *pb.ListWorkspaceDetailSearchParams) (*pb.Total, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelWorkspaceUser}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	total, err := s.mb.AggregateTotal(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *ModelBillingService) TimelineAggregateAmountUser(ctx context.Context, req *pb.TimelineAggregateUserReq) (*pb.TimelineAggregateAmounts, error) {
	model := &biz.TimelineAggregateModel{
		Level: biz.ModelBillingLevelUser,
	}
	if req != nil {
		if err := copier.CopyWithOption(model, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.mb.TimelineAggregate(ctx, model)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TimelineAggregateAmounts{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) ListUserDetail(ctx context.Context, req *pb.ListUserDetailReq) (*pb.ListUserDetailResp, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelUser}
	if req != nil {
		if err := copier.CopyWithOption(params, req.Filters, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.mb.AggregateList(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.ListUserDetailResp{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ModelBillingService) UserDetailTotal(ctx context.Context, req *pb.ListUserDetailSearchParams) (*pb.Total, error) {
	params := &biz.AggregateModelBillingBaseParams{Level: biz.ModelBillingLevelUser}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	total, err := s.mb.AggregateTotal(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}
