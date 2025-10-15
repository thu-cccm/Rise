package biz

import (
	"context"
	"errors"
	"fmt"
	"time"

	"nova/internal/biz/manager"
	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/kit/middleware/auth"
	"nova/internal/kit/resperms"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	coreV1 "k8s.io/api/core/v1"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

const (
	StorageEngineTensorboardName string = "tensorboard-logs"
	DataStorageTensorboardName   string = StorageEngineTensorboardName
	DataStorageTensorboardPath   string = "/tensorboard_logs"
	StorageEngineOpenWebUIName   string = "open-webui"
	DataStorageOpenWebUIName     string = StorageEngineOpenWebUIName
	DataStorageOpenWebUIPath     string = "/app/backend/data"
	StorageEngineModelName       string = "model"
	DataStorageModelName         string = StorageEngineModelName
	DataStorageModelPath         string = "/models"
)

type StorageEngine struct {
	ID               int64
	UUID             uuid.UUID
	Name             string                    `validate:"required,k8s_name_strict"`
	AliasName        string                    `validate:"required,alias_name"`
	Scope            taskv1.StorageEngineScope `validate:"required,oneof=public tenant"`
	StorageType      taskv1.StorageEngineType
	RemoteServer     string `validate:"required"`
	StorageClassName string `validate:"required"`
	Creator          string `validate:"required"`
	WorkspaceName    string `validate:"required_if=Scope tenant"`
	Namespace        string `validate:"required_if=Scope tenant"`
	IsDeleted        bool
	IsEnabled        bool
	Edges            StorageEngineEdges
}

type StorageEngineEdges struct {
	DataStorages []*DataStorage
}

type StorageEngineConfiguration struct {
	StorageClassName     string
	AccessModes          []coreV1.PersistentVolumeAccessMode `validate:"required,min=1,dive,oneof=ReadWriteOnce ReadOnlyMany ReadWriteMany ReadWriteOncePod"`
	ReadOnly             bool
	Size                 string `validate:"required,size"`
	NfsConfiguration     *taskv1.NfsConfiguration
	JuicefsConfiguration *taskv1.JuicefsConfiguration
	LocalConfiguration   *taskv1.LocalConfiguration
}

type ListStorageEngineParams struct {
	/* RecycleParams Required */
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
	/* RecycleParams Required */

	Name          *wrappers.StringValue
	Namespace     *wrappers.StringValue
	WorkspaceName *wrappers.StringValue
	Scope         *wrappers.StringValue `validate:"omitempty,oneof=public tenant"`
	StorageType   *wrappers.StringValue `validate:"omitempty,oneof=nfs juicefs local"`
	IsEnabled     *wrappers.BoolValue

	NamespaceList []string
}

type ChangeStorageEngineVO struct {
	UUID             uuid.UUID
	AliasName        string `validate:"required,alias_name"`
	StorageType      taskv1.StorageEngineType
	RemoteServer     string `validate:"required"`
	StorageClassName string `validate:"required"`
	IsEnabled        bool
}

type ExistStorageEngineParams struct {
	Name          string `validate:"required,k8s_name_strict"`
	WorkspaceName string `validate:"required_if=Scope tenant"`
	Namespace     string `validate:"required_if=Scope tenant"`
}

type StorageEngineRepo interface {
	Create(ctx context.Context, storageEngine *StorageEngine) error
	Update(ctx context.Context, storageEngine *StorageEngine) error
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Detail(ctx context.Context, uuid uuid.UUID) (*StorageEngine, error)
	Total(ctx context.Context, params *ListStorageEngineParams) (int, error)
	List(ctx context.Context, params *ListStorageEngineParams, page *kit.PageRequest) ([]*StorageEngine, error)
	Delete(ctx context.Context, uuid uuid.UUID) error
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*StorageEngine, error)
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
}

type StorageEngineUsecase struct {
	repo                StorageEngineRepo
	storageClassManager *manager.StorageClassManager
	handleError         *cerrors.HandleError
	log                 *log.Helper
}

func NewStorageEngineUsecase(
	logger log.Logger,
	repo StorageEngineRepo,
	storageClassManager *manager.StorageClassManager,
) *StorageEngineUsecase {
	return &StorageEngineUsecase{
		repo:                repo,
		storageClassManager: storageClassManager,
		log:                 kit.LogHelper(logger),
		handleError:         cerrors.NewHandleError(logger),
	}
}

func (r *StorageEngineUsecase) GenerateUUID(name, workspaceName, namespace string) uuid.UUID {
	return kit.GeneratorUUID(name, workspaceName, namespace)
}

func (r *StorageEngineUsecase) Create(ctx context.Context, storageEngine *StorageEngine) (u *StorageEngine, err error) {
	if err := kit.Validate(storageEngine); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 校验Namespace
	if storageEngine.Scope != Public {
		if err := resperms.CheckUserProject(ctx, storageEngine.Namespace); err != nil {
			return nil, r.handleError.ErrPermissionDenied(ctx, err)
		}
	}

	if storageEngine.Scope == taskv1.StorageEngineScopePublic {
		storageEngine.WorkspaceName = ""
		storageEngine.Namespace = ""
	}

	params := &ExistStorageEngineParams{
		Name:          storageEngine.Name,
		WorkspaceName: storageEngine.WorkspaceName,
		Namespace:     storageEngine.Namespace,
	}
	exist, err := r.Exist(ctx, params)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if exist {
		return nil, r.handleError.ErrAlreadyExists(ctx, fmt.Errorf("name=%s", storageEngine.Name))
	}

	storageEngine.UUID = r.GenerateUUID(storageEngine.Name, storageEngine.WorkspaceName, storageEngine.Namespace)
	storageEngine.IsDeleted = false

	if err = r.upsert(ctx, storageEngine); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Detail(ctx, storageEngine.UUID)
}

func (r *StorageEngineUsecase) Enabled(ctx context.Context, uuid uuid.UUID) error {
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil || detail.IsEnabled {
		return err
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, detail); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	detail.IsEnabled = true

	return r.repo.Update(ctx, detail)
}

func (r *StorageEngineUsecase) Disabled(ctx context.Context, uuid uuid.UUID) error {
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil || !detail.IsEnabled {
		return err
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, detail); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	detail.IsEnabled = false
	return r.repo.Update(ctx, detail)
}

func (r *StorageEngineUsecase) Change(ctx context.Context, vo ChangeStorageEngineVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	detail, err := r.repo.Detail(ctx, vo.UUID)
	if err != nil {
		return err
	}

	if len(detail.Edges.DataStorages) > 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("storage engine has instances"))
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, detail); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	detail.AliasName = vo.AliasName
	detail.StorageType = vo.StorageType
	detail.RemoteServer = vo.RemoteServer
	detail.StorageClassName = vo.StorageClassName
	detail.IsEnabled = vo.IsEnabled
	return r.repo.Update(ctx, detail)
}

func (r *StorageEngineUsecase) DeleteStorageEngine(ctx context.Context, uuid uuid.UUID) error {
	storageEngine, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if len(storageEngine.Edges.DataStorages) > 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("storage engine has instances"))
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, storageEngine); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	return r.repo.Delete(ctx, uuid)
}

func (r *StorageEngineUsecase) Detail(ctx context.Context, uuid uuid.UUID) (u *StorageEngine, err error) {
	return r.repo.Detail(ctx, uuid)
}

func (r *StorageEngineUsecase) List(
	ctx context.Context,
	param *ListStorageEngineParams,
	page *kit.PageRequest,
) (us []*StorageEngine, err error) {
	if err := kit.Validate(param); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 处理命名空间参数
	if err := r.handleNamespaceParams(ctx, param); err != nil {
		return nil, err
	}

	return r.repo.List(ctx, param, page)
}

func (r *StorageEngineUsecase) Total(ctx context.Context, param *ListStorageEngineParams) (int, error) {
	if err := kit.Validate(param); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 处理命名空间参数
	if err := r.handleNamespaceParams(ctx, param); err != nil {
		return 0, err
	}

	return r.repo.Total(ctx, param)
}

func (r *StorageEngineUsecase) upsert(ctx context.Context, storageEngine *StorageEngine) error {
	if storageEngine.ID > 0 {
		return r.repo.Update(ctx, storageEngine)
	}

	return r.repo.Create(ctx, storageEngine)
}

// TODO DELETE BEGIN

func (r *StorageEngineUsecase) DeleteTenantStorageEngine(ctx context.Context, uuid uuid.UUID) error {
	storageEngine, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if storageEngine.Scope != taskv1.StorageEngineScopeTenant {
		return r.handleError.ErrInvalidInput(ctx, errors.New("storage engine is not tenant scope"))
	}
	if len(storageEngine.Edges.DataStorages) > 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("storage engine has instances"))
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, storageEngine); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	return r.repo.Delete(ctx, uuid)
}

// TODO DELETE END

func (r *StorageEngineUsecase) Exist(ctx context.Context, params *ExistStorageEngineParams) (bool, error) {
	if err := kit.Validate(params); err != nil {
		return false, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Exist(ctx, r.GenerateUUID(params.Name, params.WorkspaceName, params.Namespace))
}

func (r *StorageEngineUsecase) handleNamespaceParams(
	ctx context.Context,
	params *ListStorageEngineParams,
) error {
	// 获取用户信息
	userInfo, err := auth.GetUserInfo(ctx)
	if err != nil {
		return r.handleError.ErrInternal(ctx, fmt.Errorf("获取用户信息失败: %w", err))
	}
	// 如果未指定命名空间，使用用户所有项目
	if params.Namespace == nil {
		params.NamespaceList = append(userInfo.Projects, "")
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

// 验证操作数据项的权限
func (r *StorageEngineUsecase) validateOperatePermission(ctx context.Context, dataItem *StorageEngine) error {
	switch dataItem.Scope {
	case Public:
		return resperms.IsAdminPermission(ctx)
	default:
		return resperms.CheckUserProject(ctx, dataItem.Namespace)
	}
}

/* Recycle Implementation */

func (r *StorageEngineUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.DetailWithEdges(ctx, uuid)
	if err != nil {
		return false
	}
	if !detail.IsDeleted {
		return false
	}
	if len(detail.Edges.DataStorages) > 0 {
		return false
	}

	return true
}

func (r *StorageEngineUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *StorageEngineUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.repo.RecoverBatch(ctx, uuids)
}

func (r *StorageEngineUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListStorageEngineParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *StorageEngine) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */

func (r *StorageEngineUsecase) StorageClassList(ctx context.Context) ([]manager.StorageClassDetail, error) {
	return r.storageClassManager.ListStorageClass(ctx)
}
