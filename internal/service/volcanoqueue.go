package service

import (
	"context"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type VolcanoQueueService struct {
	volcanoQueue *biz.VolcanoQueueUsecase
	pb.UnimplementedVolcanoQueueServiceServer
}

func NewVolcanoQueueService(volcanoQueue *biz.VolcanoQueueUsecase) *VolcanoQueueService {
	return &VolcanoQueueService{
		volcanoQueue: volcanoQueue,
	}
}

func (s *VolcanoQueueService) Create(ctx context.Context, req *pb.CreateVolcanoQueueReq) (*pb.VolcanoQueue, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	bizVolcanoQueue := biz.VolcanoQueue{}
	if err := copier.Copy(&bizVolcanoQueue, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	volcanoQueue, err := s.volcanoQueue.Create(ctx, &bizVolcanoQueue, req.GetWorkspaceNames())
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.VolcanoQueue{}
	if err := copier.CopyWithOption(
		result,
		volcanoQueue,
		multiConverterOption(timeToStrConverter(), structToMapValueConverter(biz.VolcanoQueueStatus{})),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *VolcanoQueueService) Change(ctx context.Context, req *pb.ChangeVolcanoQueueReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	changeVO := biz.VolcanoQueueChangeVO{}
	if err := copier.Copy(&changeVO, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	err := s.volcanoQueue.Change(ctx, changeVO)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *VolcanoQueueService) Detail(ctx context.Context, req *pb.UUID) (*pb.VolcanoQueue, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("Invalid UUID")
	}

	volcanoQueue, err := s.volcanoQueue.Detail(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.VolcanoQueue{}
	if err := copier.CopyWithOption(
		result,
		volcanoQueue,
		multiConverterOption(timeToStrConverter(), structToMapValueConverter(biz.VolcanoQueueStatus{})),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *VolcanoQueueService) Search(ctx context.Context, req *pb.SearchVolcanoQueueReq) (*pb.VolcanoQueues, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	if req.GetFilters() == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	params := &biz.ListVolcanoQueueParams{}
	if err := copier.Copy(params, req.GetFilters()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	volcanoQueues, err := s.volcanoQueue.List(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.VolcanoQueues{}
	if err := copier.CopyWithOption(
		&result.List,
		volcanoQueues,
		multiConverterOption(timeToStrConverter(), structToMapValueConverter(biz.VolcanoQueueStatus{})),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *VolcanoQueueService) TotalCount(ctx context.Context, req *pb.VolcanoQueueFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	params := &biz.ListVolcanoQueueParams{}
	if err := copier.Copy(params, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.volcanoQueue.Total(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *VolcanoQueueService) SyncStatus(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("Invalid UUID")
	}

	err = s.volcanoQueue.SyncStatus(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *VolcanoQueueService) SyncAllStatus(ctx context.Context, _ *pb.Empty) (*pb.Empty, error) {
	err := s.volcanoQueue.SyncAllStatus(ctx)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *VolcanoQueueService) Delete(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("Invalid UUID")
	}

	err = s.volcanoQueue.Delete(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *VolcanoQueueService) Exist(ctx context.Context, req *pb.ExistVolcanoQueueReq) (*pb.ExistVolcanoQueueResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("request is nil")
	}

	exist, err := s.volcanoQueue.Exist(ctx, &biz.ExistVolcanoQueueParams{Name: req.GetName()})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.ExistVolcanoQueueResp{Exist: exist}, nil
}
