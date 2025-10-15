package service

import (
	"context"
	"math"

	"nova/internal/biz"
	"nova/internal/kit"
	"nova/internal/rpc"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

type InferenceService struct {
	inference *biz.InferenceUsecase
	auth      *AuthService
	rpc       rpc.IRpcClient
	pb.UnimplementedInferenceServiceServer
}

func NewInferenceService(inference *biz.InferenceUsecase, auth *AuthService, rpc rpc.IRpcClient) *InferenceService {
	return &InferenceService{
		inference: inference,
		auth:      auth,
		rpc:       rpc,
	}
}

func (s *InferenceService) Create(ctx context.Context, req *pb.CreateInferenceReq) (*pb.Inference, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	vo := &biz.CreateInferenceTaskVO{}
	err := copier.Copy(vo, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	inference, err := s.inference.Create(ctx, vo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.Inference{}
	if err := copier.CopyWithOption(&result, inference, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *InferenceService) TotalCount(ctx context.Context, req *pb.InferenceFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}

	param := &biz.ListInferenceParams{}
	if err := Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.inference.Total(ctx, param)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *InferenceService) List(ctx context.Context, req *pb.InferenceReq) (*pb.Inferences, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListInferenceParams{}
	if err := Copy(param, filters); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.inference.List(ctx, param, page)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	// 将每个 Inference 的 Edges.Image 的 Size 除以 1024*1024
	for _, inference := range list {
		if inference.Edges.Image != nil && inference.Edges.Image.Size > 0 {
			inference.Edges.Image.Size = int64(math.Max(1, float64(inference.Edges.Image.Size/(1024*1024))))
		}
	}

	result := &pb.Inferences{List: []*pb.Inference{}}
	if err := copier.CopyWithOption(&result.List, list, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *InferenceService) Delete(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.inference.Delete(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *InferenceService) DeleteVersion(ctx context.Context, req *pb.DeleteVersionReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}

	vo := biz.DeleteInferenceVersionVO{}
	if err := copier.Copy(&vo, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	err := s.inference.DeleteVersion(ctx, vo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	return nil, nil
}

func (s *InferenceService) Start(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}

	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.inference.Start(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *InferenceService) Stop(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.inference.Stop(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *InferenceService) Detail(ctx context.Context, req *pb.UUID) (*pb.Inference, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	inference, err := s.inference.Detail(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	if inference.Edges.Image != nil && inference.Edges.Image.Size > 0 {
		inference.Edges.Image.Size = int64(math.Max(1, float64(inference.Edges.Image.Size/(1024*1024))))
	}

	inf := &pb.Inference{}
	if err := copier.CopyWithOption(&inf, inference, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return inf, nil
}

func (s *InferenceService) ListPodsDetail(ctx context.Context, req *pb.UUID) (*pb.PodDetails, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	pods, err := s.inference.ListPodsDetail(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.PodDetails{}
	if err := copier.CopyWithOption(&result.List, pods, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *InferenceService) GetExtraTCPSvcInfo(ctx context.Context, req *pb.UUID) (*pb.ExtraTCPSvcInfo, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	info, err := s.inference.ExtraTCPSvcInfo(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.ExtraTCPSvcInfo{}
	if err := copier.Copy(&result.Info, info); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *InferenceService) Scale(ctx context.Context, req *pb.ScaleReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.inference.Scale(ctx, uuid, req.GetReplicas())
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Empty{}, nil
}

func (s *InferenceService) Upgrade(ctx context.Context, req *pb.InferenceUpgradeReq) (*pb.Inference, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	vo := &biz.InferenceUpgradeVO{}
	if err := copier.Copy(vo, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	inference, err := s.inference.Upgrade(ctx, vo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.Inference{}
	if err := copier.CopyWithOption(result, inference, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *InferenceService) Rollback(ctx context.Context, req *pb.RollbackReq) (*pb.Inference, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	inference, err := s.inference.Rollback(ctx, uuid, req.GetVersion())
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.Inference{}
	if err := copier.CopyWithOption(result, inference, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *InferenceService) OpenWebUI(ctx context.Context, req *pb.UUID) (*pb.ExtraTCPSvcInfo, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	info, err := s.inference.OpenWebUI(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.ExtraTCPSvcInfo{}
	if err := copier.Copy(&result.Info, info); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}

func (s *InferenceService) ExistByNamespaceAndModel(ctx context.Context, req *pb.ExistByNamespaceAndModelReq) (*wrapperspb.BoolValue, error) {
	modelUUID, err := uuid.Parse(req.GetModelUUID())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("model uuid is empty")
	}
	exist, err := s.inference.ExistByNamespaceAndModel(ctx, req.GetNamespace(), modelUUID)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return wrapperspb.Bool(exist), nil
}

func (s *InferenceService) ExistByNamespaceAndTaskName(ctx context.Context, req *pb.ExistByNamespaceAndTaskNameReq) (*wrapperspb.BoolValue, error) {
	exist, err := s.inference.ExistByNamespaceAndTaskName(ctx, req.GetNamespace(), req.GetTaskName())
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return wrapperspb.Bool(exist), nil
}

func (s *InferenceService) ModifyModelAuthorization(ctx context.Context, req *pb.ModifyModelAuthorizationReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	vo := &biz.ModifyModelAuthorizationVO{}
	if err := copier.Copy(vo, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	err := s.inference.ModifyModelAuthorization(ctx, vo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *InferenceService) GetStartParams(ctx context.Context, req *pb.GetStartParamsReq) (*pb.GetStartParamsResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	bizReq := &biz.GetStartParamsReq{}
	if err := copier.Copy(bizReq, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	resp, err := s.inference.GetStartParams(ctx, bizReq)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.GetStartParamsResp{}
	if err := copier.Copy(result, resp); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}

func (s *InferenceService) CheckFlavorsAvailable(ctx context.Context, req *pb.CheckFlavorsAvailableForModelRequest) (*pb.CheckFlavorsAvailableResponse, error) {
	results, err := s.inference.CheckFlavorsAvailable(ctx, biz.CheckFlavorsAvailableParamsForModel{
		FlavorUUIDs: req.FlavorUUIDs,
		ProjectName: req.ProjectName,
		ModelUUID:   req.ModelUUID,
	})
	if err != nil {
		return nil, err
	}
	return &pb.CheckFlavorsAvailableResponse{Results: results}, nil
}

func (s *InferenceService) CheckCronConflicts(ctx context.Context, req *pb.CheckCronConflictsReq) (*pb.CheckCronConflictsResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	items := make([]kit.CronItem, len(req.CronScale.Items))
	for i, item := range req.CronScale.Items {
		items[i] = kit.CronItem{
			StartCron: item.ScaleOnCron,
			EndCron:   item.ScaleOffCron,
		}
	}

	conflicts, err := kit.DetectCronConflicts(items)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	conflictIDs := make([]int64, len(conflicts))
	for i, conflict := range conflicts {
		conflictIDs[i] = int64(conflict)
	}

	return &pb.CheckCronConflictsResp{ConflictIDs: conflictIDs}, nil
}

func (s *InferenceService) ListSupportedEnvs(ctx context.Context, req *pb.ListSupportedEnvsReq) (*pb.ListSupportedEnvsResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	supportedEnvs, err := s.inference.ListSupportedEnvs(ctx, biz.ListSupportedEnvsReq{InferenceEngine: req.InferenceEngine})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.ListSupportedEnvsResp{SupportedEnvs: supportedEnvs}, nil
}
