package biz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"time"

	"nova/internal/biz/manager"
	"nova/internal/constant"
	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/kit/middleware/auth"
	"nova/internal/kit/resperms"
	"nova/internal/rpc"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	v1 "k8s.io/api/core/v1"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
	volcanov1 "volcano.sh/apis/pkg/apis/batch/v1alpha1"
)

const (
	TFJob        = "Tensorflow"
	PYTORCHJob   = "Pytorch"
	MPIJob       = "Mpi"
	DEEPSPEEDJob = "Deepspeed"
)

type TrainingJobParams struct {
	TaskName              string `validate:"required,alias_name"` // 任务名称
	Name                  string // 英文名称
	UUID                  uuid.UUID
	Framework             string              `validate:"required"` // 训练框架
	Queue                 string              `validate:"required"` // 队列名称
	PriorityClassName     string              `validate:"required"` // 优先级
	MinAvailable          int32               `validate:"gte=0"`    // 最低可用任务数
	MaxRetry              int32               `validate:"gte=0"`    // 最大重试次数
	Plugins               map[string][]string // 插件
	Policies              []map[string]string // 调度策略
	Tasks                 []taskv1.TaskParams `validate:"required,gt=0"` // 任务参数
	Tags                  []*KeyValue
	Envs                  []*KeyValue
	Creator               string    `validate:"required"`
	WorkspaceName         string    `validate:"required"`
	Namespace             string    `validate:"required"`
	FlavorUUID            uuid.UUID `validate:"required"`
	ImageUUID             uuid.UUID `validate:"required"`
	StorageUUIDs          []string  `validate:"dive,required,uuid"`
	CustomStorages        []CustomStorage
	ActiveDeadlineSeconds int64  `validate:"omitempty,gt=0"`
	HTTPServerDomain      string `validate:"required,domain"`
	ShmConfigEnabled      bool
	ShmConfigDevice       v1.StorageMedium `json:"device,omitempty" validate:"omitempty,oneof=Memory HugePages HugePages-"`
	ShmConfigSize         string           `json:"size,omitempty" validate:"omitempty,size"`

	WorkingDir string `validate:"omitempty,abspath"`
	RunAsUser  *wrappers.Int64Value
	RunAsGroup *wrappers.Int64Value
}

type TrainingJob struct {
	ID        int64
	UUID      uuid.UUID
	Name      string
	TaskName  string
	Framework string

	Creator           string
	Status            constant.TrainingJobStatus
	FlavorID          int64
	ImageID           int64
	Tags              []*KeyValue
	QueueID           int64
	QueueName         string
	PriorityClassName string
	WorkspaceName     string
	Namespace         string
	Values            string
	IsSynced          bool
	IsDeleted         bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
	FirstRunningAt    time.Time
	FinishedAt        time.Time
	StorageIDs        []int64

	Edges TrainingJobEdges

	CPUUtil    string
	MemUtil    string
	GpuUtil    string
	GpuMemUtil string
}

type TrainingJobEdges struct {
	Flavor           *Flavor
	Image            *Image
	Queue            *VolcanoQueue
	DataStorages     []*DataStorage
	StatusConditions []*StatusCondition
}

func (i *TrainingJob) StatusText() string {
	return constant.TrainingJobStatus(i.Status).Text()
}

type ListTrainingJobParams struct {
	/* RecycleParams Required */
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
	/* RecycleParams Required */

	Name              *wrappers.StringValue
	WorkspaceName     *wrappers.StringValue
	Namespace         *wrappers.StringValue
	Framework         *wrappers.StringValue
	Status            *wrappers.StringValue
	IsSynced          *wrappers.BoolValue
	Queue             *wrappers.StringValue
	PriorityClassName *wrappers.StringValue
	Creator           *wrappers.StringValue

	WithMonitorings *wrappers.BoolValue
	NamespaceList   []string
}

type ExistTrainingJobParams struct {
	TaskName      string `validate:"required,alias_name"` // 任务名称
	WorkspaceName string `validate:"required"`
	Namespace     string `validate:"required"`
}

