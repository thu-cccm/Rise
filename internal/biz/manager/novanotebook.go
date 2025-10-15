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
	"golang.org/x/exp/rand"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/watch"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

type SnapshotVO struct {
	Name               string
	Namespace          string
	Artifact           string
	OCIUsername        string
	OCIPassword        string
	InstanceUUID       uuid.UUID
	RepositoryUUID     uuid.UUID
	ProjectName        string
	InsecureSkipVerify bool

	DeleteNovaNotebook bool
}
type NovaNotebookManager struct {
	rpc         rpc.IRpcClient
	k8sClient   rpc.IK8SClient
	log         *log.Helper
	handleError *cerrors.HandleError
}

func NewNovaNotebookManager(logger log.Logger, rpc rpc.IRpcClient, k8sClient rpc.IK8SClient) *NovaNotebookManager {
	log := kit.LogHelper(logger)
	return &NovaNotebookManager{
		log:         log,
		rpc:         rpc,
		k8sClient:   k8sClient,
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *NovaNotebookManager) Get(ctx context.Context, namespace, name string) (*taskv1.NovaNotebook, error) {
	client, err := r.rpc.NovaNotebookClient()
	if err != nil {
		return nil, err
	}

	return client.ApiV1alpha1().NovaNotebooks(namespace).Get(ctx, name, metav1.GetOptions{})
}

func (r *NovaNotebookManager) Apply(ctx context.Context, values string) error {
	novanotebook := &taskv1.NovaNotebook{}
	err := json.Unmarshal([]byte(values), novanotebook)
	if err != nil {
		return err
	}

	client, err := r.rpc.NovaNotebookClient()
	if err != nil {
		return err
	}

	found, err := client.ApiV1alpha1().NovaNotebooks(novanotebook.Namespace).Get(ctx, novanotebook.Name, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	if apierrors.IsNotFound(err) {
		_, err = client.ApiV1alpha1().NovaNotebooks(novanotebook.Namespace).Create(ctx, novanotebook, metav1.CreateOptions{})
		return err
	}

	found.Spec = novanotebook.Spec
	_, err = client.ApiV1alpha1().NovaNotebooks(novanotebook.Namespace).Update(ctx, found, metav1.UpdateOptions{})
	return err
}

func (r *NovaNotebookManager) Reload(ctx context.Context, name string, namespace string) error {
	client, err := r.rpc.NovaNotebookClient()
	if err != nil {
		return err
	}

	found, err := client.ApiV1alpha1().NovaNotebooks(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return err
	}

	found.Spec.ReloadVersion = time.Now().Format(time.RFC3339)
	_, err = client.ApiV1alpha1().NovaNotebooks(namespace).Update(ctx, found, metav1.UpdateOptions{})
	return err
}

func (r *NovaNotebookManager) Delete(ctx context.Context, values string) error {
	novanotebook := &taskv1.NovaNotebook{}
	err := json.Unmarshal([]byte(values), novanotebook)
	if err != nil {
		return err
	}

	client, err := r.rpc.NovaNotebookClient()
	if err != nil {
		return err
	}

	err = client.
		ApiV1alpha1().
		NovaNotebooks(novanotebook.Namespace).
		Delete(ctx, novanotebook.Name, metav1.DeleteOptions{})

	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}
	return nil
}

func (r *NovaNotebookManager) WatchResourceStatus(
	ctx context.Context,
	namespace string,
	syncInsStatus func(ctx context.Context, uuid uuid.UUID, status constant.PodStatus) error,
	syncInsEventStatus func(ctx context.Context, uuid uuid.UUID, eventStatus constant.CustomPodEventStatus) error,
	deleteIns func(ctx context.Context, uuid uuid.UUID) error,
) error {
	retryChannel := make(chan struct{}, 1)

	go func() {
		for {
			select {
			case <-retryChannel:
				if err := r.watch(ctx, namespace, syncInsStatus, syncInsEventStatus, deleteIns); err != nil {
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

func (r *NovaNotebookManager) watch(
	ctx context.Context,
	namespace string,
	syncInsStatus func(ctx context.Context, uuid uuid.UUID, status constant.PodStatus) error,
	syncInsEventStatus func(ctx context.Context, uuid uuid.UUID, eventStatus constant.CustomPodEventStatus) error,
	deleteIns func(ctx context.Context, uuid uuid.UUID) error,
) error {
	r.log.Info("Watch NovaNotebook")
	client, err := r.rpc.NovaNotebookClient()
	if err != nil {
		return err
	}

	list, err := client.ApiV1alpha1().NovaNotebooks(namespace).Watch(ctx, metav1.ListOptions{})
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
				notebook := event.Object.(*taskv1.NovaNotebook)
				uuid := uuid.MustParse(notebook.Spec.InstanceUUID)
				podPhase := derivePodStatus(notebook.Status.PodStatus.Phase, notebook.Status.PodStatus.ContainerStatuses)
				if podPhase != "" {
					if err := syncInsStatus(ctx, uuid, podPhase); err != nil {
						r.log.Errorf("Callback failed(instance %s): %s", uuid, err)
					}
				}
			case watch.Deleted:
				notebook := event.Object.(*taskv1.NovaNotebook)
				uuid := uuid.MustParse(notebook.Spec.InstanceUUID)
				if err := syncInsStatus(ctx, uuid, constant.PodStatusStopped); err != nil {
					r.log.Errorf("Callback failed(instance %s): %s", uuid, err)
				}
				if err := syncInsEventStatus(ctx, uuid, ""); err != nil {
					r.log.Errorf("Callback failed(instance %s): %s", uuid, err)
				}
				if !notebook.Spec.Schedule.Delete.IsZero() {
					if err := deleteIns(ctx, uuid); err != nil {
						r.log.Errorf("Delete instance failed(instance %s): %s", uuid, err)
					}
				}
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (r *NovaNotebookManager) WatchSnapshotJobStatus(
	ctx context.Context,
	namespace string,
	snapshotJobCallback func(ctx context.Context, snapshot SnapshotVO) error,
	syncInsStatus func(ctx context.Context, uuid uuid.UUID, status constant.PodStatus) error,
	syncInsEventStatus func(ctx context.Context, uuid uuid.UUID, eventStatus constant.CustomPodEventStatus) error,
) error {
	snapshotRetryChannel := make(chan struct{}, 1)

	go func() {
		for {
			select {
			case <-snapshotRetryChannel:
				if err := r.watchSnapshotJob(
					ctx,
					namespace,
					snapshotJobCallback,
					syncInsStatus, syncInsEventStatus,
				); err != nil {
					r.handleError.ErrInternal(ctx, fmt.Errorf("Watch snapshotjob failed, retrying...: %w", err))
					time.Sleep(time.Second * 30)
					snapshotRetryChannel <- struct{}{}
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	snapshotRetryChannel <- struct{}{}
	return nil
}

func (r *NovaNotebookManager) watchSnapshotJob(
	ctx context.Context,
	namespace string,
	snapshotJobCallback func(ctx context.Context, snapshot SnapshotVO) error,
	syncInsStatus func(ctx context.Context, uuid uuid.UUID, status constant.PodStatus) error,
	syncInsEventStatus func(ctx context.Context, uuid uuid.UUID, eventStatus constant.CustomPodEventStatus) error,
) error {
	r.log.Info("Watch SnapshotJob")
	client, err := r.rpc.NovaNotebookClient()
	if err != nil {
		return err
	}

	list, err := client.ApiV1alpha1().SnapshotJobs(namespace).Watch(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}
	defer list.Stop()

	for {
		select {
		case event, ok := <-list.ResultChan():
			if !ok {
				return r.handleError.ErrInternal(ctx, errors.New("watch snapshotjob channel closed"))
			}

			// 处理事件
			switch event.Type {
			case watch.Added, watch.Modified:
				snapshotjob := event.Object.(*taskv1.SnapshotJob)
				if snapshotjob.Status.JobStatus.Succeeded+snapshotjob.Status.JobStatus.Failed > 0 {
					if snapshotjob.Status.JobStatus.Failed == 0 {
						client.ApiV1alpha1().
							SnapshotJobs(snapshotjob.Namespace).
							Delete(ctx, snapshotjob.Name, metav1.DeleteOptions{})
					}
					instanceUUID := uuid.MustParse(snapshotjob.Spec.InstanceUUID)
					if snapshotjob.Status.JobStatus.Succeeded > 0 {
						deleteNovaNotebook := snapshotjob.Spec.DeleteNovaNotebook
						if deleteNovaNotebook {
							if err = client.ApiV1alpha1().NovaNotebooks(snapshotjob.Namespace).Delete(
								ctx, snapshotjob.Name, metav1.DeleteOptions{},
							); err != nil {
								r.log.Errorf("Delete NovaNotebook failed(instance %s): %s", instanceUUID, err)
							}
							if err = syncInsStatus(ctx, instanceUUID, constant.PodStatusStopped); err != nil {
								r.log.Errorf("Callback failed(instance %s): %s", instanceUUID, err)
							}
							if err = syncInsEventStatus(ctx, instanceUUID, ""); err != nil {
								r.log.Errorf("Callback failed(instance %s): %s", instanceUUID, err)
							}
						} else {
							if err = syncInsEventStatus(ctx, instanceUUID, constant.CustomPodEventStatusSnapshotSucceeded); err != nil {
								r.log.Errorf("Callback failed(instance %s): %s", instanceUUID, err)
							}
						}
						err = snapshotJobCallback(ctx, SnapshotVO{
							Artifact:           snapshotjob.Spec.Artifact,
							InstanceUUID:       instanceUUID,
							RepositoryUUID:     uuid.MustParse(snapshotjob.Spec.RepositoryUUID),
							DeleteNovaNotebook: deleteNovaNotebook,
						})
						if err != nil {
							r.log.Errorf("Callback failed(instance %s): %s", instanceUUID, err)
						}
					} else {
						if err := syncInsEventStatus(ctx, instanceUUID, constant.CustomPodEventStatusSnapshotError); err != nil {
							r.log.Errorf("Callback failed(instance %s): %s", instanceUUID, err)
						}
					}
				}
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

type SSHInfo struct {
	Host     string
	Port     int32
	UserName string
	Password string
}

// todo fy 逻辑外泄，这里需要重构到
func (r *NovaNotebookManager) SSHInfo(ctx context.Context, name string, namespace string) (*SSHInfo, error) {
	sshInfo := &SSHInfo{}

	client, err := r.k8sClient.Client()
	if err != nil {
		return sshInfo, err
	}

	readyNodes, err := r.k8sClient.GetReadyNodes(ctx)
	if err != nil {
		return sshInfo, err
	}

	index := rand.Intn(len(readyNodes))
	node := readyNodes[index]
	sshInfo.Host = node.Status.Addresses[0].Address

	statefulSet, err := client.AppsV1().StatefulSets(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return sshInfo, err
	}

	for _, env := range statefulSet.Spec.Template.Spec.Containers[0].Env {
		if env.Name == "NB_INIT_PASSWORD" {
			sshInfo.Password = env.Value
			sshInfo.UserName = "root"
		}
	}

	svc, err := client.CoreV1().Services(namespace).Get(ctx, fmt.Sprintf("%s-node-port", name), metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return sshInfo, nil
	}
	if err != nil {
		return sshInfo, err
	}
	for _, port := range svc.Spec.Ports {
		if port.Name == "ssh" {
			sshInfo.Port = port.NodePort
		}
	}

	return sshInfo, nil
}

func (r *NovaNotebookManager) ExtraTCPSvcInfo(ctx context.Context, name string, namespace string) ([]*rpc.SvcInfo, error) {
	return r.k8sClient.SvcInfo(ctx, fmt.Sprintf("%s-node-port", name), namespace)
}

func (r *NovaNotebookManager) Snapshot(ctx context.Context, snapshotVO *SnapshotVO) error {
	snapshotJob := &taskv1.SnapshotJob{
		ObjectMeta: metav1.ObjectMeta{
			Name:      snapshotVO.Name,
			Namespace: snapshotVO.Namespace,
		},
		Spec: taskv1.SnapshotJobSpec{
			Artifact:           snapshotVO.Artifact,
			OCIUsername:        snapshotVO.OCIUsername,
			OCIPassword:        snapshotVO.OCIPassword,
			InstanceUUID:       snapshotVO.InstanceUUID.String(),
			RepositoryUUID:     snapshotVO.RepositoryUUID.String(),
			DeleteNovaNotebook: snapshotVO.DeleteNovaNotebook,
			ProjectName:        snapshotVO.ProjectName,
			InsecureSkipVerify: snapshotVO.InsecureSkipVerify,
		},
	}

	client, err := r.rpc.NovaNotebookClient()
	if err != nil {
		return err
	}

	_, err = client.ApiV1alpha1().SnapshotJobs(snapshotJob.Namespace).Get(ctx, snapshotJob.Name, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	if !apierrors.IsNotFound(err) {
		err = client.ApiV1alpha1().SnapshotJobs(snapshotJob.Namespace).Delete(ctx, snapshotJob.Name, metav1.DeleteOptions{})
		if err != nil {
			return err
		}
	}
	_, err = client.ApiV1alpha1().SnapshotJobs(snapshotJob.Namespace).Create(ctx, snapshotJob, metav1.CreateOptions{})
	return err
}
