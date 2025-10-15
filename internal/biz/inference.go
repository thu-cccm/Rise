package biz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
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

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	"github.com/mohae/deepcopy"
	v1 "k8s.io/api/core/v1"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

const (
	OpenWebUIModeSelf    = "self"
	OpenWebUIModeProject = "project"

	AuthScopeUser          = "user"
	AuthScopeProject       = "project"
	AuthScopeWorkspace     = "workspace"
	AuthScopeWorkspaceUser = "workspaceUser"

	AuthorizeAddType = "add"
	AuthorizeDelType = "del"
)

type CreateInferenceTaskVO struct {
	Replicas int64  `validate:"required,gt=0"`
	TaskName string `validate:"required,alias_name"`

	Creator       string `validate:"required"`
	WorkspaceName string `validate:"required"`
	ProjectName   string `validate:"required"`

	FlavorUUID     uuid.UUID `validate:"required"`
	ImageUUID      uuid.UUID `validate:"required"`
	ModelUUID      uuid.UUID `validate:"required"`
	StorageUUIDs   []string  `validate:"dive,required,uuid"`
	CustomStorages []CustomStorage

	MaxUnavailable    int64 `validate:"min=0,max=100"`
	ShmConfigEnabled  bool
	ShmConfigDevice   v1.StorageMedium `json:"device,omitempty" validate:"omitempty,oneof=Memory HugePages HugePages-"`
	ShmConfigSize     string           `json:"size,omitempty" validate:"omitempty,size"`
	WorkingDir        string           `validate:"omitempty,abspath"`
	IDEDomain         string           `validate:"required,domain"`
	RunAsUser         *wrappers.Int64Value
	RunAsGroup        *wrappers.Int64Value
	Args              []string
	Tags              []*KeyValue
	Envs              []*KeyValue
	ExtraHTTPServices []ExtraHTTPService
	ExtraTCPServices  []TCPService

	OpenWebUIEnabled   bool
	OpenWebUIMode      string
	OpenWebUIEnvs      []*KeyValue
	AuthScope          string
	AuthWorkspaceUsers []*WorkspaceUser

	// AutoScaler
	AutoScaler *taskv1.AutoScaler
}

type WorkspaceUser struct {
	WorkspaceName string
	UserNames     []string
}

type InferenceUpgradeVO struct {
	UUID uuid.UUID `validate:"required"`

	CreateInferenceTaskVO `validate:"-"`
}

type ListSupportedEnvsReq struct {
	InferenceEngine string
}

type ListInferenceParams struct {
	/* RecycleParams Required */
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
	/* RecycleParams Required */

	Name          *wrappers.StringValue
	Creator       *wrappers.StringValue
	WorkspaceName *wrappers.StringValue
	Namespace     *wrappers.StringValue `validate:"required_if=WithMonitorings true"`

	Status *wrappers.StringValue

	WithMonitorings *wrappers.BoolValue

	NamespaceList []string
}

type DeleteInferenceVersionVO struct {
	InferenceUUID uuid.UUID `validate:"required"`
	Version       int64     `validate:"gte=0"`
}

type ModifyModelAuthorizationVO struct {
	UUID               uuid.UUID `validate:"required"`
	AuthWorkspaceUsers []*WorkspaceUser
}

type GetStartParamsReq struct {
	InferEngineType string `validate:"required"`
}

type GetStartParamsResp struct {
	Args []string
}

type Inference struct {
	ID   int64
	UUID uuid.UUID

	TaskName      string
	Name          string
	Creator       string
	WorkspaceName string
	Namespace     string

	CurrentInferenceVersionID int64

	IsDeleted bool
	Status    constant.PodStatus

	CreatedAt time.Time
	UpdatedAt time.Time

	Edges InferenceEdges

	// non db fields

	CPUUtil    string
	MemUtil    string
	GpuUtil    string
	GpuMemUtil string

	Values             string
	FlavorID           int64
	FlavorUUID         uuid.UUID
	ImageID            int64
	ImageUUID          uuid.UUID
	ModelID            int64
	ModelUUID          uuid.UUID
	StorageIDs         []int64
	AuthScope          string
	AuthWorkspaceUsers []*WorkspaceUser
}

func (i *Inference) StatusText() string {
	return constant.PodStatus(i.Status).Text()
}

func (i *Inference) AuthScopeType() string {
	if i.AuthScope == AuthScopeUser || i.AuthScope == AuthScopeWorkspaceUser {
		return "workspaceUser"
	}
	if i.AuthScope == AuthScopeProject {
		return "project"
	}
	if i.AuthScope == AuthScopeWorkspace {
		return "workspace"
	}
	return ""
}

func (i *Inference) AuthScopeName() []string {
	if i.AuthScope == AuthScopeUser {
		return []string{fmt.Sprintf("%s:%s", i.WorkspaceName, i.Creator)}
	}
	if i.AuthScope == AuthScopeProject {
		return []string{i.Namespace}
	}
	if i.AuthScope == AuthScopeWorkspace {
		return []string{i.WorkspaceName}
	}
	if i.AuthScope == AuthScopeWorkspaceUser {
		return kit.MapFunc(i.AuthWorkspaceUsers, func(user *WorkspaceUser) string {
			return fmt.Sprintf("%s:%s", user.WorkspaceName, strings.Join(user.UserNames, ","))
		})
	}
	return []string{}
}

