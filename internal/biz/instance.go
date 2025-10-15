package biz

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"nova/internal/biz/manager"
	"nova/internal/constant"
	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/kit/middleware/auth"
	"nova/internal/kit/resperms"
	"nova/internal/rpc"

	auc "nova/protos/auc/v1"
	pb "nova/protos/nova/v1"
	vgpuV1 "nova/protos/vgpu/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

// 错误类型定义
var (
	ErrInstanceNotFound       = errors.New("instance not found")
	ErrInvalidInstanceStatus  = errors.New("invalid instance status")
	ErrRepositoryTypeMismatch = errors.New("repository type is not tenant image")
	ErrArtifactMismatch       = errors.New("artifact is not match repository")
)

type ListInstanceParams struct {
	/* RecycleParams Required */
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
	/* RecycleParams Required */
	Name          *wrappers.StringValue
	WorkspaceName *wrappers.StringValue
	Namespace     *wrappers.StringValue `validate:"required_if=WithMonitorings true"`
	Creator       *wrappers.StringValue
	FlavorUUID    *wrappers.StringValue `validate:"omitempty,uuid"`
	ImageUUID     *wrappers.StringValue `validate:"omitempty,uuid"`
	Status        *wrappers.StringValue
	IsSynced      *wrappers.BoolValue

	WithMonitorings *wrappers.BoolValue
	NamespaceList   []string
}

type Instance struct {
	ID          int64
	UUID        uuid.UUID
	Status      constant.PodStatus
	EventStatus constant.CustomPodEventStatus
	FlavorID    int64
	FlavorUUID  uuid.UUID
	ImageID     int64
	ImageUUID   uuid.UUID
	Tags        []*KeyValue
	IsSynced    bool
	IsDeleted   bool
	CreatedAt   time.Time

	TaskName      string
	Name          string
	Creator       string
	WorkspaceName string
	Namespace     string
	Values        string

	Edges      InstanceEdges
	StorageIDs []int64
	SecretIDs  []int64

	CPUUtil    string
	MemUtil    string
	GpuUtil    string
	GpuMemUtil string
}

// Validate 验证实例字段
func (i *Instance) Validate() error {
	if i.UUID == uuid.Nil {
		return errors.New("instance UUID cannot be empty")
	}
	if i.Name == "" {
		return errors.New("instance name cannot be empty")
	}
	if i.Namespace == "" {
		return errors.New("instance namespace cannot be empty")
	}
	if i.WorkspaceName == "" {
		return errors.New("workspace name cannot be empty")
	}
	return nil
}

func (i *Instance) StatusText() string {
	return constant.PodStatus(i.Status).Text()
}

func (i *Instance) EventStatusText() string {
	return constant.CustomPodEventStatus(i.EventStatus).Text()
}

type ExtraHTTPService struct {
	Name           string `validate:"required"`
	Port           int32  `validate:"required,port"`
	EnabledRewrite bool
}

type TCPService struct {
	Name     string `validate:"required"`
	Port     int32  `validate:"required,port"`
	NodePort int32  `validate:"omitempty,port"`
}

type AiDeployerTask struct {
	Replicas          int64  `validate:"required,gt=0"`
	TaskName          string `validate:"required,alias_name"`
	WorkspaceName     string `validate:"required"`
	ProjectName       string `validate:"required"`
	Creator           string `validate:"required"`
	JupyterEnabled    bool
	VscodeEnabled     bool
	SSHEnabled        bool
	SecretUUIDs       []string `validate:"dive,required,uuid"`
	ExtraHTTPServices []ExtraHTTPService
	ExtraTCPServices  []TCPService
	FlavorUUID        uuid.UUID `validate:"required"`
	ImageUUID         uuid.UUID `validate:"required"`
	IDEDomain         string    `validate:"required,domain"`
	StorageUUIDs      []string  `validate:"dive,required,uuid"`
	CustomStorages    []CustomStorage
	Tags              []*KeyValue
	Envs              []*KeyValue
	Command           []string
	Args              []string
	ShmConfigEnabled  bool
	ShmConfigDevice   v1.StorageMedium `json:"device,omitempty" validate:"omitempty,oneof=Memory HugePages HugePages-"`
	ShmConfigSize     string           `json:"size,omitempty" validate:"omitempty,size"`
	Schedule          PodOnceSchedule

	WorkingDir string `validate:"omitempty,abspath"`
	RunAsUser  *wrappers.Int64Value
	RunAsGroup *wrappers.Int64Value
	QOS        v1.PodQOSClass `validate:"oneof=Guaranteed Burstable"`
}

type KeyValue struct {
	Name  string `json:"name" validate:"required"`
	Value string `json:"value" validate:"required"`
}

type InstanceEdges struct {
	Flavor           *Flavor
	Image            *Image
	DataStorages     []*DataStorage
	Secrets          []*Secret
	StatusConditions []*StatusCondition
}

