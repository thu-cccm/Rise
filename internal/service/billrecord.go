package service

import (
	"context"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/jinzhu/copier"
)

type BillRecordService struct {
	billRecord *biz.BillRecordUsecase
	pb.UnimplementedBillRecordServiceServer
}

func NewBillRecordService(billRecord *biz.BillRecordUsecase) *BillRecordService {
	return &BillRecordService{
		billRecord: billRecord,
	}
}

func (s *BillRecordService) TotalCount(ctx context.Context, req *pb.BillRecordFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListBillRecordParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.billRecord.Total(ctx, param)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *BillRecordService) List(ctx context.Context, req *pb.BillRecordReq) (*pb.BillRecords, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListBillRecordParams{}
	if err := copier.Copy(param, filters); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.billRecord.List(ctx, param, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.BillRecords{List: []*pb.BillRecord{}}
	if err := copier.CopyWithOption(
		&result.List,
		list,
		timeToStrOption(),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) TotalCountSystem(ctx context.Context, req *pb.BillRecordAggregateFilters) (*pb.Total, error) {
	params := &biz.AggregateBillRecordBaseParams{Level: biz.BillRecordLevelSystem}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	total, err := s.billRecord.AggregateTotal(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *BillRecordService) ListSystem(ctx context.Context, req *pb.BillRecordAggregateReq) (*pb.BillRecords, error) {
	filters := req.GetFilters()

	param := &biz.AggregateBillRecordBaseParams{Level: biz.BillRecordLevelSystem}
	if filters != nil {
		if err := copier.CopyWithOption(param, filters, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.billRecord.AggregateList(ctx, param, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.BillRecords{List: []*pb.BillRecord{}}
	if err := copier.CopyWithOption(
		&result.List,
		list,
		timeToStrOption(),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) TotalCountWorkspace(ctx context.Context, req *pb.BillRecordAggregateFilters) (*pb.Total, error) {
	params := &biz.AggregateBillRecordBaseParams{Level: biz.BillRecordLevelWorkspace}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	total, err := s.billRecord.AggregateTotal(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *BillRecordService) ListWorkspace(ctx context.Context, req *pb.BillRecordAggregateReq) (*pb.BillRecords, error) {
	filters := req.GetFilters()

	param := &biz.AggregateBillRecordBaseParams{Level: biz.BillRecordLevelWorkspace}
	if filters != nil {
		if err := copier.CopyWithOption(param, filters, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.billRecord.AggregateList(ctx, param, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.BillRecords{List: []*pb.BillRecord{}}
	if err := copier.CopyWithOption(
		&result.List,
		list,
		timeToStrOption(),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) TotalCountNamespace(ctx context.Context, req *pb.BillRecordAggregateFilters) (*pb.Total, error) {
	params := &biz.AggregateBillRecordBaseParams{Level: biz.BillRecordLevelNamespace}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	total, err := s.billRecord.AggregateTotal(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *BillRecordService) ListNamespace(ctx context.Context, req *pb.BillRecordAggregateReq) (*pb.BillRecords, error) {
	filters := req.GetFilters()

	param := &biz.AggregateBillRecordBaseParams{Level: biz.BillRecordLevelNamespace}
	if filters != nil {
		if err := copier.CopyWithOption(param, filters, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.billRecord.AggregateList(ctx, param, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.BillRecords{List: []*pb.BillRecord{}}
	if err := copier.CopyWithOption(
		&result.List,
		list,
		timeToStrOption(),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) TopNSystem(ctx context.Context, req *pb.TopNSystemReq) (*pb.TopN, error) {
	params := &biz.AggregateBillRecordBaseParams{Level: biz.BillRecordLevelSystem}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.billRecord.TopN(ctx, params, req.GetTopN())
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) TopNWorkspace(ctx context.Context, req *pb.TopNWorkspaceReq) (*pb.TopN, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}

	params := &biz.AggregateBillRecordBaseParams{Level: biz.BillRecordLevelWorkspace}
	if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	list, err := s.billRecord.TopN(ctx, params, req.GetTopN())
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) TopNNamespace(ctx context.Context, req *pb.TopNNamespaceReq) (*pb.TopN, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}

	params := &biz.AggregateBillRecordBaseParams{Level: biz.BillRecordLevelNamespace}
	if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	list, err := s.billRecord.TopN(ctx, params, req.GetTopN())
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) ResourceAmountSystem(ctx context.Context, req *pb.ResourceAmountSystemReq) (*pb.TopN, error) {
	params := &biz.AggregateBillRecordBaseParams{Level: biz.BillRecordLevelSystem}
	if req != nil {
		if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.billRecord.ResourceAmounts(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) ResourceAmountWorkspace(ctx context.Context, req *pb.ResourceAmountWorkspaceReq) (*pb.TopN, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}

	params := &biz.AggregateBillRecordBaseParams{Level: biz.BillRecordLevelWorkspace}
	if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	list, err := s.billRecord.ResourceAmounts(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) ResourceAmountNamespace(ctx context.Context, req *pb.ResourceAmountNamespaceReq) (*pb.TopN, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}

	params := &biz.AggregateBillRecordBaseParams{Level: biz.BillRecordLevelNamespace}
	if err := copier.CopyWithOption(params, req, strTotimeOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	list, err := s.billRecord.ResourceAmounts(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TopN{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) TimelineAggregateBillRecordAmountWorkspace(
	ctx context.Context, req *pb.TimelineAggregateBillRecordWorkspaceReq,
) (*pb.TimelineAggregateBillRecordAmounts, error) {
	vo := &biz.TimelineAggregateVO{
		Level:  biz.BillRecordLevelSystem,
		Target: biz.BillRecordTimelineTargetAmount,
	}
	if req != nil {
		if err := copier.CopyWithOption(vo, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.billRecord.TimelineAggregate(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TimelineAggregateBillRecordAmounts{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) TimelineAggregateBillRecordAllocatedWorkspace(
	ctx context.Context, req *pb.TimelineAggregateBillRecordWorkspaceReq,
) (*pb.TimelineAggregateBillRecordAllocateds, error) {
	vo := &biz.TimelineAggregateVO{
		Level:  biz.BillRecordLevelSystem,
		Target: biz.BillRecordTimelineTargetAllocated,
	}
	if req != nil {
		if err := copier.CopyWithOption(vo, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.billRecord.TimelineAggregate(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TimelineAggregateBillRecordAllocateds{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) TimelineAggregateBillRecordAmountNamespace(
	ctx context.Context, req *pb.TimelineAggregateBillRecordNamespaceReq,
) (*pb.TimelineAggregateBillRecordAmounts, error) {
	vo := &biz.TimelineAggregateVO{
		Level:  biz.BillRecordLevelWorkspace,
		Target: biz.BillRecordTimelineTargetAmount,
	}
	if req != nil {
		if err := copier.CopyWithOption(vo, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.billRecord.TimelineAggregate(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TimelineAggregateBillRecordAmounts{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) TimelineAggregateBillRecordAllocatedNamespace(
	ctx context.Context, req *pb.TimelineAggregateBillRecordNamespaceReq,
) (*pb.TimelineAggregateBillRecordAllocateds, error) {
	vo := &biz.TimelineAggregateVO{
		Level:  biz.BillRecordLevelWorkspace,
		Target: biz.BillRecordTimelineTargetAllocated,
	}
	if req != nil {
		if err := copier.CopyWithOption(vo, req, strTotimeOption()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	list, err := s.billRecord.TimelineAggregate(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.TimelineAggregateBillRecordAllocateds{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillRecordService) RecordBilling(ctx context.Context, params biz.RecordBillingParams) error {
	if err := s.billRecord.RecordBilling(ctx, params); err != nil {
		return pb.ErrorDomainError(err.Error())
	}

	return nil
}