type InferenceEdges struct {
	Flavor                  *Flavor
	Image                   *Image
	DataStorages            []*DataStorage
	CurrentInferenceVersion *InferenceVersion
	StatusConditions        []*StatusCondition
	InferenceVersions       []*InferenceVersion
}

type InferenceRepo interface {
	Create(ctx context.Context, inference *Inference) error
	Update(ctx context.Context, inference *Inference) error
	Upgrade(ctx context.Context, inference *Inference) error
	Rollback(ctx context.Context, inference *Inference, version int64) error
	Detail(ctx context.Context, uuid uuid.UUID) (*Inference, error)
	Total(ctx context.Context, params *ListInferenceParams) (int, error)
	List(ctx context.Context, params *ListInferenceParams, page *kit.PageRequest) ([]*Inference, error)
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Delete(ctx context.Context, uuid uuid.UUID) error
	DeleteVersion(ctx context.Context, inferenceID, version int64) error
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
	DetailByName(ctx context.Context, name string) (*Inference, error)
	FindByName(ctx context.Context, namespace, name string) (*Inference, error)
	ExistByNamespaceAndTaskName(ctx context.Context, namespace, taskName string) (bool, error)
	ExistByNamespaceAndModel(ctx context.Context, namespace string, modelUUID uuid.UUID) (bool, error)
	GetStatusStatistics(ctx context.Context, params *StatusCountParams) ([]*StatusCount, error)
	BatchStatusStatistics(ctx context.Context, params *BatchStatusStatisticsParams) ([]*BatchStatusStatisticsRepo, error)
}

// InferenceUsecase 定义推理业务的用例接口
type InferenceUsecase struct {
	repo InferenceRepo

	log         *log.Helper
	handleError *cerrors.HandleError

	flavor          *FlavorUsecase
	image           *ImageUsecase
	model           *ModelUsecase
	project         *ProjectUsecase
	quota           *QuotaUsecase
	storage         *DataStorageUsecase
	statusCondition *StatusConditionUsecase

	novaInference    *manager.NovaInferenceManager
	pod              *manager.PodManager
	engineArgsBuider *InferenceEngineArgsBuiderManager

	eventMsgSender rpc.IEventMessageSender

	rpc rpc.IRpcClient
}

func NewInferenceUsecase(
	repo InferenceRepo,

	logger log.Logger,

	flavor *FlavorUsecase,
	image *ImageUsecase,
	model *ModelUsecase,
	project *ProjectUsecase,
	quota *QuotaUsecase,
	storage *DataStorageUsecase,
	statusCondition *StatusConditionUsecase,

	novaInference *manager.NovaInferenceManager,
	pod *manager.PodManager,
	engineArgsBuider *InferenceEngineArgsBuiderManager,

	eventMsgSender rpc.IEventMessageSender,
	rpc rpc.IRpcClient,
) *InferenceUsecase {
	return &InferenceUsecase{
		repo: repo,

		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),

		flavor:          flavor,
		image:           image,
		model:           model,
		project:         project,
		quota:           quota,
		storage:         storage,
		statusCondition: statusCondition,

		novaInference:    novaInference,
		pod:              pod,
		engineArgsBuider: engineArgsBuider,

		eventMsgSender: eventMsgSender,
		rpc:            rpc,
	}
}

func (r *InferenceUsecase) Create(ctx context.Context, vo *CreateInferenceTaskVO) (*Inference, error) {
	if err := kit.Validate(vo); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, vo.ProjectName); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}

	uuid := kit.GeneratorUUID()
	inference := &Inference{
		UUID: uuid,
		Name: fmt.Sprintf("infer-%s", uuid.String()),
	}

	inference, err := r.buildInference(ctx, vo, inference)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.create(ctx, inference)
}

func (r *InferenceUsecase) getInferEngineAndArgs(image *Image, model *Model) *InferEngineAndArgs {
	label := GetLabelCategory(CategoryInferenceEngine, image.Edges.Labels)
	categoryValue := "custom"
	if label != nil {
		categoryValue = label.Name
	}
	for _, item := range model.InferEngineAndArgsList {
		if strings.EqualFold(item.InferEngineType, categoryValue) {
			if item.ImageUUID != uuid.Nil && item.ImageUUID != image.UUID {
				continue
			}
			return &item
		}
	}

	return nil
}