type InstanceSnapshot struct {
	UUID           uuid.UUID `validate:"required"`
	Artifact       string    `validate:"required,image"`
	RepositoryUUID uuid.UUID `validate:"required"`
}

type InstanceStopByNameVO struct {
	Name      string `validate:"required"`
	Namespace string `validate:"required"`
	Reason    string
}

type ChangeInstanceGpuLimitVO struct {
	UUID      uuid.UUID `validate:"required"`
	GpuCores  int64     `validate:"gte=0"`
	GpuMemory int64     `validate:"gte=0"`
}

type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

type StatusCountParams struct {
	WorkspaceName *wrappers.StringValue
	Namespace     *wrappers.StringValue
	Creator       *wrappers.StringValue
}

type BatchStatusStatisticsRepo struct {
	WorkspaceName string `json:"workspace_name"`
	Namespace     string `json:"namespace"`
	Status        string `json:"status"`
	Count         int64  `json:"count"`
}
type BatchStatusStatisticsParams struct {
	WorkspaceNames []string
	Namespaces     []string
}

type InstanceRepo interface {
	Create(ctx context.Context, bizInstance *Instance) error
	Update(ctx context.Context, bizInstance *Instance) error
	Detail(ctx context.Context, uuid uuid.UUID) (*Instance, error)
	FindByName(ctx context.Context, namespace, name string) (*Instance, error)
	Total(ctx context.Context, params *ListInstanceParams) (int, error)
	List(ctx context.Context, params *ListInstanceParams, page *kit.PageRequest) ([]*Instance, error)
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Delete(ctx context.Context, uuid uuid.UUID) error
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*Instance, error)
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
	DetailByName(ctx context.Context, name string) (*Instance, error)
	GetStatusStatistics(ctx context.Context, params *StatusCountParams) ([]*StatusCount, error)
	BatchStatusStatistics(ctx context.Context, params *BatchStatusStatisticsParams) ([]*BatchStatusStatisticsRepo, error)
}

type InstanceUsecase struct {
	repo       InstanceRepo
	repository RepositoryRepo

	log         *log.Helper
	handleError *cerrors.HandleError

	flavor          *FlavorUsecase
	image           *ImageUsecase
	project         *ProjectUsecase
	quota           *QuotaUsecase
	resourcePool    *ResourcePoolUsecase
	secret          *SecretUsecase
	statusCondition *StatusConditionUsecase
	storage         *DataStorageUsecase
	workspace       *WorkspaceUsecase

	novaNotebook *manager.NovaNotebookManager
	pod          *manager.PodManager
	tensorboard  *manager.NovaTensorboardManager

	rpc            rpc.IRpcClient
	auditLogSender rpc.IAuditLogSender
	eventMsgSender rpc.IEventMessageSender
	prometheus     rpc.IPromClient
}

func NewInstanceUsecase(
	repo InstanceRepo,
	repository RepositoryRepo,

	logger log.Logger,

	flavor *FlavorUsecase,
	image *ImageUsecase,
	project *ProjectUsecase,
	quota *QuotaUsecase,
	resourcePool *ResourcePoolUsecase,
	secret *SecretUsecase,
	statusCondition *StatusConditionUsecase,
	storage *DataStorageUsecase,
	workspace *WorkspaceUsecase,

	novaNotebook *manager.NovaNotebookManager,
	pod *manager.PodManager,
	tensorboard *manager.NovaTensorboardManager,

	rpc rpc.IRpcClient,
	auditLogSender rpc.IAuditLogSender,
	eventMsgSender rpc.IEventMessageSender,
	prometheus rpc.IPromClient,
) *InstanceUsecase {
	return &InstanceUsecase{
		repo:       repo,
		repository: repository,

		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),

		flavor:          flavor,
		image:           image,
		project:         project,
		quota:           quota,
		resourcePool:    resourcePool,
		secret:          secret,
		statusCondition: statusCondition,
		storage:         storage,
		workspace:       workspace,

		novaNotebook: novaNotebook,
		pod:          pod,
		tensorboard:  tensorboard,

		rpc:            rpc,
		auditLogSender: auditLogSender,
		eventMsgSender: eventMsgSender,
		prometheus:     prometheus,
	}
}

func (r *InstanceUsecase) GenerateUUID(instance *Instance, index int) uuid.UUID {
	return kit.GeneratorUUID()
}

