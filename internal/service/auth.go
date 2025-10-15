package service

import (
	"context"
	"fmt"

	"nova/internal/biz"
	"nova/internal/constant"
	"nova/internal/kit/middleware/auth"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
)

type AuthService struct {
	instance    *biz.InstanceUsecase
	trainingJob *biz.TrainingJobUsecase
	inference   *biz.InferenceUsecase
	pb.UnimplementedAuthServiceServer
}

func NewAuthService(instance *biz.InstanceUsecase, trainingJob *biz.TrainingJobUsecase, inference *biz.InferenceUsecase) *AuthService {
	return &AuthService{
		instance:    instance,
		trainingJob: trainingJob,
		inference:   inference,
	}
}

// 根据名称校验访问权限
func (a *AuthService) ValidateByName(ctx context.Context, req *pb.AuthValidateByNameReq) (*pb.OK, error) {
	// 从header中获取projects
	userInfo, err := auth.GetUserInfo(ctx)
	if err != nil || len(userInfo.Projects) == 0 {
		return errorResponse("获取项目失败", err)
	}

	// 根据名称获取所属的项目名称
	projectName, err := a.getResourceNamespace(ctx, req.GetName())
	if err != nil {
		return errorResponse("资源查询失败", err)
	}

	// 判断是否有访问权限
	isOk := hasAccess(userInfo.Projects, projectName)
	if !isOk {
		return &pb.OK{
			Ok:    false,
			Error: "无项目访问权限",
		}, nil
	}

	return &pb.OK{Ok: true, Error: ""}, nil
}

func (a *AuthService) getResourceNamespace(ctx context.Context, name string) (string, error) {
	taskType, uuidn := constant.PodNameToTaskType(name)
	switch taskType {
	case constant.TaskTypeInstance:
		return a.getInstanceNamespace(ctx, uuidn)
	case constant.TaskTypeTrainingJob:
		return a.getTrainingJobNamespace(ctx, uuidn)
	case constant.TaskTypeInference:
		return a.getInferenceNamespace(ctx, uuidn)
	default:
		return "", fmt.Errorf("无效资源标识: %s", name)
	}
}

// 容器实例
func (a *AuthService) getInstanceNamespace(ctx context.Context, uuidn uuid.UUID) (string, error) {
	instance, err := a.instance.Detail(ctx, uuidn)
	if err != nil {
		return "", err
	}
	return instance.Namespace, nil
}

// 训练任务
func (a *AuthService) getTrainingJobNamespace(ctx context.Context, uuidn uuid.UUID) (string, error) {
	job, err := a.trainingJob.Detail(ctx, uuidn)
	if err != nil {
		return "", err
	}
	return job.Namespace, nil
}

// 推理服务
func (a *AuthService) getInferenceNamespace(ctx context.Context, uuidn uuid.UUID) (string, error) {
	inf, err := a.inference.Detail(ctx, uuidn)
	if err != nil {
		return "", err
	}
	return inf.Namespace, nil
}

// 判断是否有访问权限
func hasAccess(projects []string, target string) bool {
	for _, item := range projects {
		if item == target {
			return true
		}
	}
	return false
}

// 错误响应
func errorResponse(context string, err error) (*pb.OK, error) {
	msg := context
	if err != nil {
		msg += ": " + err.Error()
	}
	return &pb.OK{Ok: false, Error: msg}, nil
}