func (r *InferenceUsecase) checkModelDeployedChangeEnabled(vo *CreateInferenceTaskVO, inferEngineAndArgs *InferEngineAndArgs, model *Model) error {
	if model.DeployedChangeEnabled {
		return nil
	}

	if inferEngineAndArgs.ImageUUID != uuid.Nil && vo.ImageUUID != inferEngineAndArgs.ImageUUID {
		return errors.New("image is changed")
	}

	if len(vo.Envs) > 0 && !slices.EqualFunc(vo.Envs, model.Envs, func(a, b *KeyValue) bool { return *a == *b }) {
		return errors.New("environments is changed")
	}
	if len(vo.Envs) == 0 {
		vo.Envs = model.Envs
	}

	if len(vo.Args) > 0 && !slices.EqualFunc(vo.Args, inferEngineAndArgs.Args, func(a, b string) bool { return a == b }) {
		return errors.New("args is changed")
	}
	if len(vo.Args) == 0 {
		vo.Args = inferEngineAndArgs.Args
	}

	return nil
}

func (r *InferenceUsecase) buildInference(ctx context.Context, vo *CreateInferenceTaskVO, inference *Inference) (*Inference, error) {
	if err := kit.Validate(vo); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	flavor, err := r.flavor.Detail(ctx, vo.FlavorUUID)
	if err != nil {
		return nil, err
	}

	image, err := r.image.Detail(ctx, vo.ImageUUID)
	if err != nil {
		return nil, err
	}

	if len(image.Arch) > 0 && !slices.Contains(image.Arch, flavor.Arch) {
		return nil, errors.New("architecture of flavor and image is not match")
	}

	model, err := r.model.Get(ctx, vo.ModelUUID)
	if err != nil {
		return nil, err
	}

	inferEngineAndArgs := r.getInferEngineAndArgs(image, model)
	if inferEngineAndArgs == nil {
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("infer engine args is not match with image"))
	}
	if err = r.checkModelDeployedChangeEnabled(vo, inferEngineAndArgs, model); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	var storages []*DataStorage

	modelStorage, err := r.storage.GetModelStorage(ctx)
	if err != nil {
		return nil, err
	}
	storages = append(storages, modelStorage)

	if len(vo.StorageUUIDs) > 0 {
		storageUUIDs := kit.MapFunc(vo.StorageUUIDs, func(s string) uuid.UUID {
			return uuid.MustParse(s)
		})
		publicStorages, err := r.storage.List(ctx, &ListDataStorageParams{UUIDs: storageUUIDs}, nil)
		if err != nil {
			return nil, err
		}
		storages = append(storages, publicStorages...)
	}

	var openWebUIStorage *DataStorage
	if vo.OpenWebUIEnabled {
		openWebUIStorage, err = r.storage.GetOpenWebUIStorage(ctx)
		if err != nil {
			return nil, err
		}
	}

	//处理存储的单位
	storages = r.storage.FormatSizeMi(storages...)
	storageIDs := kit.MapFunc(storages, func(s *DataStorage) int64 { return s.ID })

	inference.TaskName = vo.TaskName
	inference.WorkspaceName = vo.WorkspaceName
	inference.Namespace = vo.ProjectName
	inference.Creator = vo.Creator
	inference.Status = constant.PodStatusInit
	inference.FlavorID = flavor.ID
	inference.FlavorUUID = flavor.UUID
	inference.ImageID = image.ID
	inference.ImageUUID = image.UUID
	inference.ModelID = model.ID
	inference.ModelUUID = model.UUID
	inference.AuthScope = vo.AuthScope
	inference.AuthWorkspaceUsers = vo.AuthWorkspaceUsers
	inference.StorageIDs = storageIDs

	values, err := r.buildInferenceValues(ctx, vo, inference, flavor, image, model, storages, openWebUIStorage)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	inference.Values = string(values)

	return inference, nil
}

func (r *InferenceUsecase) create(ctx context.Context, inference *Inference) (*Inference, error) {
	exist, err := r.repo.Exist(ctx, inference.UUID)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if exist {
		return nil, r.handleError.ErrAlreadyExists(ctx, nil)
	}

	err = r.processQuota(ctx, inference, QuotaOccupyReasonCreateInference, true)
	if err != nil {
		return nil, r.handleError.ErrQuotaNotEnough(ctx, err)
	}

	if err := r.upsert(ctx, inference); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	_, _ = r.statusCondition.Create(ctx, &StatusCondition{
		OwnerType:          string(constant.TaskTypeInference),
		OwnerUUID:          inference.UUID.String(),
		Status:             string(inference.Status),
		StatusText:         inference.StatusText(),
		LastTransitionTime: time.Now(),
		Message:            fmt.Sprintf("%s %s is %s", constant.TaskTypeInference, inference.Name, inference.Status),
	})

	if err := r.apply(ctx, inference.UUID); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Detail(ctx, inference.UUID)
}

func (r *InferenceUsecase) upsert(ctx context.Context, inference *Inference) error {
	if inference.ID > 0 {
		return r.repo.Update(ctx, inference)
	}

	return r.repo.Create(ctx, inference)
}

func (r *InferenceUsecase) SyncStatus(ctx context.Context) error {
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}
	r.novaInference.WatchResourceStatus(ctx, namespace, r.syncStatus)
	return nil
}

