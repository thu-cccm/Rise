package service

import (
	"context"
	"math"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type TrainingJobService struct {
	pb.UnimplementedTrainingJobServiceServer
	trainingJob *biz.TrainingJobUsecase
	auth        *AuthService
}

func NewTrainingJobService(trainingJob *biz.TrainingJobUsecase, auth *AuthService) *TrainingJobService {
	return &TrainingJobService{trainingJob: trainingJob, auth: auth}
}

func (s *TrainingJobService) Create(ctx context.Context, req *pb.TrainingJobParams) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	job := &biz.TrainingJobParams{}
	err := copier.Copy(job, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	err = s.trainingJob.Create(ctx, job)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *TrainingJobService) Detail(ctx context.Context, req *pb.UUID) (*pb.TrainingJob, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, err
	}

	job, err := s.trainingJob.Detail(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, err
	}

	if job.Edges.Image != nil && job.Edges.Image.Size > 0 {
		job.Edges.Image.Size = int64(math.Max(1, float64(job.Edges.Image.Size/(1024*1024))))
	}

	trainingJob := &pb.TrainingJob{}
	if err := copier.CopyWithOption(&trainingJob, job, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return trainingJob, nil
}

func (s *TrainingJobService) TotalCount(ctx context.Context, req *pb.TrainingJobFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListTrainingJobParams{}
	if err := Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.trainingJob.Total(ctx, param)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *TrainingJobService) List(ctx context.Context, req *pb.TrainingJobReq) (*pb.TrainingJobs, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListTrainingJobParams{}
	if err := Copy(param, filters); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.trainingJob.List(ctx, param, page)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	// 将每个 TrainingJob 的 Edges.Image 的 Size 除以 1024*1024
	for _, trainingJob := range list {
		if trainingJob.Edges.Image != nil && trainingJob.Edges.Image.Size > 0 {
			trainingJob.Edges.Image.Size = int64(math.Max(1, float64(trainingJob.Edges.Image.Size/(1024*1024))))
		}
	}

	result := &pb.TrainingJobs{List: []*pb.TrainingJob{}}
	if err := copier.CopyWithOption(&result.List, list, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *TrainingJobService) Stop(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, err
	}

	if err := s.trainingJob.Stop(ctx, uuid); err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, err
	}

	return nil, nil
}

func (s *TrainingJobService) Delete(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, err
	}

	if err := s.trainingJob.Delete(ctx, uuid); err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, err
	}

	return nil, nil
}

func (s *TrainingJobService) Tensorboard(ctx context.Context, req *pb.TensorboardReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	vo := biz.TensorboardVO{}
	if err := copier.Copy(&vo, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	if err := s.trainingJob.Tensorboard(ctx, vo); err != nil {
		return nil, err
	}

	return nil, nil
}

func (s *TrainingJobService) ListPodsDetail(ctx context.Context, req *pb.UUID) (*pb.PodDetails, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	details, err := s.trainingJob.ListPodsDetail(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.PodDetails{}
	if err := copier.CopyWithOption(&result.List, details, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *TrainingJobService) Exist(ctx context.Context, req *pb.TrainingJobExistReq) (*pb.TrainingJobExistResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("request is empty")
	}

	params := &biz.ExistTrainingJobParams{}
	if err := copier.Copy(params, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	exist, err := s.trainingJob.Exist(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.TrainingJobExistResp{Exist: exist}, nil
}