func (r *InstanceUsecase) CreateTask(ctx context.Context, task *AiDeployerTask) ([]*Instance, error) {
	if err := kit.Validate(task); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, task.ProjectName); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}

	instances := []*Instance{}
	flavor, err := r.flavor.Detail(ctx, task.FlavorUUID)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	image, err := r.image.Detail(ctx, task.ImageUUID)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	if len(image.Arch) > 0 && !slices.Contains(image.Arch, flavor.Arch) {
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("architecture of flavor and image is not match"))
	}

	var storages []*DataStorage
	if len(task.StorageUUIDs) > 0 {
		storageUUIDs := kit.MapFunc(task.StorageUUIDs, func(s string) uuid.UUID {
			return uuid.MustParse(s)
		})
		storages, err = r.storage.List(
			ctx,
			&ListDataStorageParams{
				UUIDs:     storageUUIDs,
				IsEnabled: &wrappers.BoolValue{Value: true},
			},
			nil,
		)
		if err != nil {
			return nil, r.handleError.ErrInternal(ctx, err)
		}
	}

	var secrets []*Secret
	if len(task.SecretUUIDs) > 0 {
		secrets, err = r.secret.List(ctx, &ListSecretParams{
			UUIDs:     kit.MapFunc(task.SecretUUIDs, func(s string) uuid.UUID { return uuid.MustParse(s) }),
			IsEnabled: &wrappers.BoolValue{Value: true},
		}, nil)
		if err != nil {
			return nil, r.handleError.ErrInternal(ctx, err)
		}
		if len(kit.FilterFunc(secrets, func(s *Secret) bool { return s.Type != SecretTypeSSH })) > 0 {
			return nil, r.handleError.ErrInvalidInput(ctx, errors.New("instance secret must only contain ssh secret"))
		}
	}

	tensorboardStorage, err := r.storage.GetTensorboardStorage(ctx)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	storages = append(storages, tensorboardStorage)

	if task.SSHEnabled || task.VscodeEnabled || task.JupyterEnabled {
		initDataStorage, err := r.storage.DetailWithStorageEngine(ctx, InitDataStorageName)
		if err != nil {
			return nil, r.handleError.ErrInternal(ctx, err)
		}
		initDataStorage.SubPath = strings.ToLower(flavor.Arch)
		storages = append(storages, initDataStorage)
	}

	//处理存储的单位
	storages = r.storage.FormatSizeMi(storages...)

	storages = kit.UniqBy(storages, func(s *DataStorage) string { return s.Name })
	storageIDs := kit.MapFunc(storages, func(s *DataStorage) int64 { return s.ID })

	secretIDs := kit.MapFunc(secrets, func(s *Secret) int64 { return s.ID })

	projectSettings, err := r.workspace.GetProjectSettings(ctx, ProjectName{ProjectName: task.ProjectName})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	preemptibleMode := projectSettings.PreemptibleMode
	if preemptibleMode == "on" {
		task.Tags = append(task.Tags, &KeyValue{Name: "hami.io/qos", Value: "Best-Effort"})
	}
	factor := func() int {
		configMapServiceClient, err := r.rpc.ConfigMapService()
		if err != nil {
			return 0
		}
		configMap, err := configMapServiceClient.GetConfigMap(ctx, &auc.GetConfigMapRequest{
			Key: "INSTANCE_REQ_LIMIT_FACTOR",
		})
		if err != nil {
			return 0
		}
		factor, err := strconv.Atoi(configMap.Value)
		if err != nil {
			return 0
		}
		return factor
	}()

	task.Tags = kit.UniqBy(task.Tags, func(t *KeyValue) string { return t.Name + ":" + t.Value })

	for i := 0; i < int(task.Replicas); i++ {
		instance := &Instance{
			TaskName:      task.TaskName,
			FlavorID:      flavor.ID,
			FlavorUUID:    flavor.UUID,
			ImageID:       image.ID,
			ImageUUID:     image.UUID,
			Tags:          task.Tags,
			WorkspaceName: task.WorkspaceName,
			Namespace:     task.ProjectName,
			Creator:       task.Creator,
			Status:        constant.PodStatusInit,
			StorageIDs:    storageIDs,
			SecretIDs:     secretIDs,
			IsSynced:      false,
			IsDeleted:     false,
		}
		uuid := r.GenerateUUID(instance, i)
		instance.UUID = uuid
		instance.Name = fmt.Sprintf("tk-%d-%s", i, uuid.String())

		values, err := buildInstanceValues(task, instance, flavor, image, storages, secrets, factor)
		if err != nil {
			return instances, r.handleError.ErrInternal(ctx, err)
		}

		instance.Values = string(values)

		err = r.processQuota(ctx, instance, QuotaOccupyReasonCreateInstance, true)
		if err != nil {
			return instances, r.handleError.ErrQuotaNotEnough(ctx, err)
		}

		ins, err := r.create(ctx, instance)
		if err != nil {
			return instances, err
		}

		instances = append(instances, ins)
	}

	return instances, err
}

