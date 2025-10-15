package service

import (
	"context"
	"math"
	"strings"
	"time"

	"nova/internal/biz"
	"nova/internal/kit"
	"nova/internal/rpc"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type InstanceService struct {
	instance *biz.InstanceUsecase
	auth     *AuthService
	rpc      rpc.IRpcClient
	pb.UnimplementedInstanceServiceServer
}

func NewInstanceService(instance *biz.InstanceUsecase, auth *AuthService, rpc rpc.IRpcClient) *InstanceService {
	return &InstanceService{
		instance: instance,
		auth:     auth,
		rpc:      rpc,
	}
}

func (s *InstanceService) Create(ctx context.Context, req *pb.CreateAiDeployerTaskReq) (*pb.Instances, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	task := &biz.AiDeployerTask{}
	err := copier.Copy(task, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	schedule := req.GetSchedule()
	if schedule != nil {
		if err := copier.CopyWithOption(&task.Schedule, schedule, scheduleOption(time.Minute)); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	instances, err := s.instance.CreateTask(ctx, task)

	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		if len(instances) == 0 {
			return nil, pb.ErrorDomainError(err.Error())
		}
		return nil, pb.ErrorDomainError("成功创建实例%d个，但部分实例创建失败，失败原因：%s", len(instances), err.Error())
	}

	result := &pb.Instances{}
	if err := copier.CopyWithOption(&result.List, instances, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *InstanceService) TotalCount(ctx context.Context, req *pb.InstanceFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListInstanceParams{}
	if err := Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.instance.Total(ctx, param)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *InstanceService) List(ctx context.Context, req *pb.InstanceReq) (*pb.Instances, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListInstanceParams{}
	if err := Copy(param, filters); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.instance.List(ctx, param, page)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	// 将每个 Inference 的 Edges.Image 的 Size 除以 1024*1024
	for _, instance := range list {
		if instance.Edges.Image != nil && instance.Edges.Image.Size > 0 {
			instance.Edges.Image.Size = int64(math.Max(1, float64(instance.Edges.Image.Size/(1024*1024))))
		}
	}

	result := &pb.Instances{List: []*pb.Instance{}}
	if err := copier.CopyWithOption(&result.List, list, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *InstanceService) Delete(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.instance.Delete(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *InstanceService) Detail(ctx context.Context, req *pb.UUID) (*pb.Instance, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	instance, err := s.instance.Detail(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	if instance.Edges.Image != nil && instance.Edges.Image.Size > 0 {
		instance.Edges.Image.Size = int64(math.Max(1, float64(instance.Edges.Image.Size/(1024*1024))))
	}

	ins := &pb.Instance{}
	if err := copier.CopyWithOption(&ins, instance, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return ins, nil
}

func (s *InstanceService) Start(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	// 获取实例详情
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.instance.Start(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *InstanceService) Stop(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid := uuid.MustParse(req.GetUuid())

	err := s.instance.Stop(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *InstanceService) Reload(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid := uuid.MustParse(req.GetUuid())

	err := s.instance.Reload(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *InstanceService) StopByName(ctx context.Context, req *pb.StopByNameRequest) (*pb.Empty, error) {
	if req.PodName != "" {
		req.Name = strings.TrimSuffix(req.PodName, "-0")
	}

	vo := biz.InstanceStopByNameVO{
		Name:      req.GetName(),
		Namespace: req.GetNamespace(),
	}
	err := s.instance.StopByName(ctx, vo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *InstanceService) StopWithSnapshot(ctx context.Context, req *pb.SnapshotRequest) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	snapshot := &biz.InstanceSnapshot{}
	if err := copier.Copy(snapshot, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	err := s.instance.StopWithSnapshot(ctx, snapshot)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *InstanceService) SSHInfo(ctx context.Context, req *pb.UUID) (*pb.SSHInfoRequest, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	info, err := s.instance.SSHInfo(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.SSHInfoRequest{
		Host:     info.Host,
		Port:     int32(info.Port),
		UserName: info.UserName,
		Password: info.Password,
	}, nil
}

func (s *InstanceService) ExtraTCPSvcInfo(ctx context.Context, req *pb.UUID) (*pb.ExtraTCPSvcInfoRequest, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	info, err := s.instance.ExtraTCPSvcInfo(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.ExtraTCPSvcInfoRequest{}
	if err := copier.Copy(&result.Info, info); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *InstanceService) Snapshot(ctx context.Context, req *pb.SnapshotRequest) (*pb.Empty, error) {
	snapshot := &biz.InstanceSnapshot{}
	if err := copier.Copy(snapshot, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	err := s.instance.Snapshot(ctx, snapshot, false)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *InstanceService) ChangeGpuLimit(ctx context.Context, req *pb.ChangeGpuLimitRequest) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	vo := biz.ChangeInstanceGpuLimitVO{
		UUID:      uuid,
		GpuCores:  req.GpuCores,
		GpuMemory: req.GpuMemory,
	}
	err = s.instance.ChangeGpuLimit(ctx, vo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	return nil, nil
}

func (s *InstanceService) Suspend(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	// 获取实例详情
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.instance.Suspend(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *InstanceService) Recover(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid := uuid.MustParse(req.GetUuid())

	err := s.instance.Recover(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *InstanceService) Tensorboard(ctx context.Context, req *pb.TensorboardReq) (*pb.Empty, error) {
	vo := biz.TensorboardVO{}
	if err := copier.Copy(&vo, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	if err := s.instance.Tensorboard(ctx, vo); err != nil {
		return nil, err
	}

	return nil, nil
}

func (s *InstanceService) ListPodsDetail(ctx context.Context, req *pb.UUID) (*pb.PodDetails, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	details, err := s.instance.ListPodsDetail(ctx, uuid)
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

func (s *InstanceService) CheckFlavorsAvailable(ctx context.Context, req *pb.CheckFlavorsAvailableRequest) (*pb.CheckFlavorsAvailableResponse, error) {
	results, err := s.instance.CheckFlavorsAvailable(ctx, biz.CheckFlavorsAvailableParams{
		FlavorUUIDs: req.FlavorUUIDs,
		ProjectName: req.ProjectName,
	})
	if err != nil {
		return nil, err
	}
	return &pb.CheckFlavorsAvailableResponse{Results: results}, nil
}

func (s *InstanceService) DeleteBatch(ctx context.Context, req *pb.UUIDs) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	for _, r := range req.Uuids {
		uuid, err := uuid.Parse(r.GetUuid())
		if err != nil {
			return nil, pb.ErrorInvalidArgument("uuid is empty")
		}
		err = s.instance.Delete(ctx, uuid)
		if err != nil {
			if pb.IsPermissionDenied(err) {
				return nil, pb.ErrorPermissionDenied("%s", err.Error())
			}
			return nil, pb.ErrorDomainError(err.Error())
		}
	}
	return nil, nil
}

func (s *InstanceService) StopBatch(ctx context.Context, req *pb.UUIDs) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	for _, r := range req.Uuids {
		uuid := uuid.MustParse(r.GetUuid())
		err := s.instance.Stop(ctx, uuid)
		if err != nil {
			if pb.IsPermissionDenied(err) {
				return nil, pb.ErrorPermissionDenied("%s", err.Error())
			}
			return nil, pb.ErrorDomainError(err.Error())
		}
	}
	return nil, nil
}