type TrainingJobRepo interface {
	Create(context.Context, *TrainingJob) error
	Update(ctx context.Context, bizTrainingJob *TrainingJob) error
	Detail(context.Context, uuid.UUID) (*TrainingJob, error)
	FindByName(ctx context.Context, namespace, name string) (*TrainingJob, error)
	Total(context.Context, *ListTrainingJobParams) (int, error)
	List(context.Context, *ListTrainingJobParams, *kit.PageRequest) ([]*TrainingJob, error)
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Delete(context.Context, uuid.UUID) error
	Cleanup(context.Context, uuid.UUID) error
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
	DetailWithEdges(context.Context, uuid.UUID) (*TrainingJob, error)
	DetailByName(ctx context.Context, name string) (*TrainingJob, error)
	GetStatusStatistics(ctx context.Context, params *StatusCountParams) ([]*StatusCount, error)
	BatchStatusStatistics(ctx context.Context, params *BatchStatusStatisticsParams) ([]*BatchStatusStatisticsRepo, error)
}

type TrainingJobUsecase struct {
	repo               TrainingJobRepo
	queue              *VolcanoQueueUsecase
	flavor             *FlavorUsecase
	image              *ImageUsecase
	storage            *DataStorageUsecase
	storageEngine      *StorageEngineUsecase
	quota              *QuotaUsecase
	statusCondition    *StatusConditionUsecase
	handleError        *cerrors.HandleError
	jobManager         *manager.TrainingJobManager
	podManager         *manager.PodManager
	tensorboardManager *manager.NovaTensorboardManager
	eventMsgSender     rpc.IEventMessageSender
	prometheus         rpc.IPromClient
	log                *log.Helper
}

func NewTrainingJobUsecase(
	logger log.Logger,
	repo TrainingJobRepo,
	queue *VolcanoQueueUsecase,
	flavor *FlavorUsecase,
	image *ImageUsecase,
	storage *DataStorageUsecase,
	storageEngine *StorageEngineUsecase,
	quota *QuotaUsecase,
	statusCondition *StatusConditionUsecase,
	jobManager *manager.TrainingJobManager,
	podManager *manager.PodManager,
	tensorboardManager *manager.NovaTensorboardManager,
	eventMsgSender rpc.IEventMessageSender,
	prometheus rpc.IPromClient,
) *TrainingJobUsecase {
	return &TrainingJobUsecase{
		repo:               repo,
		queue:              queue,
		flavor:             flavor,
		image:              image,
		storage:            storage,
		storageEngine:      storageEngine,
		quota:              quota,
		statusCondition:    statusCondition,
		jobManager:         jobManager,
		podManager:         podManager,
		tensorboardManager: tensorboardManager,
		eventMsgSender:     eventMsgSender,
		prometheus:         prometheus,
		log:                kit.LogHelper(logger),
		handleError:        cerrors.NewHandleError(logger),
	}
}

func (r *TrainingJobUsecase) GenerateUUID(taskName, workspaceName, namespace string) uuid.UUID {
	return kit.GeneratorUUID(taskName, workspaceName, namespace)
}