func (r *InstanceUsecase) create(ctx context.Context, instance *Instance) (*Instance, error) {
	// 验证实例
	if err := instance.Validate(); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	exist, err := r.repo.Exist(ctx, instance.UUID)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if exist {
		return nil, r.handleError.ErrAlreadyExists(ctx, fmt.Errorf("name=%s", instance.Name))
	}

	if err := r.upsert(ctx, instance); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	_, _ = r.statusCondition.Create(ctx, &StatusCondition{
		OwnerType:          string(constant.TaskTypeInstance),
		OwnerUUID:          instance.UUID.String(),
		Status:             string(instance.Status),
		StatusText:         instance.StatusText(),
		LastTransitionTime: time.Now(),
		Message:            fmt.Sprintf("%s %s is %s", constant.TaskTypeInstance, instance.Name, instance.Status),
	})

	if err := r.apply(ctx, instance.UUID); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Detail(ctx, instance.UUID)
}

func (r *InstanceUsecase) Total(ctx context.Context, param *ListInstanceParams) (int, error) {
	if err := kit.Validate(param); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 处理命名空间参数
	if err := r.handleNamespaceParams(ctx, param); err != nil {
		return 0, err
	}

	return r.repo.Total(ctx, param)
}

func (r *InstanceUsecase) List(ctx context.Context, param *ListInstanceParams, page *kit.PageRequest) ([]*Instance, error) {
	if err := kit.Validate(param); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 处理命名空间参数
	if err := r.handleNamespaceParams(ctx, param); err != nil {
		return nil, err
	}

	list, err := r.repo.List(ctx, param, page)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	if !param.WithMonitorings.GetValue() {
		return list, nil
	}

	namespace := param.Namespace.GetValue()
	cpuUtilMap, memUtilMap, gpuUtilMap, gpuMemUtilMap, err := listPrometheusMonitoringUtil(ctx, r.prometheus, namespace)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	for _, ins := range list {
		uuid := ins.UUID.String()
		name := ins.Name
		util, ok := cpuUtilMap[uuid]
		if ok {
			ins.CPUUtil = strconv.FormatFloat(float64(util), 'f', 2, 64)
		}
		util, ok = memUtilMap[uuid]
		if ok {
			ins.MemUtil = strconv.FormatFloat(float64(util), 'f', 2, 64)
		}
		util, ok = gpuUtilMap[name]
		if ok {
			ins.GpuUtil = util.String()
		}
		util, ok = gpuMemUtilMap[name]
		if ok {
			ins.GpuMemUtil = util.String()
		}
	}

	return list, nil
}

func (r *InstanceUsecase) Detail(ctx context.Context, uuid uuid.UUID) (*Instance, error) {
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, detail.Namespace); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}
	return detail, nil
}

func (r *InstanceUsecase) upsert(ctx context.Context, instance *Instance) error {
	// 添加验证
	if err := instance.Validate(); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	if instance.ID > 0 {
		return r.repo.Update(ctx, instance)
	}

	return r.repo.Create(ctx, instance)
}

func (r *InstanceUsecase) SyncStatus(ctx context.Context) error {
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}
	r.novaNotebook.WatchResourceStatus(ctx, namespace, r.syncInsStatus, r.syncInsEventStatus, r.deleteIns)
	r.novaNotebook.WatchSnapshotJobStatus(ctx, namespace, r.snapshotJobCallback, r.syncInsStatus, r.syncInsEventStatus)
	return nil
}

// updateInstanceStatus 提取状态更新和事件记录的通用逻辑
func (r *InstanceUsecase) updateInstanceStatus(ctx context.Context, instance *Instance, status constant.PodStatus) error {
	oldStatus := instance.Status
	instance.Status = status
	instance.IsSynced = true

	if err := r.upsert(ctx, instance); err != nil {
		return err
	}

	condition, _ := r.statusCondition.Create(ctx, &StatusCondition{
		OwnerType:          string(constant.TaskTypeInstance),
		OwnerUUID:          instance.UUID.String(),
		Status:             string(status),
		StatusText:         instance.StatusText(),
		LastTransitionTime: time.Now(),
		Message:            fmt.Sprintf("%s %s is %s", constant.TaskTypeInstance, instance.Name, status),
	})

	if status == constant.PodStatusFailed || status == constant.PodStatusUnknown {
		r.eventMsgSender.ToastError(ctx, instance.Creator, fmt.Sprintf("实例%s", instance.StatusText()),
			fmt.Sprintf("实例名称: %s %s", instance.TaskName, instance.Name), "")
	} else if oldStatus != status {
		r.eventMsgSender.ToastSuccess(ctx, instance.Creator, fmt.Sprintf("实例%s", instance.StatusText()),
			fmt.Sprintf("实例名称: %s %s", instance.TaskName, instance.Name), "")
	}
	_ = r.sendInstanceStatusMessage(ctx, instance, condition)
	return nil
}

