package biz

import (
	"context"
	"errors"
	"os"

	"nova/internal/biz/manager"
	"nova/internal/constant"
	"nova/internal/kit"
	"nova/internal/kit/cerrors"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
)

type CloudShellUsecase struct {
	instance    InstanceRepo
	job         TrainingJobRepo
	cloudshell  manager.CloudShellManagerInterface
	handleError *cerrors.HandleError
}

func NewCloudShellUsecase(
	instance InstanceRepo,
	job TrainingJobRepo,
	cloudshell manager.CloudShellManagerInterface,
	logger log.Logger,
) *CloudShellUsecase {
	return &CloudShellUsecase{
		instance:    instance,
		job:         job,
		cloudshell:  cloudshell,
		handleError: cerrors.NewHandleError(logger),
	}
}

type ResetCloudshellParams struct {
	OwnerType *wrappers.StringValue `validate:"required"`
	OwnerUUID *wrappers.StringValue `validate:"required"`
}

func (r *CloudShellUsecase) Reset(ctx context.Context, params *ResetCloudshellParams) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	uuid, err := uuid.Parse(params.OwnerUUID.GetValue())
	if err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}
	appName := ""
	switch constant.TaskType(params.OwnerType.GetValue()) {
	case constant.TaskTypeInstance:
		instance, err := r.instance.Detail(ctx, uuid)
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
		if instance == nil {
			return r.handleError.ErrInvalidInput(ctx, errors.New("instance not found"))
		}
		appName = instance.Name
	case constant.TaskTypeTrainingJob:
		job, err := r.job.Detail(ctx, uuid)
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
		if job == nil {
			return r.handleError.ErrInvalidInput(ctx, errors.New("training job not found"))
		}
		appName = job.Name
	}
	return r.cloudshell.Reset(ctx, namespace, appName)
}
