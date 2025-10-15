package biz

import (
	"context"
	"errors"
	"fmt"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/kit/middleware/auth"
	"nova/internal/kit/resperms"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	coreV1 "k8s.io/api/core/v1"
	"rise.io/novanotebook/api/v1alpha1"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

var InitDataStorageName = "aicp-init"

type DataStorage struct {
	ID               int64
	UUID             uuid.UUID
	Name             string
	AliasName        string
	Path             string
	Scope            taskv1.StorageEngineScope
	Mode             taskv1.StorageEngineMode
	StorageType      taskv1.StorageEngineType
	StorageEngineID  int64
	Creator          string
	WorkspaceName    string
	Namespace        string
	IsDeleted        bool
	IsEnabled        bool
	IsSystem         bool
	SubPath          string
	StorageClassName string
	AccessModes      []coreV1.PersistentVolumeAccessMode
	ReadOnly         bool
	RemotePath       string
	Size             string
	MatchLabels      []v1alpha1.Label
	Edges            DataStorageEdges
}

func (d DataStorage) SizeAddMi() string {
	return fmt.Sprintf("%sMi", d.Size)
}

type CreatDataStorageVo struct {
	Name              string                    `validate:"required,k8s_name_strict"`
	AliasName         string                    `validate:"required,alias_name"`
	Path              string                    `validate:"required,abspath"`
	Scope             taskv1.StorageEngineScope `validate:"required,oneof=public tenant"`
	Mode              taskv1.StorageEngineMode  `validate:"required,oneof=dynamic static"`
	StorageType       taskv1.StorageEngineType  `validate:"required,oneof=nfs juicefs local"`
	StorageEngineUUID uuid.UUID
	Creator           string `validate:"required"`
	WorkspaceName     string `validate:"required_if=Scope tenant"`
	Namespace         string `validate:"required_if=Scope tenant"`
	IsEnabled         bool
	SubPath           string
	StorageClassName  string
	AccessModes       []coreV1.PersistentVolumeAccessMode `validate:"required,min=1,dive,oneof=ReadWriteOnce ReadOnlyMany ReadWriteMany ReadWriteOncePod"`
	ReadOnly          bool
	RemotePath        string
	Size              string `validate:"required,size"`
	MatchLabels       []v1alpha1.Label
	IsSystem          bool
}

type DataStorageEdges struct {
	Instances         []*Instance
	StorageEngine     *StorageEngine
	TrainingJobs      []*TrainingJob
	InferenceVersions []*InferenceVersion
}

func (storage *DataStorage) ToCRD() taskv1.DataStorage {
	if storage == nil {
		return taskv1.DataStorage{}
	}

	var nfsConfig *taskv1.NfsConfiguration
	var juicefsConfig *taskv1.JuicefsConfiguration
	var localConfig *taskv1.LocalConfiguration

	// 仅在静态模式下配置存储引擎
	if storage.Mode == taskv1.StorageEngineModeStatic {
		if storage.Edges.StorageEngine != nil {
			switch storage.StorageType {
			case taskv1.StorageEngineTypeNFS:
				nfsConfig = &taskv1.NfsConfiguration{
					Server: storage.Edges.StorageEngine.RemoteServer,
					Path:   storage.RemotePath,
				}
			case taskv1.StorageEngineTypeJuicefs:
				juicefsConfig = &taskv1.JuicefsConfiguration{
					MetaURL: storage.Edges.StorageEngine.RemoteServer,
				}
			}
		}

		// 本地存储配置
		if storage.StorageType == taskv1.StorageEngineTypeLocal {
			localConfig = &taskv1.LocalConfiguration{
				MatchLabels: storage.MatchLabels,
				Path:        storage.RemotePath,
			}
		}
	}

	return taskv1.DataStorage{
		Name:                 storage.Name,
		Path:                 storage.Path,
		SubPath:              storage.SubPath,
		Scope:                storage.Scope,
		Mode:                 storage.Mode,
		StorageType:          storage.StorageType,
		StorageClassName:     storage.StorageClassName,
		AccessModes:          storage.AccessModes,
		ReadOnly:             storage.ReadOnly,
		Size:                 storage.Size,
		NfsConfiguration:     nfsConfig,
		JuicefsConfiguration: juicefsConfig,
		LocalConfiguration:   localConfig,
	}
}

type CustomStorage struct {
	StorageEngineUUID uuid.UUID `validate:"required"`
	Path              string    `validate:"required,abspath"`
}

type ListDataStorageParams struct {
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
	IsSystem      *wrappers.BoolValue
	NamespaceList []string
}

type ChangeDataStorageVO struct {
	UUID             uuid.UUID `validate:"required"`
	AliasName        string    `validate:"required,alias_name"`
	Path             string    `validate:"required,abspath"`
	IsEnabled        bool
	IsSystem         bool
	StorageClassName string
	AccessModes      []coreV1.PersistentVolumeAccessMode `validate:"required,min=1,dive,oneof=ReadWriteOnce ReadOnlyMany ReadWriteMany ReadWriteOncePod"`
	ReadOnly         bool
	RemotePath       string
	Size             string
	MatchLabels      []v1alpha1.Label
}

type ExistDataStorageParams struct {
	Name          string `validate:"required,k8s_name_strict"`
	WorkspaceName string `validate:"required_if=Scope tenant"`
	Namespace     string `validate:"required_if=Scope tenant"`
}

type DataStorageRepo interface {
	Create(ctx context.Context, dataStorage *DataStorage) error
	Update(ctx context.Context, dataStorage *DataStorage) error
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Detail(ctx context.Context, uuid uuid.UUID) (*DataStorage, error)
	DetailByNameWithStorageEngine(ctx context.Context, name string) (*DataStorage, error)
	Total(ctx context.Context, params *ListDataStorageParams) (int, error)
	List(ctx context.Context, params *ListDataStorageParams, page *kit.PageRequest) ([]*DataStorage, error)
	Delete(ctx context.Context, uuid uuid.UUID) error
	UpsertBatch(ctx context.Context, dataStorages []*DataStorage) error
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*DataStorage, error)
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
}