func (r *InstanceUsecase) sendInstanceStatusMessage(ctx context.Context, instance *Instance, condition *StatusCondition) error {
	// socket 返回实例
	instanceInfo := map[string]interface{}{
		"uuid":          instance.UUID.String(),
		"name":          instance.Name,
		"status":        instance.Status,
		"statusText":    instance.StatusText(),
		"eventStatus":   instance.EventStatus,
		"taskName":      instance.TaskName,
		"creator":       instance.Creator,
		"workspaceName": instance.WorkspaceName,
		"namespace":     instance.Namespace,
		"condition":     condition,
		"ownerType":     constant.TaskTypeInstance,
		"ownerUUID":     instance.UUID.String(),
	}

	msgBytes, err := json.Marshal(instanceInfo)
	if err != nil {
		return err
	}
	kit.GetWebSocket().BroadcastToAllNodes(kit.WebSocketMessage{
		Type: kit.StatusMessageType,
		Payload: kit.Payload{
			Title:   instance.TaskName,
			Message: string(msgBytes),
			Status:  string(instance.Status),
		},
		ReceiveScope: kit.ReceiveScopeNamespace,
		ReceiverName: instance.Namespace,
		Timestamp:    time.Now(),
	})
	return nil
}

func (r *InstanceUsecase) processQuota(ctx context.Context, instance *Instance, reason string, isConsume bool) error {
	flavor, err := r.flavor.Detail(ctx, instance.FlavorUUID)
	if err != nil {
		return err
	}
	basis := &QuotaDeductionBasis{
		Replica:       1,
		Type:          flavor.Type,
		Vcpus:         flavor.Vcpus,
		RAM:           flavor.RAM,
		GpuFlavorInfo: flavor.GpuFlavorInfo,
	}

	if isConsume {
		err = r.quota.ConsumeQuota(ctx, &ConsumeQuotaParams{
			ObjectType:  ObjectTypeInstance,
			ObjectUUID:  instance.UUID,
			Basis:       basis,
			ProjectName: instance.Namespace,
			Reason:      reason,
		})
	} else {
		err = r.quota.ReleaseQuota(ctx, &ReleaseQuotaParams{
			ObjectType:  ObjectTypeInstance,
			ObjectUUID:  instance.UUID,
			Basis:       basis,
			ProjectName: instance.Namespace,
			Reason:      reason,
		})
	}

	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	r.log.Infof("Successfully process quota for instance %s, reason: %s, isConsume: %t", instance.UUID, reason, isConsume)
	return nil
}

func (r *InstanceUsecase) syncInsStatus(ctx context.Context, uuid uuid.UUID, status constant.PodStatus) error {
	r.log.Infof("Syncing instance status: %s -> %s", uuid, status)

	ins, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		r.log.Errorf("Failed to get instance details: %v", err)
		return err
	}

	if ins.Status == status {
		return nil
	}

	return r.updateInstanceStatus(ctx, ins, status)
}

func (r *InstanceUsecase) syncInsEventStatus(ctx context.Context, uuid uuid.UUID, eventStatus constant.CustomPodEventStatus) error {
	r.log.Infof("Syncing instance event status: %s -> %s", uuid, eventStatus)

	ins, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		r.log.Errorf("Failed to get instance details: %v", err)
		return err
	}

	if ins.EventStatus == eventStatus {
		return nil
	}

	ins.IsSynced = true
	ins.EventStatus = eventStatus

	return r.upsert(ctx, ins)
}

func (r *InstanceUsecase) snapshotJobCallback(ctx context.Context, snapshot manager.SnapshotVO) error {
	ins, err := r.repo.Detail(ctx, snapshot.InstanceUUID)
	if err != nil {
		return err
	}

	repository, err := r.repository.Detail(ctx, snapshot.RepositoryUUID)
	if err != nil {
		return err
	}
	image := &Image{
		Name:          snapshot.Artifact,
		Category:      ins.Edges.Image.Category,
		RegistryID:    repository.RegistryID,
		RepositoryID:  repository.ID,
		Artifact:      snapshot.Artifact,
		Type:          TenantImage,
		Arch:          ins.Edges.Image.Arch,
		TrainEnabled:  ins.Edges.Image.TrainEnabled,
		Size:          0,
		Creator:       ins.Creator,
		WorkspaceName: ins.WorkspaceName,
		Namespace:     ins.Namespace,
		LabelIDs: kit.MapFunc(
			ins.Edges.Image.Edges.Labels,
			func(label *Label) int64 { return label.ID },
		),
	}
	imageUUID := r.image.GenerateUUID(image)
	exist, err := r.image.Exist(ctx, imageUUID)
	if err != nil {
		return err
	}
	if !exist {
		_, err = r.image.CreateImage(ctx, image)
		if err != nil {
			return err
		}
	}
	err = r.image.SyncTenantImageDetail(ctx, imageUUID)
	if err != nil {
		return err
	}

	return nil
}