func (r *TrainingJobUsecase) Create(ctx context.Context, job *TrainingJobParams) error {
	if err := kit.Validate(job); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, job.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	params := &ExistTrainingJobParams{
		TaskName:      job.TaskName,
		WorkspaceName: job.WorkspaceName,
		Namespace:     job.Namespace,
	}
	exist, err := r.Exist(ctx, params)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if exist {
		return r.handleError.ErrInvalidInput(ctx, errors.New("training job already exists"))
	}

	flavor, err := r.flavor.Detail(ctx, job.FlavorUUID)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	image, err := r.image.Detail(ctx, job.ImageUUID)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	if len(image.Arch) > 0 && !slices.Contains(image.Arch, flavor.Arch) {
		return r.handleError.ErrInvalidInput(ctx, errors.New("architecture of flavor and image is not match"))
	}
	uuidj := r.GenerateUUID(job.TaskName, job.WorkspaceName, job.Namespace)
	job.Name = fmt.Sprintf("job-%s", uuidj.String())
	job.UUID = uuidj

	var storages []*DataStorage
	if len(job.StorageUUIDs) > 0 {
		storageUUIDs := kit.MapFunc(job.StorageUUIDs, func(s string) uuid.UUID {
			return uuid.MustParse(s)
		})
		storages, err = r.storage.List(ctx, &ListDataStorageParams{UUIDs: storageUUIDs}, nil)
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
	}

	dataStorage, err := r.storage.GetTensorboardStorage(ctx)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	storages = append(storages, dataStorage)

	//处理存储的单位
	storages = r.storage.FormatSizeMi(storages...)

	storageIDs := kit.MapFunc(storages, func(s *DataStorage) int64 {
		return s.ID
	})

	queue, err := r.queue.Detail(ctx, r.queue.GenerateUUID(job.Queue))
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	values, err := r.buildTrainingJobValues(job, flavor, image, storages)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	trainingJob := &TrainingJob{
		UUID:              uuidj,
		TaskName:          job.TaskName,
		Name:              job.Name,
		Framework:         job.Framework,
		Creator:           job.Creator,
		WorkspaceName:     job.WorkspaceName,
		Namespace:         job.Namespace,
		FlavorID:          flavor.ID,
		ImageID:           image.ID,
		QueueName:         job.Queue,
		QueueID:           queue.ID,
		PriorityClassName: job.PriorityClassName,
		Tags:              job.Tags,
		StorageIDs:        storageIDs,
		IsSynced:          false,
		IsDeleted:         false,
		Values:            string(values),
		Status:            constant.TrainingJobStatusInit,
	}

	// replicas, err := r.sumReplicas(trainingJob.Values)
	// if err != nil {
	// 	return r.handleError.ErrInternal(ctx, err)
	// }
	// if err = r.quota.ConsumeQuota(ctx, job.WorkspaceName, flavor.UUID, replicas); err != nil {
	// 	return r.handleError.ErrInternal(ctx, err)
	// }

	err = r.repo.Create(ctx, trainingJob)
	if err != nil {
		// errRet := r.quota.ReleaseQuota(ctx, job.WorkspaceName, flavor.UUID, replicas)
		// if errRet != nil {
		// 	_ = r.handleError.ErrInternal(ctx, errRet)
		// }
		return r.handleError.ErrInternal(ctx, err)
	}

	_, _ = r.statusCondition.Create(ctx, &StatusCondition{
		OwnerType:          string(constant.TaskTypeTrainingJob),
		OwnerUUID:          trainingJob.UUID.String(),
		Status:             string(constant.TrainingJobStatusInit),
		StatusText:         trainingJob.StatusText(),
		LastTransitionTime: time.Now(),
		Message:            fmt.Sprintf("%s %s is %s", constant.TaskTypeTrainingJob, trainingJob.Name, constant.TrainingJobStatusInit),
	})

	return r.jobManager.Apply(ctx, trainingJob.Values)
}

func (r *TrainingJobUsecase) Detail(ctx context.Context, uuid uuid.UUID) (*TrainingJob, error) {
	job, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, err
	}
	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, job.Namespace); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}
	return job, nil
}

func (r *TrainingJobUsecase) Total(ctx context.Context, params *ListTrainingJobParams) (int, error) {
	if err := kit.Validate(params); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 处理命名空间参数
	if err := r.handleNamespaceParams(ctx, params); err != nil {
		return 0, err
	}

	return r.repo.Total(ctx, params)
}

func (r *TrainingJobUsecase) List(ctx context.Context, params *ListTrainingJobParams, page *kit.PageRequest) ([]*TrainingJob, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 处理命名空间参数
	if err := r.handleNamespaceParams(ctx, params); err != nil {
		return nil, err
	}

	list, err := r.repo.List(ctx, params, page)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	if !params.WithMonitorings.GetValue() {
		return list, nil
	}

	namespace := params.Namespace.GetValue()
	cpuUtilMap, memUtilMap, gpuUtilMap, gpuMemUtilMap, err := listPrometheusMonitoringUtil(ctx, r.prometheus, namespace)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	for _, trainingJob := range list {
		uuid := trainingJob.UUID.String()
		name := trainingJob.Name
		util, ok := cpuUtilMap[uuid]
		if ok {
			trainingJob.CPUUtil = strconv.FormatFloat(float64(util), 'f', 2, 64)
		}
		util, ok = memUtilMap[uuid]
		if ok {
			trainingJob.MemUtil = strconv.FormatFloat(float64(util), 'f', 2, 64)
		}
		util, ok = gpuUtilMap[name]
		if ok {
			trainingJob.GpuUtil = util.String()
		}
		util, ok = gpuMemUtilMap[name]
		if ok {
			trainingJob.GpuMemUtil = util.String()
		}
	}

	return list, nil
}

func (r *TrainingJobUsecase) Stop(ctx context.Context, uuid uuid.UUID) error {
	job, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, job.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	if job.Status != constant.TrainingJobStatusStopped {
		job.Status = constant.TrainingJobStatusStopped
		if err := r.upsert(ctx, job); err != nil {
			return err
		}
	}

	return r.jobManager.Delete(ctx, job.Values)
}