type DataStorageUsecase struct {
	repo          DataStorageRepo
	storageEngine *StorageEngineUsecase
	handleError   *cerrors.HandleError
	log           *log.Helper
}

func NewDataStorageUsecase(
	logger log.Logger,
	repo DataStorageRepo,
	storageEngine *StorageEngineUsecase,
) *DataStorageUsecase {
	return &DataStorageUsecase{
		repo:          repo,
		storageEngine: storageEngine,
		log:           kit.LogHelper(logger),
		handleError:   cerrors.NewHandleError(logger),
	}
}

func (r *DataStorageUsecase) GenerateUUID(name, workspaceName, namespace string) uuid.UUID {
	return kit.GeneratorUUID(name, workspaceName, namespace)
}

func (r *DataStorageUsecase) GetTensorboardStorage(ctx context.Context) (*DataStorage, error) {
	dataStorageUUID := r.GenerateUUID(DataStorageTensorboardName, "", "")
	dataStorage, err := r.repo.Detail(ctx, dataStorageUUID)
	if err != nil {
		return nil, err
	}

	return dataStorage, nil
}

func (r *DataStorageUsecase) GetOpenWebUIStorage(ctx context.Context) (*DataStorage, error) {
	dataStorageUUID := r.GenerateUUID(DataStorageOpenWebUIName, "", "")
	dataStorage, err := r.repo.Detail(ctx, dataStorageUUID)
	if err != nil {
		return nil, err
	}
	return dataStorage, nil
}

func (r *DataStorageUsecase) GetModelStorage(ctx context.Context) (*DataStorage, error) {
	dataStorageUUID := r.GenerateUUID(DataStorageModelName, "", "")
	dataStorage, err := r.repo.Detail(ctx, dataStorageUUID)
	if err != nil {
		return nil, err
	}
	return dataStorage, nil
}