func (r *InstanceUsecase) apply(ctx context.Context, uuid uuid.UUID) error {
	ins, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}

	return r.novaNotebook.Apply(ctx, ins.Values)
}

func (r *InstanceUsecase) SSHInfo(ctx context.Context, uuid uuid.UUID) (*manager.SSHInfo, error) {
	sshInfo := &manager.SSHInfo{}
	ins, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return sshInfo, err
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, ins.Namespace); err != nil {
		return sshInfo, r.handleError.ErrPermissionDenied(ctx, err)
	}

	return r.novaNotebook.SSHInfo(ctx, ins.Name, ins.Namespace)
}

func (r *InstanceUsecase) ExtraTCPSvcInfo(ctx context.Context, uuid uuid.UUID) ([]*rpc.SvcInfo, error) {
	ins, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, err
	}
	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, ins.Namespace); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}

	return r.novaNotebook.ExtraTCPSvcInfo(ctx, ins.Name, ins.Namespace)
}

func (r *InstanceUsecase) Start(ctx context.Context, uuid uuid.UUID) error {
	r.log.Infof("Starting instance %s", uuid)

	instance, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		r.log.Errorf("Failed to get instance details: %v", err)
		return r.handleError.ErrInternal(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, instance.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	if !slices.Contains([]constant.PodStatus{constant.PodStatusInit, constant.PodStatusStopped}, constant.PodStatus(instance.Status)) {
		return r.handleError.ErrInvalidInput(ctx, fmt.Errorf("instance status is %s, cannot start", instance.Status))
	}

	err = r.apply(ctx, uuid)
	if err != nil {
		r.log.Errorf("Failed to apply instance: %v", err)
		return r.handleError.ErrInternal(ctx, err)
	}

	r.log.Infof("Successfully started instance %s", uuid)
	return nil
}

func (r *InstanceUsecase) Stop(ctx context.Context, uuid uuid.UUID) (err error) {
	// 判断是否sysadmin发起，是则发送审计日志
	if tr, ok := transport.FromServerContext(ctx); ok {
		if identity := tr.RequestHeader().Get("X-Identity"); identity == "sysadmin" {
			defer func() {
				operatorDetail := fmt.Sprintf(`{"instance":"%s"}`, uuid.String())
				if err == nil {
					_ = r.auditLogSender.SendAuditLog(ctx, "停止实例", "nova", operatorDetail, true)
					return
				}
				_ = r.auditLogSender.SendAuditLog(ctx, "停止实例", "nova", operatorDetail, false)
			}()
		}
	}

	ins, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, ins.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	ins.Status = constant.PodStatusStopped
	err = r.upsert(ctx, ins)
	if err != nil {
		return err
	}

	return r.novaNotebook.Delete(ctx, ins.Values)
}

// 重载实例
func (r *InstanceUsecase) Reload(ctx context.Context, uuid uuid.UUID) error {
	ins, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}

	if ins.Status != constant.PodStatusRunning && ins.Status != constant.PodStatusPending {
		return r.handleError.ErrInvalidInput(ctx, fmt.Errorf("can not reload instance when status is %s", ins.Status))
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, ins.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}
	return r.novaNotebook.Reload(ctx, ins.Name, namespace)
}

func (r *InstanceUsecase) Suspend(ctx context.Context, uuid uuid.UUID) error {
	instance, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, instance.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	if instance.EventStatus == constant.CustomPodEventStatusSuspended {
		return nil
	}

	if instance.Status != constant.PodStatusRunning {
		return r.handleError.ErrInvalidInput(ctx, fmt.Errorf("instance status is %s, cannot suspend", instance.Status))
	}

	instance.EventStatus = constant.CustomPodEventStatusSuspended
	err = r.upsert(ctx, instance)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return nil
}

func (r *InstanceUsecase) Recover(ctx context.Context, uuid uuid.UUID) error {
	instance, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, instance.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	if instance.EventStatus != constant.CustomPodEventStatusSuspended {
		return r.handleError.ErrInvalidInput(ctx, fmt.Errorf("instance status is %s, cannot recover", instance.Status))
	}
	instance.EventStatus = constant.CustomPodEventStatusRecovered
	err = r.upsert(ctx, instance)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

// 资源利用率不足的时候会回收
func (r *InstanceUsecase) StopByName(ctx context.Context, vo InstanceStopByNameVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, vo.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	ins, err := r.repo.FindByName(ctx, vo.Namespace, vo.Name)
	if err != nil {
		return err
	}

	if vo.Reason == StopReasonRecycle {
		_, _ = r.statusCondition.Create(ctx, &StatusCondition{
			OwnerType:          string(constant.TaskTypeInstance),
			OwnerUUID:          ins.UUID.String(),
			Status:             "SystemOperation",
			StatusText:         "系统操作",
			LastTransitionTime: time.Now(),
			Message:            fmt.Sprintf("%s %s %s", constant.TaskTypeInstance, ins.Name, StopReasonRecycleText),
		})
	}

	return r.novaNotebook.Delete(ctx, ins.Values)
}

func (r *InstanceUsecase) StopWithSnapshot(ctx context.Context, snapshot *InstanceSnapshot) error {
	if err := kit.Validate(snapshot); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	return r.Snapshot(ctx, snapshot, true)
}

func (r *InstanceUsecase) Snapshot(ctx context.Context, param *InstanceSnapshot, deleteNovaNotebook bool) error {
	// 添加超时
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	if err := kit.Validate(param); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	r.log.Infof("Creating snapshot for instance %s, artifact: %s", param.UUID, param.Artifact)

	ins, err := r.repo.Detail(ctx, param.UUID)
	if err != nil {
		r.log.Errorf("Failed to get instance details: %v", err)
		return err
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, ins.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	if ins.Status != constant.PodStatusRunning {
		return r.handleError.ErrInvalidInput(ctx, fmt.Errorf("instance status is %s, cannot snapshot", ins.Status))
	}

	if ins.EventStatus == constant.CustomPodEventStatusSnapshotting {
		return nil
	}

	repository, err := r.repository.Detail(ctx, param.RepositoryUUID)
	if err != nil {
		r.log.Errorf("Failed to get repository details: %v", err)
		return err
	}

	if repository.Type != TenantImage {
		return ErrRepositoryTypeMismatch
	}

	parsedURL, err := url.Parse(repository.Edges.Registry.Domain)
	if err != nil {
		r.log.Errorf("Failed to parse registry domain: %v", err)
		return err
	}

	if !strings.HasPrefix(param.Artifact, fmt.Sprintf("%s/%s", parsedURL.Host, repository.Name)) {
		return ErrArtifactMismatch
	}

	username, password, err := repository.GetAccount()
	if err != nil {
		r.log.Errorf("Failed to get repository account: %v", err)
		return err
	}

	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}

	snapshot := &manager.SnapshotVO{
		Name:               ins.Name,
		Namespace:          namespace,
		OCIUsername:        username,
		OCIPassword:        base64.StdEncoding.EncodeToString([]byte(password)),
		Artifact:           param.Artifact,
		InstanceUUID:       param.UUID,
		RepositoryUUID:     param.RepositoryUUID,
		DeleteNovaNotebook: deleteNovaNotebook,
		ProjectName:        ins.Namespace,
		InsecureSkipVerify: repository.Edges.Registry.InsecureSkipVerify,
	}

	err = r.novaNotebook.Snapshot(ctx, snapshot)
	if err != nil {
		r.log.Errorf("Failed to create snapshot: %v", err)
		return err
	}

	ins.EventStatus = constant.CustomPodEventStatusSnapshotting
	if err = r.upsert(ctx, ins); err != nil {
		r.log.Errorf("Failed to update instance event status: %v", err)
		return err
	}

	r.log.Infof("Successfully initiated snapshot for instance %s", param.UUID)
	return nil
}

func (r *InstanceUsecase) Delete(ctx context.Context, uuid uuid.UUID) (err error) {
	// 判断是否sysadmin发起，是则发送审计日志
	if tr, ok := transport.FromServerContext(ctx); ok {
		if identity := tr.RequestHeader().Get("X-Identity"); identity == "sysadmin" {
			defer func() {
				operatorDetail := fmt.Sprintf(`{"instance":"%s"}`, uuid.String())
				if err == nil {
					_ = r.auditLogSender.SendAuditLog(ctx, "删除实例", "nova", operatorDetail, true)
					return
				}
				_ = r.auditLogSender.SendAuditLog(ctx, "删除实例", "nova", operatorDetail, false)
			}()
		}
	}

	ins, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, ins.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	if ins.Status != constant.PodStatusStopped && ins.Status != constant.PodStatusInit {
		return r.handleError.ErrInvalidInput(ctx, errors.New("instance status is not stopped or init"))
	}

	if err = r.processQuota(ctx, ins, QuotaOccupyReasonReclaimInstance, false); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	if err := r.deleteIns(ctx, uuid); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return r.novaNotebook.Delete(ctx, ins.Values)
}

func (r *InstanceUsecase) deleteIns(ctx context.Context, uuid uuid.UUID) error {
	_, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}

	err = r.repo.Delete(ctx, uuid)
	if err != nil {
		return err
	}

	return nil
}

func (r *InstanceUsecase) ChangeGpuLimit(ctx context.Context, vo ChangeInstanceGpuLimitVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	instance, err := r.repo.Detail(ctx, vo.UUID)
	if err != nil {
		return err
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, instance.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	if instance.Status != constant.PodStatusRunning {
		return r.handleError.ErrInvalidInput(ctx, fmt.Errorf("instance status is %s, cannot change gpu limit", instance.Status))
	}

	novanotebook := &taskv1.NovaNotebook{}
	err = json.Unmarshal([]byte(instance.Values), novanotebook)
	if err != nil {
		return err
	}

	resourceGpuMem := v1.ResourceName(os.Getenv("ResourceGpuMem"))
	if resourceGpuMem == "" {
		resourceGpuMem = ResourceGpuMem
	}
	resourceGpuCores := v1.ResourceName(os.Getenv("ResourceGpuCores"))
	if resourceGpuCores == "" {
		resourceGpuCores = ResourceGpuCores
	}

	gpuMemory := vo.GpuMemory
	gpuCores := vo.GpuCores
	mem := *resource.NewQuantity(gpuMemory, resource.BinarySI)
	cores := *resource.NewQuantity(gpuCores, resource.BinarySI)
	novanotebook.Spec.Requests[resourceGpuMem] = mem
	novanotebook.Spec.Requests[resourceGpuCores] = cores

	novanotebook.Spec.Limits[resourceGpuMem] = mem
	novanotebook.Spec.Limits[resourceGpuCores] = cores
	// 如果手动设置了gpu 算力显存，则清空规格
	novanotebook.Spec.GpuFlavor = ""

	newValues, err := json.Marshal(novanotebook)
	if err != nil {
		return err
	}
	instance.Values = string(newValues)

	client, err := r.rpc.VgpuTaskClient()
	if err != nil {
		return err
	}
	_, err = client.UpdateResources(ctx, &vgpuV1.UpdateResourcesRequest{
		Namespace: novanotebook.Spec.ProjectName,
		PodName:   fmt.Sprintf("%s-0", instance.Name),
		CtrName:   instance.Name,
		Cores:     uint32(gpuCores),
		Mem:       uint32(gpuMemory),
	})
	if err != nil {
		return err
	}

	return r.upsert(ctx, instance)
}

func (r *InstanceUsecase) Tensorboard(ctx context.Context, tensorboardVO TensorboardVO) error {
	if err := kit.Validate(tensorboardVO); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	instanceUUIDs := kit.MapFunc(tensorboardVO.UUIDs, func(s string) uuid.UUID {
		return uuid.MustParse(s)
	})

	instances, err := r.repo.List(ctx, &ListInstanceParams{
		UUIDs: instanceUUIDs,
	}, nil)
	if err != nil {
		return err
	}
	if len(instances) == 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("instance not found"))
	}

	dataStorage, err := r.storage.GetTensorboardStorage(ctx)
	if err != nil {
		return err
	}

	nameAndNamespaces := make([]NameAndNamespace, len(instances))
	for i, instance := range instances {
		nameAndNamespaces[i] = NameAndNamespace{
			Name:      instance.Name,
			Namespace: instance.Namespace,
		}
	}
	values, err := buildTensorboardValues(nameAndNamespaces, tensorboardVO, dataStorage)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return r.tensorboard.Apply(ctx, string(values))
}

func (r *InstanceUsecase) ListPodsDetail(ctx context.Context, uuid uuid.UUID) ([]manager.PodDetail, error) {
	ins, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, ins.Namespace); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}

	details, err := r.pod.ListPods(ctx, ins.Name, ins.Namespace)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return details, nil
}

func (r *InstanceUsecase) CheckFlavorsAvailable(ctx context.Context, params CheckFlavorsAvailableParams) (map[string]*pb.CheckFlavorsAvailableDetail, error) {
	return r.project.CheckFlavorsAvailable(ctx, params)
}

func (r *InstanceUsecase) DetailByName(ctx context.Context, name string) (*Instance, error) {
	return r.repo.DetailByName(ctx, name)
}

func (r *InstanceUsecase) GetStatusStatistics(ctx context.Context, params *StatusCountParams) ([]*StatusCount, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.GetStatusStatistics(ctx, params)
}

func (r *InstanceUsecase) BatchStatusStatistics(ctx context.Context, params *BatchStatusStatisticsParams) ([]*BatchStatusStatisticsRepo, error) {
	return r.repo.BatchStatusStatistics(ctx, params)
}

func (r *InstanceUsecase) handleNamespaceParams(
	ctx context.Context,
	params *ListInstanceParams,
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
func (r *InstanceUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.DetailWithEdges(ctx, uuid)
	if err != nil {
		return false
	}
	return detail.IsDeleted
}

func (r *InstanceUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *InstanceUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	for _, uid := range uuids {
		detail, err := r.repo.Detail(ctx, uid)
		if err != nil {
			return err
		}
		if err := r.processQuota(ctx, detail, QuotaOccupyReasonRecoverInstance, true); err != nil {
			return err
		}
		if err := r.repo.RecoverBatch(ctx, []uuid.UUID{uid}); err != nil {
			return err
		}
	}
	return nil
}

func (r *InstanceUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListInstanceParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *Instance) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */
