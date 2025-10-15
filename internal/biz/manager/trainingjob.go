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

type TrainingJobManager struct {
	rpc         rpc.IRpcClient
	log         *log.Helper
	handleError *cerrors.HandleError
}

func NewTrainingJobManager(logger log.Logger, rpc rpc.IRpcClient) *TrainingJobManager {
	return &TrainingJobManager{
		rpc:         rpc,
		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *TrainingJobManager) Get(ctx context.Context, namespace, name string) (*taskv1.NovaVcJob, error) {
	client, err := r.rpc.TrainingJobClient()
	if err != nil {
		return nil, err
	}

	return client.ApiV1alpha1().NovaVcJobs(namespace).Get(ctx, name, metav1.GetOptions{})
}

func (r *TrainingJobManager) Apply(ctx context.Context, values string) error {
	job := &taskv1.NovaVcJob{}
	err := json.Unmarshal([]byte(values), job)
	if err != nil {
		return err
	}

	client, err := r.rpc.TrainingJobClient()
	if err != nil {
		return err
	}

	_, err = client.ApiV1alpha1().NovaVcJobs(job.Namespace).Get(ctx, job.Name, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	if !apierrors.IsNotFound(err) {
		return errors.New("TrainingJob already exists")
	}

	_, err = client.ApiV1alpha1().NovaVcJobs(job.Namespace).Create(ctx, job, metav1.CreateOptions{})
	return err
}

func (r *TrainingJobManager) Delete(ctx context.Context, values string) error {
	job := &taskv1.NovaVcJob{}
	err := json.Unmarshal([]byte(values), job)
	if err != nil {
		return err
	}

	client, err := r.rpc.TrainingJobClient()
	if err != nil {
		return err
	}
	err = client.
		ApiV1alpha1().
		NovaVcJobs(job.Namespace).
		Delete(ctx, job.Name, metav1.DeleteOptions{})

	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}
	return nil
}

func (r *TrainingJobManager) WatchResourceStatus(
	ctx context.Context,
	namespace string,
	callback func(ctx context.Context, uuid uuid.UUID, status constant.TrainingJobStatus) error,
) error {
	retryChannel := make(chan struct{}, 1)

	go func() {
		for {
			select {
			case <-retryChannel:
				if err := r.watch(ctx, namespace, callback); err != nil {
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

func (r *TrainingJobManager) watch(
	ctx context.Context,
	namespace string,
	callback func(ctx context.Context, uuid uuid.UUID, status constant.TrainingJobStatus) error,
) error {
	client, err := r.rpc.TrainingJobClient()
	if err != nil {
		return err
	}

	list, err := client.ApiV1alpha1().NovaVcJobs(namespace).Watch(ctx, metav1.ListOptions{})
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
				novaVcJob := event.Object.(*taskv1.NovaVcJob)
				uuid := uuid.MustParse(novaVcJob.Spec.TrainingJobUUID)
				phase := novaVcJob.Status.Status.State.Phase
				if len(phase) > 0 {
					err = callback(ctx, uuid, constant.TrainingJobStatus(phase))
					if err != nil {
						r.log.Error("Callback failed(instance %s): ", uuid, err)
					}
				}
			case watch.Deleted:
				uuid := uuid.MustParse(event.Object.(*taskv1.NovaVcJob).Spec.TrainingJobUUID)
				err = callback(ctx, uuid, constant.TrainingJobStatusStopped)
				if err != nil {
					r.log.Error("Callback failed(instance %s): ", uuid, err)
				}
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