func (r *DataStorageUsecase) Create(ctx context.Context, creatDataStorageVo *CreatDataStorageVo) (u *DataStorage, err error) {
	if err := kit.Validate(creatDataStorageVo); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 校验Namespace
	if creatDataStorageVo.Scope != Public {
		if err := resperms.CheckUserProject(ctx, creatDataStorageVo.Namespace); err != nil {
			return nil, r.handleError.ErrPermissionDenied(ctx, err)
		}
	}

	if creatDataStorageVo.Scope == taskv1.StorageEngineScopePublic {
		creatDataStorageVo.WorkspaceName = ""
		creatDataStorageVo.Namespace = ""
	}

	dataStorageUuid := r.GenerateUUID(creatDataStorageVo.Name, creatDataStorageVo.WorkspaceName, creatDataStorageVo.Namespace)
	exist, err := r.repo.Exist(ctx, dataStorageUuid)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if exist {
		return nil, r.handleError.ErrAlreadyExists(ctx, fmt.Errorf("name=%s", creatDataStorageVo.Name))
	}

	dataStorage := &DataStorage{
		Name:             creatDataStorageVo.Name,
		AliasName:        creatDataStorageVo.AliasName,
		Path:             creatDataStorageVo.Path,
		Scope:            creatDataStorageVo.Scope,
		Mode:             creatDataStorageVo.Mode,
		StorageType:      creatDataStorageVo.StorageType,
		Creator:          creatDataStorageVo.Creator,
		WorkspaceName:    creatDataStorageVo.WorkspaceName,
		Namespace:        creatDataStorageVo.Namespace,
		IsDeleted:        false,
		IsEnabled:        creatDataStorageVo.IsEnabled,
		IsSystem:         creatDataStorageVo.IsSystem,
		SubPath:          creatDataStorageVo.SubPath,
		StorageClassName: creatDataStorageVo.StorageClassName,
		AccessModes:      creatDataStorageVo.AccessModes,
		ReadOnly:         creatDataStorageVo.ReadOnly,
		RemotePath:       creatDataStorageVo.RemotePath,
		Size:             creatDataStorageVo.Size,
		MatchLabels:      creatDataStorageVo.MatchLabels,
	}
	dataStorage.UUID = dataStorageUuid
	dataStorage.IsDeleted = false

	// 检查dataStorage和storageEngine是否匹配
	if creatDataStorageVo.StorageEngineUUID != uuid.Nil {
		storageEngine, err := r.storageEngine.Detail(ctx, creatDataStorageVo.StorageEngineUUID)
		if err != nil {
			return nil, r.handleError.ErrInternal(ctx, err)
		}
		if creatDataStorageVo.Scope != storageEngine.Scope {
			return nil, r.handleError.ErrInvalidInput(ctx, errors.New("storage engine scope not match"))
		}
		if creatDataStorageVo.StorageType != storageEngine.StorageType {
			return nil, r.handleError.ErrInvalidInput(ctx, errors.New("storage engine storage type not match"))
		}
		if creatDataStorageVo.WorkspaceName != storageEngine.WorkspaceName {
			return nil, r.handleError.ErrInvalidInput(ctx, errors.New("storage engine workspaceName not match"))
		}
		if creatDataStorageVo.Namespace != storageEngine.Namespace {
			return nil, r.handleError.ErrInvalidInput(ctx, errors.New("storage engine namespace not match"))
		}
		dataStorage.StorageEngineID = storageEngine.ID
	}

	readOnly, err := getReadOnly(creatDataStorageVo.AccessModes)
	if err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	dataStorage.ReadOnly = readOnly

	if err = r.upsert(ctx, dataStorage); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Detail(ctx, dataStorage.UUID)
}

func (r *DataStorageUsecase) Enabled(ctx context.Context, uuid uuid.UUID) error {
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

func (r *DataStorageUsecase) Disabled(ctx context.Context, uuid uuid.UUID) error {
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

func (r *DataStorageUsecase) Change(ctx context.Context, vo ChangeDataStorageVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	detail, err := r.repo.Detail(ctx, vo.UUID)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, detail); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	if len(detail.Edges.Instances)+len(detail.Edges.TrainingJobs) > 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("data storage has related instances or trainingjobs"))
	}

	readOnly, err := getReadOnly(vo.AccessModes)
	if err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	detail.AliasName = vo.AliasName
	detail.Path = vo.Path
	detail.IsEnabled = vo.IsEnabled
	detail.IsSystem = vo.IsSystem
	detail.StorageClassName = vo.StorageClassName
	detail.AccessModes = vo.AccessModes
	detail.ReadOnly = readOnly
	detail.RemotePath = vo.RemotePath
	detail.Size = vo.Size
	detail.MatchLabels = vo.MatchLabels
	return r.repo.Update(ctx, detail)
}

func (r *DataStorageUsecase) DeleteDataStorage(ctx context.Context, uuid uuid.UUID) error {
	dataStorage, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	// 验证操作权限
	if err := r.validateOperatePermission(ctx, dataStorage); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	// 要求没有关联的instances和trainingJobs
	if len(dataStorage.Edges.Instances)+len(dataStorage.Edges.TrainingJobs) > 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("data storage has related instances or trainingjobs"))
	}

	return r.repo.Delete(ctx, uuid)
}

func (r *DataStorageUsecase) Detail(ctx context.Context, uuid uuid.UUID) (u *DataStorage, err error) {
	return r.repo.Detail(ctx, uuid)
}

func (r *DataStorageUsecase) DetailByNameWithStorageEngine(ctx context.Context, name string) (*DataStorage, error) {
	detail, err := r.repo.DetailByNameWithStorageEngine(ctx, name)
	if err != nil {
		return nil, err
	}
	if err := r.validateOperatePermission(ctx, detail); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}
	return detail, nil
}

func (r *DataStorageUsecase) DetailWithStorageEngine(ctx context.Context, name string) (*DataStorage, error) {
	detail, err := r.repo.DetailByNameWithStorageEngine(ctx, name)
	if err != nil {
		return nil, err
	}
	return detail, nil
}

func (r *DataStorageUsecase) List(
	ctx context.Context,
	param *ListDataStorageParams,
	page *kit.PageRequest,
) (us []*DataStorage, err error) {
	if err := kit.Validate(param); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 处理命名空间参数
	if err := r.handleNamespaceParams(ctx, param); err != nil {
		return nil, err
	}

	return r.repo.List(ctx, param, page)
}

func (r *DataStorageUsecase) Total(ctx context.Context, param *ListDataStorageParams) (int, error) {
	if err := kit.Validate(param); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 处理命名空间参数
	if err := r.handleNamespaceParams(ctx, param); err != nil {
		return 0, err
	}

	return r.repo.Total(ctx, param)
}

// func (r *DataStorageUsecase) UpsertCustomStorages(
// 	ctx context.Context,
// 	customStorages []CustomStorage,
// 	creator,
// 	workspaceName,
// 	namespace,
// 	identityName string,
// ) ([]*DataStorage, error) {
// 	if len(customStorages) == 0 {
// 		return nil, nil
// 	}

// 	storageEngineUUIDs := kit.MapFunc(customStorages, func(customStorage CustomStorage) uuid.UUID {
// 		return customStorage.StorageEngineUUID
// 	})
// 	storageEngines, err := r.storageEngine.List(ctx, &ListStorageEngineParams{
// 		UUIDs: storageEngineUUIDs,
// 	}, nil)
// 	if err != nil {
// 		return nil, err
// 	}
// 	uuidToStorageEngine := make(map[string]*StorageEngine)
// 	for _, storageEngine := range storageEngines {
// 		uuidToStorageEngine[storageEngine.UUID.String()] = storageEngine
// 	}

// 	customDataStorages := make([]*DataStorage, len(customStorages))
// 	for i, customStorage := range customStorages {
// 		name := kit.GeneratorUUID(identityName, customStorage.Path).String()[:6]
// 		se, ok := uuidToStorageEngine[customStorage.StorageEngineUUID.String()]
// 		if !ok {
// 			return nil, fmt.Errorf("storage engine %s not found", customStorage.StorageEngineUUID)
// 		}
// 		customDataStorage := DataStorage{
// 			Name:              name,
// 			AliasName:         name,
// 			Path:              customStorage.Path,
// 			Scope:             taskv1.StorageEngineScopeTenant,
// 			Mode:              taskv1.StorageEngineModeStatic,
// 			StorageType:       se.StorageType,
// 			StorageEngineID:   se.ID,
// 			StorageEngineUUID: se.UUID,
// 			Creator:           creator,
// 			WorkspaceName:     workspaceName,
// 			Namespace:         namespace,
// 		}
// 		customDataStorage.UUID = r.GenerateUUID(customDataStorage.Name, customDataStorage.WorkspaceName, customDataStorage.Namespace)
// 		customDataStorages[i] = &customDataStorage
// 	}
// 	if err = r.repo.UpsertBatch(ctx, customDataStorages); err != nil {
// 		return nil, err
// 	}

// 	dataStorageUUIDs := kit.MapFunc(customDataStorages, func(customDataStorage *DataStorage) uuid.UUID {
// 		return customDataStorage.UUID
// 	})
// 	dataStorages, err := r.repo.List(ctx, &ListDataStorageParams{
// 		UUIDs: dataStorageUUIDs,
// 	}, nil)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return dataStorages, nil
// }

func (r *DataStorageUsecase) upsert(ctx context.Context, dataStorage *DataStorage) error {
	if dataStorage.ID > 0 {
		return r.repo.Update(ctx, dataStorage)
	}

	return r.repo.Create(ctx, dataStorage)
}

// TODO DELETE BEGIN

func (r *DataStorageUsecase) DeleteTenantDataStorage(ctx context.Context, uuid uuid.UUID) error {
	dataStorage, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	// 验证操作权限
	if err := r.validateOperatePermission(ctx, dataStorage); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	if dataStorage.Scope != taskv1.StorageEngineScopeTenant {
		return r.handleError.ErrInvalidInput(ctx, errors.New("data storage is not tenant scope"))
	}
	if len(dataStorage.Edges.Instances)+len(dataStorage.Edges.TrainingJobs) > 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("data storage has instances"))
	}

	return r.repo.Delete(ctx, uuid)
}

// TODO DELETE END

func (r *DataStorageUsecase) Exist(ctx context.Context, existDataStorageParams *ExistDataStorageParams) (bool, error) {
	if err := kit.Validate(existDataStorageParams); err != nil {
		return false, r.handleError.ErrInvalidInput(ctx, err)
	}

	exist, err := r.repo.Exist(ctx, r.GenerateUUID(existDataStorageParams.Name, existDataStorageParams.WorkspaceName, existDataStorageParams.Namespace))
	if err != nil {
		return false, r.handleError.ErrInternal(ctx, err)
	}
	return exist, nil
}

func (r *DataStorageUsecase) handleNamespaceParams(
	ctx context.Context,
	params *ListDataStorageParams,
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
func (r *DataStorageUsecase) validateOperatePermission(ctx context.Context, dataItem *DataStorage) error {
	switch dataItem.Scope {
	case Public:
		return resperms.IsAdminPermission(ctx)
	default:
		return resperms.CheckUserProject(ctx, dataItem.Namespace)
	}
}

/* Recycle Implementation */

func (r *DataStorageUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.DetailWithEdges(ctx, uuid)
	if err != nil {
		return false
	}
	if !detail.IsDeleted {
		return false
	}
	if len(detail.Edges.Instances)+len(detail.Edges.TrainingJobs) > 0 {
		return false
	}

	return true
}

func (r *DataStorageUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *DataStorageUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.repo.RecoverBatch(ctx, uuids)
}

func (r *DataStorageUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListDataStorageParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *DataStorage) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */

func getReadOnly(AccessModes []coreV1.PersistentVolumeAccessMode) (bool, error) {
	if len(AccessModes) == 0 {
		return false, fmt.Errorf("accessModes not found")
	}
	if len(AccessModes) == 1 && AccessModes[0] == coreV1.ReadOnlyMany {
		return true, nil
	}
	return false, nil
}

// size加上Mi单位
func (r *DataStorageUsecase) FormatSizeMi(storages ...*DataStorage) []*DataStorage {
	if len(storages) == 0 {
		return nil
	}

	result := make([]*DataStorage, len(storages))
	for i, storage := range storages {
		if storage != nil {
			newStorage := *storage
			newStorage.Size = storage.SizeAddMi()
			result[i] = &newStorage
		}
	}
	return result
}
