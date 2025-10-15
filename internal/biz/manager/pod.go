package manager

import (
	"context"
	"fmt"
	"time"

	"nova/internal/constant"
	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	"github.com/go-kratos/kratos/v2/log"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
	"sigs.k8s.io/yaml"
)

type PodDetail struct {
	Name      string
	IP        string
	Status    v1.PodPhase
	NodeName  string
	NodeIP    string
	Detail    string // 对应原始的yaml
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (p PodDetail) StatusText() string {
	return constant.PodStatus(p.Status).Text()
}

type PodManager struct {
	k8sClient   rpc.IK8SClient
	log         *log.Helper
	handleError *cerrors.HandleError
}

func NewPodManager(logger log.Logger, k8sClient rpc.IK8SClient) *PodManager {
	return &PodManager{
		k8sClient:   k8sClient,
		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *PodManager) ListPods(ctx context.Context, name, namespace string) ([]PodDetail, error) {
	client, err := r.k8sClient.Client()
	if err != nil {
		return nil, err
	}

	pods, err := client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("%s=%s", taskv1.ManagedBy, name),
	})
	if err != nil {
		return nil, err
	}

	details := make([]PodDetail, len(pods.Items))
	for i, pod := range pods.Items {
		details[i] = PodDetail{
			Name:      pod.Name,
			IP:        pod.Status.PodIP,
			Status:    pod.Status.Phase,
			NodeName:  pod.Spec.NodeName,
			NodeIP:    pod.Status.HostIP,
			CreatedAt: pod.CreationTimestamp.Time,
			UpdatedAt: pod.CreationTimestamp.Time,
		}
		for _, cond := range pod.Status.Conditions {
			if details[i].UpdatedAt.Before(cond.LastTransitionTime.Time) {
				details[i].UpdatedAt = cond.LastTransitionTime.Time
			}
		}
		podYaml, err := yaml.Marshal(&pod)
		if err != nil {
			return nil, r.handleError.ErrInternal(ctx, err)
		}
		details[i].Detail = string(podYaml)
	}

	return details, nil
}

func derivePodStatus(podPhase v1.PodPhase, containerStatuses []v1.ContainerStatus) constant.PodStatus {
	isStarting := false
	isRunningError := false
	for _, cs := range containerStatuses {
		if cs.State.Waiting != nil && isWaitingErrorStatus(cs) {
			fmt.Println("container waiting", cs.Name, cs.State.Waiting.Reason)
			isRunningError = true
			break
		}
		if cs.State.Terminated != nil && cs.State.Terminated.ExitCode != 0 {
			fmt.Println("container terminated", cs.Name, cs.State.Terminated.ExitCode)
			isRunningError = true
			break
		}

		if cs.Started != nil && !*cs.Started {
			isStarting = true
			continue
		}

		// if cs.Started != nil && *cs.Started && !cs.Ready {
		// 	isRunningError = true
		// 	break
		// }
	}

	if isRunningError && podPhase == v1.PodRunning {
		return constant.PodStatusRunningError
	}

	if isStarting && podPhase == v1.PodRunning {
		return constant.PodStatusStarting
	}

	return constant.PodStatus(podPhase)
}

func isWaitingErrorStatus(containerStatus v1.ContainerStatus) bool {
	if containerStatus.State.Waiting != nil &&
		(containerStatus.State.Waiting.Reason == "CrashLoopBackOff" ||
			containerStatus.State.Waiting.Reason == "ImagePullBackOff" ||
			containerStatus.State.Waiting.Reason == "ErrImagePull" ||
			containerStatus.State.Waiting.Reason == "CreateContainerConfigError" ||
			containerStatus.State.Waiting.Reason == "CreateContainerError") {
		return true
	}
	return false
}