func (r *InferenceUsecase) syncStatus(ctx context.Context, uuid uuid.UUID, status constant.PodStatus) error {
	r.log.Infof("Syncing inference status: %s -> %s", uuid, status)

	inference, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		r.log.Errorf("Failed to get inference details: %v", err)
		return err
	}

	if inference.Status == status {
		return nil
	}

	return r.updateInferenceStatus(ctx, inference, status)
}

func (r *InferenceUsecase) updateInferenceStatus(ctx context.Context, inference *Inference, status constant.PodStatus) error {
	oldStatus := inference.Status
	inference.Status = status

	if err := r.upsert(ctx, inference); err != nil {
		return err
	}

	if inference.Status == constant.PodStatusStopped {
		_ = r.processAuthScope(ctx, inference, AuthorizeDelType)
	}
	if slices.Contains(
		[]constant.PodStatus{constant.PodStatusInit, constant.PodStatusPending, constant.PodStatusStarting},
		constant.PodStatus(oldStatus),
	) &&
		inference.Status == constant.PodStatusRunning {
		_ = r.processAuthScope(ctx, inference, AuthorizeAddType)
	}

	condition, _ := r.statusCondition.Create(ctx, &StatusCondition{
		OwnerType:          string(constant.TaskTypeInference),
		OwnerUUID:          inference.UUID.String(),
		Status:             string(status),
		StatusText:         inference.StatusText(),
		LastTransitionTime: time.Now(),
		Message:            fmt.Sprintf("%s %s is %s", constant.TaskTypeInference, inference.Name, status),
	})

	if status == constant.PodStatusFailed || status == constant.PodStatusUnknown {
		r.eventMsgSender.ToastError(ctx, inference.Creator, fmt.Sprintf("推理服务%s", inference.StatusText()),
			fmt.Sprintf("推理服务名称: %s %s", inference.TaskName, inference.Name), "")
	} else if oldStatus != status {
		r.eventMsgSender.ToastSuccess(ctx, inference.Creator, fmt.Sprintf("推理服务%s", inference.StatusText()),
			fmt.Sprintf("推理服务名称: %s %s", inference.TaskName, inference.Name), "")
	}

	_ = r.sendInferenceStatusMessage(ctx, inference, condition)
	return nil
}

func (r *InferenceUsecase) sendInferenceStatusMessage(ctx context.Context, infer *Inference, condition *StatusCondition) error {
	// 创建包含推理服务基本信息的结构
	inferenceInfo := map[string]interface{}{
		"uuid":          infer.UUID.String(),
		"name":          infer.Name,
		"status":        infer.Status,
		"taskName":      infer.TaskName,
		"creator":       infer.Creator,
		"workspaceName": infer.WorkspaceName,
		"namespace":     infer.Namespace,
		"statusText":    infer.StatusText(),
		"condition":     condition,
		"ownerType":     constant.TaskTypeInference,
		"ownerUUID":     infer.UUID.String(),
	}

	msgBytes, err := json.Marshal(inferenceInfo)
	if err != nil {
		r.log.Errorf("Failed to marshal inference status message: %v", err)
		return err
	}

	kit.GetWebSocket().BroadcastToAllNodes(kit.WebSocketMessage{
		Type: kit.StatusMessageType,
		Payload: kit.Payload{
			Title:   infer.TaskName,
			Message: string(msgBytes),
			Status:  string(infer.Status),
		},
		ReceiveScope: kit.ReceiveScopeNamespace,
		ReceiverName: infer.Namespace,
		Timestamp:    time.Now(),
	})

	return nil
}

func (r *InferenceUsecase) processAuthScope(ctx context.Context, inference *Inference, modifyType string) error {
	client, err := r.rpc.ApiKeyClient()
	if err != nil {
		return err
	}
	modelName := buildModelName(inference.Namespace, inference.TaskName)
	scope := inference.AuthScopeName()
	scopeType := inference.AuthScopeType()
	_, err = client.ModifyApiKeyModels(ctx, &auc.ModifyApiKeyReq{
		Models:     modelName,
		Scope:      scope,
		ScopeType:  scopeType,
		ModifyType: modifyType,
	})
	if err != nil {
		r.log.Errorf("Failed to %s auth scope for inference %s: %v", modifyType, inference.UUID, err)
		return r.handleError.ErrInternal(ctx, err)
	}
	r.log.Infof("Successfully %s auth scope for inference %s", modifyType, inference.UUID)
	return nil
}

func (r *InferenceUsecase) Total(ctx context.Context, params *ListInferenceParams) (int, error) {
	if err := kit.Validate(params); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}
	// 处理命名空间参数
	if err := r.handleNamespaceParams(ctx, params); err != nil {
		return 0, err
	}

	// 如果workspaceName为公共空间，则不应该有推理服务
	if params.WorkspaceName != nil && params.WorkspaceName.Value == PublicNamespace {
		return 0, nil
	}
	if len(params.NamespaceList) > 0 {
		namespaceList := make([]string, 0, len(params.NamespaceList))
		for _, namespace := range params.NamespaceList {
			if namespace != PublicNamespace {
				namespaceList = append(namespaceList, namespace)
			}
		}
		params.NamespaceList = namespaceList
	}

	return r.repo.Total(ctx, params)
}