func (r *TrainingJobUsecase) StopByName(ctx context.Context, vo InstanceStopByNameVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	job, err := r.repo.FindByName(ctx, vo.Namespace, vo.Name)
	if err != nil {
		return err
	}

	if job.Status != constant.TrainingJobStatusStopped {
		if vo.Reason == StopReasonRecycle {
			_, _ = r.statusCondition.Create(ctx, &StatusCondition{
				OwnerType:          string(constant.TaskTypeTrainingJob),
				OwnerUUID:          job.UUID.String(),
				Status:             "SystemOperation",
				StatusText:         "系统操作",
				LastTransitionTime: time.Now(),
				Message:            fmt.Sprintf("%s %s %s", constant.TaskTypeTrainingJob, job.Name, StopReasonRecycleText),
			})
		}
		job.Status = constant.TrainingJobStatusStopped
		if err := r.upsert(ctx, job); err != nil {
			return err
		}
	}

	return r.jobManager.Delete(ctx, job.Values)
}

func (r *TrainingJobUsecase) Delete(ctx context.Context, uuid uuid.UUID) error {
	job, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, job.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	// replicas, err := r.sumReplicas(job.Values)
	// if err != nil {
	// 	return r.handleError.ErrInternal(ctx, err)
	// }
	// // err = r.quota.ReleaseQuota(ctx, job.WorkspaceName, job.Edges.Flavor.UUID, replicas)
	// // if err != nil {
	// // 	return r.handleError.ErrInternal(ctx, err)
	// // }

	if job.Status != constant.TrainingJobStatusStopped {
		return r.handleError.ErrInvalidInput(ctx, errors.New("training job status is not stopped"))
	}

	err = r.repo.Delete(ctx, uuid)
	if err != nil {
		return err
	}

	return r.jobManager.Delete(ctx, job.Values)
}

func (r *TrainingJobUsecase) Tensorboard(ctx context.Context, tensorboardVO TensorboardVO) error {
	if err := kit.Validate(tensorboardVO); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	trainingJobUUIDs := kit.MapFunc(tensorboardVO.UUIDs, func(s string) uuid.UUID {
		return uuid.MustParse(s)
	})

	trainingJobs, err := r.repo.List(ctx, &ListTrainingJobParams{
		UUIDs: trainingJobUUIDs,
	}, nil)
	if err != nil {
		return err
	}
	if len(trainingJobs) == 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("training job not found"))
	}

	dataStorage, err := r.storage.GetTensorboardStorage(ctx)
	if err != nil {
		return err
	}

	nameAndNamespaces := make([]NameAndNamespace, len(trainingJobs))
	for i, job := range trainingJobs {
		nameAndNamespaces[i] = NameAndNamespace{
			Name:      job.Name,
			Namespace: job.Namespace,
		}
	}
	values, err := buildTensorboardValues(nameAndNamespaces, tensorboardVO, dataStorage)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return r.tensorboardManager.Apply(ctx, string(values))
}

func (r *TrainingJobUsecase) ListPodsDetail(ctx context.Context, uuid uuid.UUID) ([]manager.PodDetail, error) {
	trainingJob, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, trainingJob.Namespace); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}

	details, err := r.podManager.ListPods(ctx, trainingJob.Name, trainingJob.Namespace)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return details, nil
}

func (r *TrainingJobUsecase) SyncStatus(ctx context.Context) error {
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}
	r.jobManager.WatchResourceStatus(ctx, namespace, r.callback)
	return nil
}

