package manager

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"nova/internal/constant"
	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/watch"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

type NovaInferenceManager struct {
	rpc       rpc.IRpcClient
	k8sClient rpc.IK8SClient

	log         *log.Helper
	handleError *cerrors.HandleError
}

func NewNovaInferenceManager(
	rpc rpc.IRpcClient,
	k8sClient rpc.IK8SClient,
	logger log.Logger,
) *NovaInferenceManager {
	logHelper := kit.LogHelper(logger)
	return &NovaInferenceManager{
		rpc:         rpc,
		k8sClient:   k8sClient,
		log:         logHelper,
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *NovaInferenceManager) Apply(ctx context.Context, values string) error {
	novainference := &taskv1.NovaInference{}
	err := json.Unmarshal([]byte(values), novainference)
	if err != nil {
		return err
	}

	client, err := r.rpc.NovaInferenceClient()
	if err != nil {
		return err
	}

	found, err := client.ApiV1alpha1().NovaInferences(novainference.Namespace).Get(ctx, novainference.Name, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	if apierrors.IsNotFound(err) {
		_, err = client.ApiV1alpha1().NovaInferences(novainference.Namespace).Create(ctx, novainference, metav1.CreateOptions{})
		return err
	}

	found.Spec = novainference.Spec
	_, err = client.ApiV1alpha1().NovaInferences(novainference.Namespace).Update(ctx, found, metav1.UpdateOptions{})
	return err
}

func (r *NovaInferenceManager) Delete(ctx context.Context, values string) error {
	novainference := &taskv1.NovaInference{}
	err := json.Unmarshal([]byte(values), novainference)
	if err != nil {
		return err
	}

	client, err := r.rpc.NovaInferenceClient()
	if err != nil {
		return err
	}

	err = client.
		ApiV1alpha1().
		NovaInferences(novainference.Namespace).
		Delete(ctx, novainference.Name, metav1.DeleteOptions{})

	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}
	return nil
}

func (r *NovaInferenceManager) WatchResourceStatus(
	ctx context.Context,
	namespace string,
	syncStatus func(ctx context.Context, uuid uuid.UUID, status constant.PodStatus) error,
) error {
	retryChannel := make(chan struct{}, 1)

	go func() {
		for {
			select {
			case <-retryChannel:
				if err := r.watch(ctx, namespace, syncStatus); err != nil {
					r.handleError.ErrInternal(ctx, fmt.Errorf("Watch failed, retrying...: %w", err))
					time.Sleep(time.Second * 30)
					retryChannel <- struct{}{}
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	retryChannel <- struct{}{}
	return nil
}

func (r *NovaInferenceManager) watch(
	ctx context.Context,
	namespace string,
	syncStatus func(ctx context.Context, uuid uuid.UUID, status constant.PodStatus) error,
) error {
	r.log.Info("Watch NovaInference")
	client, err := r.rpc.NovaInferenceClient()
	if err != nil {
		return err
	}

	list, err := client.ApiV1alpha1().NovaInferences(namespace).Watch(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}
	defer list.Stop()

	for {
		select {
		case event, ok := <-list.ResultChan():
			if !ok {
				return r.handleError.ErrInternal(ctx, errors.New("watch channel closed"))
			}

			// 处理事件
			switch event.Type {
			case watch.Added, watch.Modified:
				inference := event.Object.(*taskv1.NovaInference)
				uuid := uuid.MustParse(inference.Spec.InferenceUUID)
				if err := syncStatus(ctx, uuid, constant.PodStatus(inference.Status.Phase)); err != nil {
					r.log.Errorf("Callback failed(instance %s): %s", uuid, err)
				}
			case watch.Deleted:
				inference := event.Object.(*taskv1.NovaInference)
				uuid := uuid.MustParse(inference.Spec.InferenceUUID)
				if err := syncStatus(ctx, uuid, constant.PodStatusStopped); err != nil {
					r.log.Errorf("Callback failed(instance %s): %s", uuid, err)
				}
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (r *NovaInferenceManager) ExtraTCPSvcInfo(ctx context.Context, name string, namespace string) ([]*rpc.SvcInfo, error) {
	return r.k8sClient.SvcInfo(ctx, fmt.Sprintf("%s-node-port", name), namespace)
}

func (r *NovaInferenceManager) SvcInfo(ctx context.Context, name string, namespace string) ([]*rpc.SvcInfo, error) {
	return r.k8sClient.SvcInfo(ctx, name, namespace)
}