func (r *InferenceUsecase) List(ctx context.Context, params *ListInferenceParams, page *kit.PageRequest) ([]*Inference, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 处理命名空间参数
	if err := r.handleNamespaceParams(ctx, params); err != nil {
		return nil, err
	}

	// 如果workspaceName为公共空间，则不应该有推理服务
	if params.WorkspaceName != nil && params.WorkspaceName.Value == PublicNamespace {
		return nil, nil
	}
	if len(params.NamespaceList) > 0 {
		namespaceList := make([]string, 0, len(params.NamespaceList))
		for _, namespace := range params.NamespaceList {
			if namespace != PublicNamespace {
				namespaceList = append(namespaceList, namespace)
			}
		}
		params.NamespaceList = namespaceList
	}

	return r.repo.List(ctx, params, page)
}

func (r *InferenceUsecase) Delete(ctx context.Context, uuid uuid.UUID) error {
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, detail.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	if detail.Status != constant.PodStatusStopped && detail.Status != constant.PodStatusInit {
		return r.handleError.ErrInvalidInput(ctx, errors.New("inference status is not stopped or init"))
	}

	if err = r.processQuota(ctx, detail, QuotaOccupyReasonReclaimInference, false); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	if err = r.repo.Delete(ctx, uuid); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return r.novaInference.Delete(ctx, detail.Values)
}

func (r *InferenceUsecase) DeleteVersion(ctx context.Context, vo DeleteInferenceVersionVO) error {
	detail, err := r.repo.Detail(ctx, vo.InferenceUUID)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, detail.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	if detail.Edges.CurrentInferenceVersion.Version == vo.Version {
		return r.handleError.ErrInvalidInput(ctx, errors.New("current version cannot be deleted"))
	}
	if detail.Edges.CurrentInferenceVersion.Version < vo.Version {
		return r.handleError.ErrInvalidInput(ctx, errors.New("non exist version"))
	}

	return r.repo.DeleteVersion(ctx, detail.ID, vo.Version)
}

func (r *InferenceUsecase) Detail(ctx context.Context, uuid uuid.UUID) (*Inference, error) {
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

func (r *InferenceUsecase) Start(ctx context.Context, uuid uuid.UUID) error {
	inference, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, inference.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	if !slices.Contains([]constant.PodStatus{constant.PodStatusInit, constant.PodStatusStopped}, constant.PodStatus(inference.Status)) {
		return r.handleError.ErrInvalidInput(ctx, fmt.Errorf("inference status is %s, cannot start", inference.Status))
	}

	if err = r.apply(ctx, uuid); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return nil
}

func (r *InferenceUsecase) Stop(ctx context.Context, uuid uuid.UUID) error {
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, detail.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	detail.Status = constant.PodStatusStopped
	if err = r.upsert(ctx, detail); err != nil {
		return err
	}

	return r.novaInference.Delete(ctx, detail.Values)
}

func (r *InferenceUsecase) apply(ctx context.Context, uuid uuid.UUID) error {
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}

	return r.novaInference.Apply(ctx, detail.Values)
}

func (r *InferenceUsecase) ListPodsDetail(ctx context.Context, uuid uuid.UUID) ([]manager.PodDetail, error) {
	inference, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, inference.Namespace); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}

	details, err := r.pod.ListPods(ctx, inference.Name, inference.Namespace)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return details, nil
}

func (r *InferenceUsecase) ExtraTCPSvcInfo(ctx context.Context, uuid uuid.UUID) ([]*rpc.SvcInfo, error) {
	ins, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, err
	}
	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, ins.Namespace); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}

	return r.novaInference.ExtraTCPSvcInfo(ctx, ins.Name, ins.Namespace)
}

func (r *InferenceUsecase) Scale(ctx context.Context, uuid uuid.UUID, replicas int64) error {
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, detail.Namespace); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}

	if detail.IsDeleted {
		return r.handleError.ErrInvalidInput(ctx, errors.New("inference is deleted"))
	}

	oldInference := deepcopy.Copy(detail).(*Inference)

	values, err := updateInferenceValues(detail.Values, updateInferenceValuesVO{
		Replicas: &replicas,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	detail.Values = values

	if r.needReleaseQuota(oldInference, detail) {
		if err = r.processQuota(ctx, oldInference, QuotaOccupyReasonRollbackInference, false); err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
		if err = r.processQuota(ctx, detail, QuotaOccupyReasonRollbackInference, true); err != nil {
			return r.handleError.ErrQuotaNotEnough(ctx, err)
		}
	}

	if err = r.upsert(ctx, detail); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return r.apply(ctx, uuid)
}

func (r *InferenceUsecase) Upgrade(ctx context.Context, vo *InferenceUpgradeVO) (*Inference, error) {
	if err := kit.Validate(vo); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	detail, err := r.repo.Detail(ctx, vo.UUID)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, detail.Namespace); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}

	if detail.IsDeleted {
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("inference is deleted"))
	}

	if detail.Status != constant.PodStatusRunning && detail.Status != constant.PodStatusStopped {
		return nil, r.handleError.ErrInvalidInput(ctx, fmt.Errorf("inference status is %s, cannot upgrade", detail.Status))
	}

	vo.TaskName = detail.TaskName
	vo.Creator = detail.Creator
	vo.WorkspaceName = detail.WorkspaceName
	vo.ProjectName = detail.Namespace

	if err = kit.Validate(vo.CreateInferenceTaskVO); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	oldInference := deepcopy.Copy(detail).(*Inference)

	inference, err := r.buildInference(ctx, &vo.CreateInferenceTaskVO, detail)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	if r.needReleaseQuota(oldInference, inference) {
		if err = r.processQuota(ctx, oldInference, QuotaOccupyReasonUpgradeInference, false); err != nil {
			return nil, r.handleError.ErrInternal(ctx, err)
		}
		if err = r.processQuota(ctx, inference, QuotaOccupyReasonUpgradeInference, true); err != nil {
			return nil, r.handleError.ErrQuotaNotEnough(ctx, err)
		}
	}

	if err = r.repo.Upgrade(ctx, inference); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	if err = r.apply(ctx, inference.UUID); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Detail(ctx, inference.UUID)
}