func (r *TrainingJobUsecase) callback(ctx context.Context, uuid uuid.UUID, status constant.TrainingJobStatus) error {
	job, err := r.repo.Detail(ctx, uuid)
	if err != nil || job.Status == status {
		return err
	}
	job.IsSynced = true
	job.Status = status
	volcanoStatus := volcanov1.JobPhase(status)
	if volcanoStatus == volcanov1.Running && job.FirstRunningAt.IsZero() {
		job.FirstRunningAt = time.Now()
	}
	if (volcanoStatus == volcanov1.Aborted ||
		volcanoStatus == volcanov1.Completed ||
		volcanoStatus == volcanov1.Failed ||
		volcanoStatus == volcanov1.Terminated) && job.FinishedAt.IsZero() {
		job.FinishedAt = time.Now()
	}
	if err = r.upsert(ctx, job); err != nil {
		return err
	}

	condition, _ := r.statusCondition.Create(ctx, &StatusCondition{
		OwnerType:          string(constant.TaskTypeTrainingJob),
		OwnerUUID:          uuid.String(),
		Status:             string(status),
		StatusText:         job.StatusText(),
		LastTransitionTime: time.Now(),
		Message:            fmt.Sprintf("%s %s is %s", constant.TaskTypeTrainingJob, job.Name, status),
	})

	title, body := fmt.Sprintf("任务%s", job.StatusText()), fmt.Sprintf("任务名称: %s %s", job.TaskName, job.Name)
	if volcanoStatus == volcanov1.Failed {
		r.eventMsgSender.ToastError(ctx, job.Creator, title, body, "")
	} else {
		r.eventMsgSender.ToastSuccess(ctx, job.Creator, title, body, "")
	}

	_ = r.sendTrainingJobStatusMessage(ctx, job, condition)
	return nil
}

func (r *TrainingJobUsecase) sendTrainingJobStatusMessage(ctx context.Context, job *TrainingJob, condition *StatusCondition) error {
	trainingJobInfo := map[string]interface{}{
		"uuid":          job.UUID.String(),
		"name":          job.Name,
		"status":        job.Status,
		"statusText":    job.StatusText(),
		"taskName":      job.TaskName,
		"creator":       job.Creator,
		"workspaceName": job.WorkspaceName,
		"namespace":     job.Namespace,
		"condition":     condition,
		"ownerType":     constant.TaskTypeTrainingJob,
		"ownerUUID":     job.UUID.String(),
	}
	msgBytes, err := json.Marshal(trainingJobInfo)
	if err != nil {
		return err
	}
	kit.GetWebSocket().BroadcastToAllNodes(kit.WebSocketMessage{
		Type: kit.StatusMessageType,
		Payload: kit.Payload{
			Title:   job.TaskName,
			Message: string(msgBytes),
			Status:  string(job.Status),
		},
		ReceiveScope: kit.ReceiveScopeNamespace,
		ReceiverName: job.Namespace,
		Timestamp:    time.Now(),
	})
	return nil
}

func (r *TrainingJobUsecase) upsert(ctx context.Context, job *TrainingJob) error {
	if job.ID > 0 {
		return r.repo.Update(ctx, job)
	}

	return r.repo.Create(ctx, job)
}

func (r *TrainingJobUsecase) DetailByName(ctx context.Context, name string) (*TrainingJob, error) {
	return r.repo.DetailByName(ctx, name)
}

func (r *TrainingJobUsecase) Exist(ctx context.Context, params *ExistTrainingJobParams) (bool, error) {
	if err := kit.Validate(params); err != nil {
		return false, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Exist(ctx, r.GenerateUUID(params.TaskName, params.WorkspaceName, params.Namespace))
}

func (r *TrainingJobUsecase) GetStatusStatistics(ctx context.Context, params *StatusCountParams) ([]*StatusCount, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.GetStatusStatistics(ctx, params)
}

func (r *TrainingJobUsecase) BatchStatusStatistics(ctx context.Context, params *BatchStatusStatisticsParams) ([]*BatchStatusStatisticsRepo, error) {
	return r.repo.BatchStatusStatistics(ctx, params)
}

func (r *TrainingJobUsecase) handleNamespaceParams(
	ctx context.Context,
	params *ListTrainingJobParams,
) error {
	// 获取用户信息
	userInfo, err := auth.GetUserInfo(ctx)
	if err != nil {
		return r.handleError.ErrInternal(ctx, fmt.Errorf("获取用户信息失败: %w", err))
	}
	// 如果未指定命名空间，使用用户所有项目
	if params.Namespace == nil {
		params.NamespaceList = userInfo.Projects
		return nil
	}

	// 如果指定了命名空间，检查权限
	if params.Namespace.Value != "" {
		if err := resperms.CheckUserProject(ctx, params.Namespace.Value); err != nil {
			return r.handleError.ErrPermissionDenied(ctx, err)
		}
	}

	return nil
}

/* Recycle Implementation */
func (r *TrainingJobUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.DetailWithEdges(ctx, uuid)
	if err != nil {
		return false
	}
	return detail.IsDeleted
}

func (r *TrainingJobUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *TrainingJobUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.repo.RecoverBatch(ctx, uuids)
}

func (r *TrainingJobUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListTrainingJobParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *TrainingJob) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */
