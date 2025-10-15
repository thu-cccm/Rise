package biz

import (
	"context"
	"errors"
	"os"
	"strings"

	"nova/internal/kit/cerrors"
	"nova/internal/kit/resperms"
	"nova/internal/rpc"
	pb "nova/protos/nova/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"k8s.io/kubectl/pkg/describe"
)

var WorkloadMap = map[string]string{
	"pod":           "pods",
	"deployment":    "deployments.apps",
	"statefulset":   "statefulsets.apps",
	"vcjob":         "vcjob",
	"novanotebook":  "novanotebooks.task.rise.io",
	"novavcjob":     "novavcjobs.task.rise.io",
	"novainference": "novainferences.task.rise.io",
}

var PodGroupWorkloadMap = map[string]*pb.PodGroupWorkloadList{
	"instance": {
		WorkloadList: []string{"pod", "statefulset"},
	},
	"trainingjob": {
		WorkloadList: []string{"pod", "statefulset"},
	},
	"inference": {
		WorkloadList: []string{"pod", "statefulset"},
	},
}

type PodGroupUsecase struct {
	instance    *InstanceUsecase
	trainingJob *TrainingJobUsecase
	inference   *InferenceUsecase

	handleError *cerrors.HandleError
	k8sClient   rpc.IK8SClient
}

func NewPodGroupUsecase(
	logger log.Logger,
	k8sClient rpc.IK8SClient,
	instance *InstanceUsecase,
	trainingJob *TrainingJobUsecase,
	inference *InferenceUsecase,
) *PodGroupUsecase {
	return &PodGroupUsecase{
		handleError: cerrors.NewHandleError(logger),
		k8sClient:   k8sClient,
		instance:    instance,
		trainingJob: trainingJob,
		inference:   inference,
	}
}

type DescribeVO struct {
	ResourceType string
	UUID         uuid.UUID
	WorkloadType string
	WorkloadName string
}

func (u *PodGroupUsecase) Describe(ctx context.Context, vo *DescribeVO) (string, error) {
	var namespace string
	workloadList, ok := PodGroupWorkloadMap[vo.ResourceType]
	if !ok {
		return "", u.handleError.ErrInvalidInput(ctx, errors.New("resource type not found"))
	}
	valid := false
	for _, workloadType := range workloadList.WorkloadList {
		if workload, ok := WorkloadMap[workloadType]; ok && workload == vo.WorkloadType {
			valid = true
			break
		}
	}
	if !valid {
		return "", u.handleError.ErrInvalidInput(ctx, errors.New("workload type not found"))
	}
	switch vo.ResourceType {
	case "instance":
		ins, err := u.instance.Detail(ctx, vo.UUID)
		if err != nil {
			return "", u.handleError.ErrNotFound(ctx, err)
		}
		namespace = ins.Namespace
	case "trainingjob":
		tj, err := u.trainingJob.Detail(ctx, vo.UUID)
		if err != nil {
			return "", u.handleError.ErrNotFound(ctx, err)
		}
		namespace = tj.Namespace
	case "inference":
		inf, err := u.inference.Detail(ctx, vo.UUID)
		if err != nil {
			return "", u.handleError.ErrNotFound(ctx, err)
		}
		namespace = inf.Namespace
	}
	if err := resperms.CheckUserProject(ctx, namespace); err != nil {
		return "", u.handleError.ErrPermissionDenied(ctx, err)
	}
	if strings.HasPrefix(vo.WorkloadType, "nova") {
		namespace = os.Getenv("NAMESPACE")
	}
	describer, err := u.k8sClient.Describer(vo.WorkloadType)
	if err != nil {
		return "", u.handleError.ErrInvalidInput(ctx, err)
	}
	output, err := describer.Describe(namespace, vo.WorkloadName, describe.DescriberSettings{
		ShowEvents: false,
		ChunkSize:  500,
	})
	if err != nil {
		return "", u.handleError.ErrInternal(ctx, err)
	}
	return output, nil
}