func (r *InferenceUsecase) needReleaseQuota(oldInference *Inference, newInference *Inference) bool {
	if oldInference.FlavorUUID != newInference.FlavorUUID {
		return true
	}

	oldNovainference := &taskv1.NovaInference{}
	err := json.Unmarshal([]byte(oldInference.Values), oldNovainference)
	if err != nil {
		return false
	}

	newNovainference := &taskv1.NovaInference{}
	err = json.Unmarshal([]byte(newInference.Values), newNovainference)
	if err != nil {
		return false
	}

	if r.getMaxReplicas(oldNovainference) != r.getMaxReplicas(newNovainference) {
		return true
	}

	return false
}

func (r *InferenceUsecase) Rollback(ctx context.Context, uuid uuid.UUID, version int64) (*Inference, error) {
	curInference, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	// 校验ProjectName
	if err := resperms.CheckUserProject(ctx, curInference.Namespace); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}

	if curInference.IsDeleted {
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("inference is deleted"))
	}

	if curInference.Edges.CurrentInferenceVersion.Version <= version {
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("version cannot large or equal than current version"))
	}

	if curInference.Status != constant.PodStatusRunning && curInference.Status != constant.PodStatusStopped {
		return nil, r.handleError.ErrInvalidInput(ctx, fmt.Errorf("inference status is %s, cannot rollback", curInference.Status))
	}

	if err = r.repo.Rollback(ctx, curInference, version); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	targetInference, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	if r.needReleaseQuota(curInference, targetInference) {
		if err = r.processQuota(ctx, curInference, QuotaOccupyReasonRollbackInference, false); err != nil {
			return nil, r.handleError.ErrInternal(ctx, err)
		}
		if err = r.processQuota(ctx, targetInference, QuotaOccupyReasonRollbackInference, true); err != nil {
			return nil, r.handleError.ErrQuotaNotEnough(ctx, err)
		}
	}

	if err = r.apply(ctx, targetInference.UUID); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Detail(ctx, targetInference.UUID)
}

func (r *InferenceUsecase) DetailByName(ctx context.Context, name string) (*Inference, error) {
	return r.repo.DetailByName(ctx, name)
}

func (r *InferenceUsecase) OpenWebUI(ctx context.Context, uuid uuid.UUID) ([]*rpc.SvcInfo, error) {
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, err
	}
	novainference := &taskv1.NovaInference{}
	err = json.Unmarshal([]byte(detail.Values), novainference)
	if err != nil {
		return nil, err
	}
	name := detail.Name
	if novainference.Spec.OpenWebUI.Mode == OpenWebUIModeProject {
		name = detail.Namespace
	}

	infos, err := r.novaInference.SvcInfo(ctx, fmt.Sprintf("%s-webui", name), detail.Namespace)
	if err != nil {
		return nil, err
	}

	return infos, nil
}

func (r *InferenceUsecase) GetStartParams(ctx context.Context, req *GetStartParamsReq) (*GetStartParamsResp, error) {
	if err := kit.Validate(req); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	args := make([]string, 0)
	switch req.InferEngineType {
	case InferenceEngineVLLM:
		for param, value := range vllmPromptStartParams {
			args = append(args, param)
			if _, isBool := value.(bool); !isBool {
				args = append(args, fmt.Sprintf("%v", value))
			}
		}
	case InferenceEngineSGLang:
		for param, value := range sglangPromptStartParams {
			args = append(args, param)
			if _, isBool := value.(bool); !isBool {
				args = append(args, fmt.Sprintf("%v", value))
			}
		}
	}
	return &GetStartParamsResp{
		Args: args,
	}, nil
}

func (r *InferenceUsecase) handleNamespaceParams(
	ctx context.Context,
	params *ListInferenceParams,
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

func (r *InferenceUsecase) StopByName(ctx context.Context, vo InstanceStopByNameVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	infer, err := r.repo.FindByName(ctx, vo.Namespace, vo.Name)
	if err != nil {
		return err
	}

	if infer.Status != constant.PodStatusStopped {
		if vo.Reason == StopReasonRecycle {
			_, _ = r.statusCondition.Create(ctx, &StatusCondition{
				OwnerType:          string(constant.TaskTypeInference),
				OwnerUUID:          infer.UUID.String(),
				Status:             "SystemOperation",
				StatusText:         "系统操作",
				LastTransitionTime: time.Now(),
				Message:            fmt.Sprintf("%s %s %s", constant.TaskTypeInference, infer.Name, StopReasonRecycleText),
			})
		}
		infer.Status = constant.PodStatusStopped
		if err := r.upsert(ctx, infer); err != nil {
			return err
		}
	}

	return r.novaInference.Delete(ctx, infer.Values)
}

func (r *InferenceUsecase) ExistByNamespaceAndModel(ctx context.Context, namespace string, modelUUID uuid.UUID) (bool, error) {
	return r.repo.ExistByNamespaceAndModel(ctx, namespace, modelUUID)
}

func (r *InferenceUsecase) ExistByNamespaceAndTaskName(ctx context.Context, namespace, taskName string) (bool, error) {
	return r.repo.ExistByNamespaceAndTaskName(ctx, namespace, taskName)
}

func (r *InferenceUsecase) getMaxReplicas(novainference *taskv1.NovaInference) int64 {
	maxReplicas := novainference.Spec.Replicas
	autoScaler := novainference.Spec.AutoScaler
	if autoScaler != nil && autoScaler.Enabled {
		if autoScaler.HPA != nil {
			if int64(autoScaler.HPA.MaxReplicas) > maxReplicas {
				maxReplicas = int64(autoScaler.HPA.MaxReplicas)
			}
		}
		if autoScaler.CronScale != nil {
			for _, item := range autoScaler.CronScale.Items {
				if item.TargetReplicas > maxReplicas {
					maxReplicas = item.TargetReplicas
				}
			}
		}
	}
	return maxReplicas
}

func (r *InferenceUsecase) processQuota(ctx context.Context, inference *Inference, reason string, isConsume bool) error {
	flavor, err := r.flavor.Detail(ctx, inference.FlavorUUID)
	if err != nil {
		return err
	}
	novainference := &taskv1.NovaInference{}
	err = json.Unmarshal([]byte(inference.Values), novainference)
	if err != nil {
		return err
	}
	basis := &QuotaDeductionBasis{
		Replica:       r.getMaxReplicas(novainference),
		Type:          flavor.Type,
		Vcpus:         flavor.Vcpus,
		RAM:           flavor.RAM,
		GpuFlavorInfo: flavor.GpuFlavorInfo,
	}

	if isConsume {
		err = r.quota.ConsumeQuota(ctx, &ConsumeQuotaParams{
			ObjectType:  ObjectTypeInference,
			ObjectUUID:  inference.UUID,
			Basis:       basis,
			ProjectName: inference.Namespace,
			Reason:      reason,
		})
	} else {
		err = r.quota.ReleaseQuota(ctx, &ReleaseQuotaParams{
			ObjectType:  ObjectTypeInference,
			ObjectUUID:  inference.UUID,
			Basis:       basis,
			ProjectName: inference.Namespace,
			Reason:      reason,
		})
	}

	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	r.log.Infof("Successfully process quota for inference %s, reason: %s, isConsume: %t", inference.UUID, reason, isConsume)
	return nil
}

func (r *InferenceUsecase) ModifyModelAuthorization(ctx context.Context, vo *ModifyModelAuthorizationVO) error {
	inference, err := r.repo.Detail(ctx, vo.UUID)
	if err != nil {
		return err
	}
	// 验证操作权限
	if err := r.validateOperatePermission(ctx, inference); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	client, err := r.rpc.ApiKeyClient()
	if err != nil {
		return err
	}

	modelName := buildModelName(inference.Namespace, inference.TaskName)
	scopeType := inference.AuthScopeType()
	newInference := &Inference{}
	if err := copier.Copy(newInference, inference); err != nil {
		return err
	}
	newInference.AuthWorkspaceUsers = vo.AuthWorkspaceUsers

	addAuthWorkspaceUsers, delAuthWorkspaceUsers := DiffWorkspaceUsers(inference.AuthWorkspaceUsers, newInference.AuthWorkspaceUsers)
	addAuthWorkspaceUsersScope := kit.MapFunc(addAuthWorkspaceUsers, func(user *WorkspaceUser) string {
		return fmt.Sprintf("%s:%s", user.WorkspaceName, strings.Join(user.UserNames, ","))
	})
	if len(addAuthWorkspaceUsersScope) > 0 {
		_, err = client.ModifyApiKeyModels(ctx, &auc.ModifyApiKeyReq{
			Models:     modelName,
			Scope:      addAuthWorkspaceUsersScope,
			ScopeType:  scopeType,
			ModifyType: AuthorizeAddType,
		})
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
	}

	delAuthWorkspaceUsersScope := kit.MapFunc(delAuthWorkspaceUsers, func(user *WorkspaceUser) string {
		return fmt.Sprintf("%s:%s", user.WorkspaceName, strings.Join(user.UserNames, ","))
	})
	if len(delAuthWorkspaceUsersScope) > 0 {
		_, err = client.ModifyApiKeyModels(ctx, &auc.ModifyApiKeyReq{
			Models:     modelName,
			Scope:      delAuthWorkspaceUsersScope,
			ScopeType:  scopeType,
			ModifyType: AuthorizeDelType,
		})
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
	}

	return r.repo.Update(ctx, newInference)
}

func (r *InferenceUsecase) validateOperatePermission(ctx context.Context, inference *Inference) error {
	return resperms.CheckUserProject(ctx, inference.Namespace)
}

func DiffWorkspaceUsers(oldUsers, newUsers []*WorkspaceUser) (added, deleted []*WorkspaceUser) {
	oldUserMap := make(map[string][]string)
	for _, wu := range oldUsers {
		oldUserMap[wu.WorkspaceName] = wu.UserNames
	}

	newUserMap := make(map[string][]string)
	for _, wu := range newUsers {
		newUserMap[wu.WorkspaceName] = wu.UserNames
	}

	for workspace, newUserNames := range newUserMap {
		oldUserNames, exists := oldUserMap[workspace]
		if !exists {
			added = append(added, &WorkspaceUser{
				WorkspaceName: workspace,
				UserNames:     newUserNames,
			})
			continue
		}

		addedUsers := diffUsers(newUserNames, oldUserNames)
		if len(addedUsers) > 0 {
			added = append(added, &WorkspaceUser{
				WorkspaceName: workspace,
				UserNames:     addedUsers,
			})
		}
	}

	for workspace, oldUserNames := range oldUserMap {
		newUserNames, exists := newUserMap[workspace]
		if !exists {
			deleted = append(deleted, &WorkspaceUser{
				WorkspaceName: workspace,
				UserNames:     oldUserNames,
			})
			continue
		}

		deletedUsers := diffUsers(oldUserNames, newUserNames)
		if len(deletedUsers) > 0 {
			deleted = append(deleted, &WorkspaceUser{
				WorkspaceName: workspace,
				UserNames:     deletedUsers,
			})
		}
	}

	return added, deleted
}

func diffUsers(a, b []string) []string {
	setB := make(map[string]struct{})
	for _, s := range b {
		setB[s] = struct{}{}
	}

	var result []string
	for _, s := range a {
		if _, exists := setB[s]; !exists {
			result = append(result, s)
		}
	}
	return result
}

func buildModelName(namespace, name string) string {
	return fmt.Sprintf("%s-%s", namespace, name)
}

func (r *InferenceUsecase) GetStatusStatistics(ctx context.Context, params *StatusCountParams) ([]*StatusCount, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.GetStatusStatistics(ctx, params)
}

func (r *InferenceUsecase) BatchStatusStatistics(ctx context.Context, params *BatchStatusStatisticsParams) ([]*BatchStatusStatisticsRepo, error) {
	return r.repo.BatchStatusStatistics(ctx, params)
}

/* Recycle Implementation */
func (r *InferenceUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return false
	}
	return detail.IsDeleted
}

func (r *InferenceUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *InferenceUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	for _, uid := range uuids {
		detail, err := r.repo.Detail(ctx, uid)
		if err != nil {
			return err
		}
		if err := r.processQuota(ctx, detail, QuotaOccupyReasonRecoverInference, true); err != nil {
			return err
		}
		if err := r.repo.RecoverBatch(ctx, []uuid.UUID{uid}); err != nil {
			return err
		}
	}
	return nil
}

func (r *InferenceUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListInferenceParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *Inference) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */

type CheckFlavorsAvailableParamsForModel struct {
	FlavorUUIDs []string `validate:"dive,required,uuid"`
	ProjectName string   `validate:"required"`
	ModelUUID   string   `validate:"uuid"`
}

func (r *InferenceUsecase) CheckFlavorsAvailable(ctx context.Context, params CheckFlavorsAvailableParamsForModel) (map[string]*pb.CheckFlavorsAvailableDetail, error) {
	model, err := r.model.Get(ctx, uuid.MustParse(params.ModelUUID))
	if err != nil {
		return nil, err
	}
	return r.project.CheckFlavorsAvailable(ctx, CheckFlavorsAvailableParams{
		FlavorUUIDs: params.FlavorUUIDs,
		ProjectName: params.ProjectName,
		RequiredResources: &RequiredResources{
			GPUMemory: minRAMForModel(model.Parameters, model.DataType),
		},
	})
}

func (r *InferenceUsecase) ListSupportedEnvs(ctx context.Context, params ListSupportedEnvsReq) ([]*pb.SupportedEnv, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	publicEnvs := []*pb.SupportedEnv{
		{Key: "MODEL_STARTUP_TIMEOUT_MINUTES", DefaultValue: "30", Description: "启动超时时间（分钟）"},
	}
	return publicEnvs, nil
}
