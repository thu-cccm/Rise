package manager

import (
	"context"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	"github.com/go-kratos/kratos/v2/log"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"volcano.sh/apis/pkg/apis/scheduling/v1beta1"
)

type VolcanoManagerInterface interface {
	ApplyQueue(ctx context.Context, queue *v1beta1.Queue) error
	GetQueue(ctx context.Context, name string) (*v1beta1.Queue, error)
	ListQueues(ctx context.Context) (*v1beta1.QueueList, error)
	DeleteQueue(ctx context.Context, name string) error
	ApplyConfigMap(ctx context.Context, cm *corev1.ConfigMap) error
	GetConfigMap(ctx context.Context, name, namespace string) (*corev1.ConfigMap, error)
}

type VolcanoManager struct {
	rpc         rpc.IRpcClient
	k8sClient   rpc.IK8SClient
	log         *log.Helper
	handleError *cerrors.HandleError
}

func NewVolcanoManager(logger log.Logger, rpc rpc.IRpcClient, k8sClient rpc.IK8SClient) VolcanoManagerInterface {
	log := kit.LogHelper(logger)
	return &VolcanoManager{
		rpc:         rpc,
		k8sClient:   k8sClient,
		log:         log,
		handleError: cerrors.NewHandleError(logger),
	}
}

func (m *VolcanoManager) ApplyQueue(ctx context.Context, queue *v1beta1.Queue) error {
	client, err := m.rpc.VolcanoClient()
	if err != nil {
		return err
	}

	foundQueue, err := client.SchedulingV1beta1().Queues().Get(ctx, queue.Name, v1.GetOptions{})
	notFound := apierrors.IsNotFound(err)
	if err != nil && !notFound {
		return err
	}

	if notFound {
		_, err = client.SchedulingV1beta1().Queues().Create(ctx, queue, v1.CreateOptions{})
	} else {
		foundQueue.Spec = queue.Spec
		_, err = client.SchedulingV1beta1().Queues().Update(ctx, foundQueue, v1.UpdateOptions{})
	}
	if err != nil {
		return err
	}

	return nil
}

func (m *VolcanoManager) GetQueue(ctx context.Context, name string) (*v1beta1.Queue, error) {
	client, err := m.rpc.VolcanoClient()
	if err != nil {
		return nil, err
	}

	return client.SchedulingV1beta1().Queues().Get(ctx, name, v1.GetOptions{})
}

func (m *VolcanoManager) ListQueues(ctx context.Context) (*v1beta1.QueueList, error) {
	client, err := m.rpc.VolcanoClient()
	if err != nil {
		return nil, err
	}

	return client.SchedulingV1beta1().Queues().List(ctx, v1.ListOptions{})
}

func (m *VolcanoManager) DeleteQueue(ctx context.Context, name string) error {
	client, err := m.rpc.VolcanoClient()
	if err != nil {
		return err
	}

	return client.SchedulingV1beta1().Queues().Delete(ctx, name, v1.DeleteOptions{})
}

func (m *VolcanoManager) ApplyConfigMap(ctx context.Context, cm *corev1.ConfigMap) error {
	client, err := m.k8sClient.Client()
	if err != nil {
		return err
	}

	_, err = client.CoreV1().ConfigMaps(cm.Namespace).Get(ctx, cm.Name, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	if apierrors.IsNotFound(err) {
		_, err = client.CoreV1().ConfigMaps(cm.Namespace).Create(ctx, cm, metav1.CreateOptions{})
	} else {
		_, err = client.CoreV1().ConfigMaps(cm.Namespace).Update(ctx, cm, metav1.UpdateOptions{})
	}
	return err
}

func (m *VolcanoManager) GetConfigMap(ctx context.Context, name, namespace string) (*corev1.ConfigMap, error) {
	client, err := m.k8sClient.Client()
	if err != nil {
		return nil, err
	}
	return client.CoreV1().ConfigMaps(namespace).Get(ctx, name, metav1.GetOptions{})
}
