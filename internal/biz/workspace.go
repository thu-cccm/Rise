package biz

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/kit/middleware/auth"
	"nova/internal/kit/resperms"
	"nova/internal/rpc"

	aucv1 "nova/protos/auc/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/wrapperspb"
	corev1 "k8s.io/api/core/v1"
)

const (
	DefaultPreemptibleMode  = "off"
	ResourceTypeInstances   = "instances"
	ResourceTypeTrainingJob = "trainingJob"
	ResourceTypeInference   = "inference"
)

type VolcanoQueueWorkspace struct {
	ID             int64
	UUID           uuid.UUID
	VolcanoQueueID int64
	WorkspaceName  string
	CreatedAt      time.Time
}

type Summary struct {
	Instance    ResourceCount
	TrainingJob ResourceCount
	Inference   ResourceCount
}

type WorkspaceSummary struct {
	WorkspaceName string
	Summary
}

type ProjectSummary struct {
	ProjectName string
	Summary
}

type ResourceCount struct {
	Total   int64
	Running int64
	Pending int64
	Failed  int64
}

type CreateWorkspaceParams struct {
	WorkspaceName string `validate:"required"`
	AliasName     string `validate:"required"`
	Description   string
}

type CreateProjectParams struct {
	WorkspaceName string `validate:"required"`
	ProjectName   string `validate:"required"`
	AliasName     string `validate:"required"`
	Description   string
}

type DeleteWorkspaceParams struct {
	WorkspaceName string `validate:"required"`
	WorkspaceUUID string `validate:"required,uuid"`
}

type DeleteProjectParams struct {
	ProjectName string `validate:"required"`
	ProjectUUID string `validate:"required,uuid"`
}

type SetPreemptibleModeParams struct {
	WorkspaceName string `validate:"required"`
	ProjectName   string `validate:"required"`
	Mode          string `validate:"required"`
}

type ProjectSettings struct {
	PreemptibleMode string
}

type InitProjectQuotaParams struct {
	WorkspaceName string `validate:"required"`
	ProjectName   string `validate:"required"`
}

type WorkspaceUserRole struct {
	WorkspaceUUId string `validate:"required,uuid"`
	UserUUID      string `validate:"required,uuid"`
	RoleUUID      string `validate:"required,uuid"`
}

type AddWorkspaceUsersRequest struct {
	WorkspaceUUID string   `validate:"required,uuid"`
	RoleUUID      string   `validate:"required,uuid"`
	UserUUIDs     []string `validate:"required,dive,uuid"`
}

// uuid参数
type ConfigureWorkspaceProjectsUUIDParam struct {
	UserUUID              string
	WorkspaceProjectUUIDs []*WorkspaceProjectUUIDs
}

type WorkspaceProjectUUIDs struct {
	WorkspaceUUID string
	ProjectUUIDs  []string
}
type Overview struct {
	Summary *Summary `json:"Summary,omitempty"`
	Quota   *Quota   `json:"quota,omitempty"`
}

type WorkspaceOverview struct {
	WorkspaceSummarys []*WorkspaceSummary `json:"WorkspaceSummarys,omitempty"`
	Quotas            []*Quota            `json:"Quotas,omitempty"`
}

type ProjectOverview struct {
	ProjectSummarys []*ProjectSummary `json:"ProjectSummarys,omitempty"`
	Quotas          []*Quota          `json:"Quotas,omitempty"`
}

type ListWorkspaceParams struct {
	Name     *wrappers.StringValue
	UserName *wrappers.StringValue
}

type ResourceStatusCountParams struct {
	WorkspaceName *wrappers.StringValue `validate:"required"`
	ProjectName   *wrappers.StringValue
	Type          *wrappers.StringValue `validate:"required"`
}

type WorkspaceUsecase struct {
	instance     InstanceRepo
	inference    *InferenceUsecase
	trainingJob  *TrainingJobUsecase
	resourcePool *ResourcePoolUsecase
	quota        *QuotaUsecase
	card         *CardUsecase
	setting      *SettingUsecase
	handleError  *cerrors.HandleError
	rpc          rpc.IRpcClient
}

func NewWorkspaceUsecase(
	instance InstanceRepo,
	inference *InferenceUsecase,
	trainingJob *TrainingJobUsecase,
	resourcePool *ResourcePoolUsecase,
	quota *QuotaUsecase,
	card *CardUsecase,
	setting *SettingUsecase,
	rpc rpc.IRpcClient,
	logger log.Logger,
) *WorkspaceUsecase {
	return &WorkspaceUsecase{
		instance:     instance,
		inference:    inference,
		trainingJob:  trainingJob,
		resourcePool: resourcePool,
		quota:        quota,
		card:         card,
		setting:      setting,
		handleError:  cerrors.NewHandleError(logger),
		rpc:          rpc,
	}
}

func (r *WorkspaceUsecase) WorkspaceSummary(ctx context.Context, workspaceName string) (*Summary, error) {
	// 获取用户信息
	userInfo, err := auth.GetUserInfo(ctx)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, fmt.Errorf("获取用户信息失败: %w", err))
	}
	params := &StatusCountParams{
		WorkspaceName: &wrapperspb.StringValue{Value: workspaceName},
		Creator:       &wrapperspb.StringValue{Value: userInfo.Username},
	}
	return r.getSummary(ctx, params)
}

func (r *WorkspaceUsecase) ProjectSummary(ctx context.Context, projectName string) (*Summary, error) {
	// 获取用户信息
	userInfo, err := auth.GetUserInfo(ctx)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, fmt.Errorf("获取用户信息失败: %w", err))
	}
	params := &StatusCountParams{
		WorkspaceName: &wrapperspb.StringValue{Value: projectName},
		Creator:       &wrapperspb.StringValue{Value: userInfo.Username},
	}
	return r.getSummary(ctx, params)
}

// 根据工作空间名称获取汇总信息
func (r *WorkspaceUsecase) getSummary(ctx context.Context, params *StatusCountParams) (*Summary, error) {
	result := &Summary{}
	// 查询容器实例总数、运行中实例数
	instanceStatusCount, err := r.instance.GetStatusStatistics(ctx, params)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	for _, ins := range instanceStatusCount {
		if ins.Status == string(corev1.PodRunning) {
			result.Instance.Running = ins.Count
		}
		if ins.Status == string(corev1.PodPending) {
			result.Instance.Pending = ins.Count
		}
		result.Instance.Total += ins.Count
	}

	// 查询推理服务
	inferenceStatusCount, err := r.inference.GetStatusStatistics(ctx, params)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	for _, inf := range inferenceStatusCount {
		if inf.Status == string(corev1.PodRunning) {
			result.Inference.Running = inf.Count
		}
		if inf.Status == string(corev1.PodPending) {
			result.Inference.Pending = inf.Count
		}
		result.Inference.Total += inf.Count
	}

	// 查询训练任务
	trainingJobStatusCount, err := r.trainingJob.GetStatusStatistics(ctx, params)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	for _, tra := range trainingJobStatusCount {
		if tra.Status == string(corev1.PodRunning) {
			result.TrainingJob.Running = tra.Count
		}
		if tra.Status == string(corev1.PodPending) {
			result.TrainingJob.Pending = tra.Count
		}
		result.TrainingJob.Total += tra.Count
	}
	return result, nil
}

func (r *WorkspaceUsecase) GetWorkspaceGPUTypes(ctx context.Context, workspaceName WorkspaceName) ([]string, error) {
	if err := kit.Validate(workspaceName); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	return []string{}, nil
}

func (r *WorkspaceUsecase) CreateWorkspace(ctx context.Context, params CreateWorkspaceParams) (Uuid, error) {
	if err := kit.Validate(params); err != nil {
		return Uuid{}, r.handleError.ErrInvalidInput(ctx, err)
	}
	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return Uuid{}, r.handleError.ErrInternal(ctx, err)
	}

	exist, err := workspaceClient.ExistByName(ctx, &aucv1.WorkspaceName{
		Name: params.WorkspaceName,
	})
	if err != nil {
		return Uuid{}, r.handleError.ErrInternal(ctx, err)
	}
	if !exist.Ok {
		_, err := workspaceClient.Create(ctx, &aucv1.WorkspaceUpsertParams{
			Name:        params.WorkspaceName,
			AliasName:   params.AliasName,
			Description: params.Description,
		})
		if err != nil {
			return Uuid{}, r.handleError.ErrInternal(ctx, err)
		}
	}
	err = r.resourcePool.initWorkspaceResourcePool(ctx, WorkspaceName{WorkspaceName: params.WorkspaceName})
	if err != nil {
		return Uuid{}, r.handleError.ErrInternal(ctx, err)
	}
	err = r.quota.Create(ctx, CreateQuotaParams{
		OwnerType: OwnerTypeWorkspace,
		OwnerName: params.WorkspaceName,
	})
	if err != nil {
		return Uuid{}, r.handleError.ErrInternal(ctx, err)
	}
	ws, err := workspaceClient.DetailByName(ctx, &aucv1.WorkspaceName{
		Name: params.WorkspaceName,
	})
	if err != nil {
		return Uuid{}, r.handleError.ErrInternal(ctx, err)
	}
	return Uuid{Uuid: ws.Uuid}, nil
}

func (r *WorkspaceUsecase) DeleteWorkspace(ctx context.Context, uuid Uuid) error {
	if err := kit.Validate(uuid); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	workspace, err := workspaceClient.Detail(ctx, &aucv1.UUID{
		Uuid: uuid.Uuid,
	})
	if err != nil {
		return r.handleError.ErrNotFound(ctx, err)
	}
	pools, err := r.resourcePool.List(ctx, &ListResourcePoolParams{WorkspaceName: workspace.Name})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	for _, pool := range pools {
		if len(pool.Cards) > 0 {
			return r.handleError.ErrPermissionDenied(ctx, errors.New("workspace has cards"))
		}
	}
	_, err = workspaceClient.Delete(ctx, &aucv1.UUID{
		Uuid: workspace.Uuid,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	err = r.resourcePool.deleteWorkspaceResourcePool(ctx, WorkspaceName{WorkspaceName: workspace.Name})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	err = r.quota.Delete(ctx, Owner{
		OwnerType: OwnerTypeWorkspace,
		OwnerName: workspace.Name,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (r *WorkspaceUsecase) CreateProject(ctx context.Context, params CreateProjectParams) (Uuid, error) {
	if err := kit.Validate(params); err != nil {
		return Uuid{}, r.handleError.ErrInvalidInput(ctx, err)
	}
	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return Uuid{}, r.handleError.ErrInternal(ctx, err)
	}
	workspace, err := workspaceClient.DetailByName(ctx, &aucv1.WorkspaceName{
		Name: params.WorkspaceName,
	})
	if err != nil {
		return Uuid{}, r.handleError.ErrNotFound(ctx, err)
	}
	projectClient, err := r.rpc.ProjectClient()
	if err != nil {
		return Uuid{}, r.handleError.ErrInternal(ctx, err)
	}
	projectName := params.ProjectName
	exist, err := projectClient.ExistByName(ctx, &aucv1.Name{
		Name: projectName,
	})
	if err != nil {
		return Uuid{}, r.handleError.ErrInternal(ctx, err)
	}
	if exist.Ok {
		return Uuid{}, r.handleError.ErrAlreadyExists(ctx, fmt.Errorf("name=%s", projectName))
	}
	project, err := projectClient.Create(ctx, &aucv1.ProjectUpsertParams{
		Name:          projectName,
		AliasName:     params.AliasName,
		Description:   params.Description,
		WorkspaceUUID: workspace.Uuid,
	})
	if err != nil {
		return Uuid{}, r.handleError.ErrInternal(ctx, err)
	}

	err = r.InitProjectQuota(ctx, InitProjectQuotaParams{
		WorkspaceName: workspace.Name,
		ProjectName:   project.Name,
	})
	if err != nil {
		return Uuid{}, r.handleError.ErrInternal(ctx, err)
	}
	return Uuid{Uuid: project.Uuid}, nil
}

func (r *WorkspaceUsecase) InitProjectQuota(ctx context.Context, params InitProjectQuotaParams) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	workspaceQuota, err := r.quota.Detail(ctx, Owner{
		OwnerType: OwnerTypeWorkspace,
		OwnerName: params.WorkspaceName,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	err = r.quota.Create(ctx, CreateQuotaParams{
		OwnerType: OwnerTypeProject,
		OwnerName: params.ProjectName,
		ParentID:  workspaceQuota.ID,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (r *WorkspaceUsecase) DeleteProject(ctx context.Context, uuid Uuid) error {
	if err := kit.Validate(uuid); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	projectClient, err := r.rpc.ProjectClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	project, err := projectClient.Detail(ctx, &aucv1.UUID{
		Uuid: uuid.Uuid,
	})
	if err != nil {
		return r.handleError.ErrNotFound(ctx, err)
	}
	_, err = projectClient.Delete(ctx, &aucv1.UUID{
		Uuid: project.Uuid,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	err = r.quota.Delete(ctx, Owner{
		OwnerType: OwnerTypeProject,
		OwnerName: project.Name,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (r *WorkspaceUsecase) GetProjectSettings(ctx context.Context, projectName ProjectName) (*ProjectSettings, error) {
	if err := kit.Validate(projectName); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	settings, err := r.setting.List(ctx, Owner{
		OwnerType: OwnerTypeProject,
		OwnerName: projectName.ProjectName,
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	preemptibleMode := DefaultPreemptibleMode
	for _, setting := range settings {
		if setting.Key == SettingKeyPreemptionMode {
			preemptibleMode = setting.Value
		}
	}
	return &ProjectSettings{
		PreemptibleMode: preemptibleMode,
	}, nil
}

func (r *WorkspaceUsecase) IsEnablePreemptible(ctx context.Context, projectName ProjectName) (bool, error) {
	if err := kit.Validate(projectName); err != nil {
		return false, r.handleError.ErrInvalidInput(ctx, err)
	}
	setting, err := r.setting.DetailByOwnerKey(ctx, DetailByOwnerKeySettingParams{
		OwnerType: OwnerTypeProject,
		OwnerName: projectName.ProjectName,
		Key:       SettingKeyPreemptionMode,
	})
	if err != nil {
		return false, r.handleError.ErrInternal(ctx, err)
	}
	return setting.Value == "on", nil
}

func (r *WorkspaceUsecase) SetPreemptibleMode(ctx context.Context, params SetPreemptibleModeParams) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	projectClient, err := r.rpc.ProjectClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	_, err = projectClient.DetailByName(ctx, &aucv1.Name{
		Name: params.ProjectName,
	})
	if err != nil {
		return r.handleError.ErrNotFound(ctx, err)
	}
	_, err = r.setting.Create(ctx, CreateSettingParams{
		OwnerType: OwnerTypeProject,
		OwnerName: params.ProjectName,
		Key:       SettingKeyPreemptionMode,
		Value:     params.Mode,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

// v1.4 修复租户的资源池、配额、项目的配额不存在的情况
func (r *WorkspaceUsecase) FixWorkspaceResourcePoolAndQuota(ctx context.Context) error {
	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	workspaces, err := workspaceClient.Search(ctx, &aucv1.WorkspaceSearchReq{
		PageRequest: &aucv1.PageRequest{
			PageSize: 1000,
		},
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	for _, workspace := range workspaces.List {
		// 初始化资源池（方法内部做了幂等性判断）
		err = r.resourcePool.initWorkspaceResourcePool(ctx, WorkspaceName{WorkspaceName: workspace.Name})
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
		// 判断租户的配额是否存在，不存在的话进行创建
		_, err = r.quota.Detail(ctx, Owner{
			OwnerType: OwnerTypeWorkspace,
			OwnerName: workspace.Name,
		})
		if err != nil {
			err = r.quota.Create(ctx, CreateQuotaParams{
				OwnerType: OwnerTypeWorkspace,
				OwnerName: workspace.Name,
			})
			if err != nil {
				return r.handleError.ErrInternal(ctx, err)
			}
		}

		workspaceQuota, err := r.quota.Detail(ctx, Owner{
			OwnerType: OwnerTypeWorkspace,
			OwnerName: workspace.Name,
		})
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}

		// 判断租户的项目的配额是否存在，不存在的话进行创建
		for _, project := range workspace.Edges.Projects {
			_, err = r.quota.Detail(ctx, Owner{
				OwnerType: OwnerTypeProject,
				OwnerName: project.Name,
			})
			if err != nil {
				err = r.quota.Create(ctx, CreateQuotaParams{
					OwnerType: OwnerTypeProject,
					OwnerName: project.Name,
					ParentID:  workspaceQuota.ID,
				})
				if err != nil {
					return r.handleError.ErrInternal(ctx, err)
				}
			}
		}
	}
	return nil
}

func (r *WorkspaceUsecase) AddUser(ctx context.Context, params WorkspaceUserRole) error {
	return r.AddUsers(ctx, AddWorkspaceUsersRequest{
		WorkspaceUUID: params.WorkspaceUUId,
		RoleUUID:      params.RoleUUID,
		UserUUIDs:     []string{params.UserUUID},
	})
}

func (r *WorkspaceUsecase) AddUsers(ctx context.Context, params AddWorkspaceUsersRequest) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	_, err = workspaceClient.AddUsers(ctx, &aucv1.AddWorkspaceUsersRequest{
		WorkspaceUUID: params.WorkspaceUUID,
		RoleUUID:      params.RoleUUID,
		UserUUIDs:     params.UserUUIDs,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	workspace, err := workspaceClient.Detail(ctx, &aucv1.UUID{
		Uuid: params.WorkspaceUUID,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	authModelNames, err := r.getAuthModelNames(ctx, workspace.Name)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if len(authModelNames) > 0 {
		err = r.operateUserAndModel(ctx, "add", workspace.Name, params.UserUUIDs, authModelNames)
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
	}
	return nil
}

func (r *WorkspaceUsecase) RemoveUser(ctx context.Context, params WorkspaceUserRole) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	workspace, err := workspaceClient.Detail(ctx, &aucv1.UUID{
		Uuid: params.WorkspaceUUId,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	authModelNames, err := r.getAuthModelNames(ctx, workspace.Name)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if len(authModelNames) > 0 {
		err = r.operateUserAndModel(ctx, "del", workspace.Name, []string{params.UserUUID}, authModelNames)
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
	}

	_, err = workspaceClient.RemoveUser(ctx, &aucv1.WorkspaceUserRole{
		Uuid:     params.WorkspaceUUId,
		UserUUID: params.UserUUID,
		RoleUUID: params.RoleUUID,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (r *WorkspaceUsecase) getAuthModelNames(ctx context.Context, workspaceName string) ([]string, error) {
	inferences, err := r.inference.List(ctx, &ListInferenceParams{
		WorkspaceName: &wrapperspb.StringValue{Value: workspaceName},
	}, nil)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	modelNameSet := make(map[string]struct{})
	for _, inference := range inferences {
		if inference.AuthScope == "workspace" {
			modelName := buildModelName(inference.Namespace, inference.TaskName)
			modelNameSet[modelName] = struct{}{}
		}
	}

	modelNames := make([]string, 0, len(modelNameSet))
	for modelName := range modelNameSet {
		modelNames = append(modelNames, modelName)
	}
	return modelNames, nil
}

// operateType: add, del
func (r *WorkspaceUsecase) operateUserAndModel(ctx context.Context, operateType, workspaceName string, userUUIDs, modelNames []string) error {
	userID2UserName := make(map[string]string)
	userClient, err := r.rpc.UserClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	users, err := userClient.All(ctx, &aucv1.Empty{})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	for _, user := range users.List {
		userID2UserName[user.Uuid] = user.Username
	}

	apiKeyClient, err := r.rpc.ApiKeyClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	scope := make([]string, 0, len(userUUIDs))
	for _, userUUID := range userUUIDs {
		scope = append(scope, fmt.Sprintf("%s:%s", workspaceName, userID2UserName[userUUID]))
	}
	_, err = apiKeyClient.ModifyApiKeyModels(ctx, &aucv1.ModifyApiKeyReq{
		ScopeType:  "workspaceUser",
		Scope:      scope,
		Models:     strings.Join(modelNames, ","),
		ModifyType: operateType,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (r *WorkspaceUsecase) ConfigureUserWorkspaceProjects(ctx context.Context, params *ConfigureWorkspaceProjectsUUIDParam) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	// 获取client
	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 处理参数
	result := make([]*aucv1.WorkspaceProjectUUIDs, 0, len(params.WorkspaceProjectUUIDs))
	for _, s := range params.WorkspaceProjectUUIDs {
		result = append(result, &aucv1.WorkspaceProjectUUIDs{
			WorkspaceUUID: s.WorkspaceUUID,
			ProjectUUIDs:  s.ProjectUUIDs,
		})
	}

	// 移除用户与模型关系
	err = r.delUserModel(ctx, params)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 用户关联工作空间及项目
	_, err = workspaceClient.ConfigureUserWorkspaceProjects(ctx, &aucv1.ConfigureWorkspaceProjectsParam{
		UserUUID:              params.UserUUID,
		WorkspaceProjectUUIDs: result,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 添加用户与模型关系
	err = r.addUserModel(ctx, params)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

// 用户移除模型
func (r *WorkspaceUsecase) delUserModel(ctx context.Context, params *ConfigureWorkspaceProjectsUUIDParam) error {
	// 获取client
	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	// 查询用户以前拥有的工作空间
	oldWorkspaceList, err := workspaceClient.UserWorkspaces(ctx, &aucv1.UUID{
		Uuid: params.UserUUID,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	newWorkspaceMap := make(map[string]bool)
	for _, nw := range params.WorkspaceProjectUUIDs {
		newWorkspaceMap[nw.WorkspaceUUID] = true
	}

	// 处理 移除工作空间 模型相关
	for _, oldWorkspace := range oldWorkspaceList.List {
		if !newWorkspaceMap[oldWorkspace.Uuid] {
			oldAuthModelNames, err := r.getAuthModelNames(ctx, oldWorkspace.Name)
			if err != nil {
				return r.handleError.ErrInternal(ctx, err)
			}
			if len(oldAuthModelNames) > 0 {
				userUUIDs := []string{params.UserUUID}
				err = r.operateUserAndModel(ctx, "del", oldWorkspace.Name, userUUIDs, oldAuthModelNames)
				if err != nil {
					return r.handleError.ErrInternal(ctx, err)
				}
			}
		}
	}
	return nil
}

// 用户关联模型
func (r *WorkspaceUsecase) addUserModel(ctx context.Context, params *ConfigureWorkspaceProjectsUUIDParam) error {
	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	// 处理model相关
	for _, w := range params.WorkspaceProjectUUIDs {
		workspace, err := workspaceClient.Detail(ctx, &aucv1.UUID{
			Uuid: w.WorkspaceUUID,
		})
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}

		authModelNames, err := r.getAuthModelNames(ctx, workspace.Name)
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
		if len(authModelNames) > 0 {
			userUUIDs := []string{params.UserUUID}
			err = r.operateUserAndModel(ctx, "add", workspace.Name, userUUIDs, authModelNames)
			if err != nil {
				return r.handleError.ErrInternal(ctx, err)
			}
		}
	}
	return nil
}

func (r *WorkspaceUsecase) GetWorkspaceOverview(ctx context.Context, workspaceName string) (*Overview, error) {
	result := &Overview{}
	// 检查工作空间权限
	if err := resperms.CheckUserWorkspace(ctx, workspaceName); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}

	// 获取工作空间统计信息
	summary, err := r.getSummary(ctx, &StatusCountParams{
		WorkspaceName: &wrapperspb.StringValue{Value: workspaceName},
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	result.Summary = summary

	// 获取配额信息
	quota, err := r.quota.Detail(ctx, Owner{
		OwnerType: OwnerTypeWorkspace,
		OwnerName: workspaceName,
	})
	if err != nil {
		return nil, err
	}
	result.Quota = quota
	return result, nil
}

func (r *WorkspaceUsecase) GetProjectOverview(ctx context.Context, projectName string) (*Overview, error) {
	result := &Overview{}

	// 检查项目权限
	if err := resperms.CheckUserProject(ctx, projectName); err != nil {
		return nil, r.handleError.ErrPermissionDenied(ctx, err)
	}

	// 获取项目统计信息
	summary, err := r.getSummary(ctx, &StatusCountParams{
		Namespace: &wrapperspb.StringValue{Value: projectName},
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	result.Summary = summary

	// 获取项目配额信息
	quota, err := r.quota.Detail(ctx, Owner{
		OwnerType: OwnerTypeProject,
		OwnerName: projectName,
	})
	if err != nil {
		return nil, err
	}
	result.Quota = quota
	return result, nil
}

func (r *WorkspaceUsecase) List(ctx context.Context, param *ListWorkspaceParams, page *kit.PageRequest) ([]*aucv1.Workspace, error) {
	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	// 转换分页参数
	pageRequest, err := kit.ConvertPageRequest(ctx, page)
	if err != nil {
		return nil, err
	}

	//调用auc查询
	workspaces, err := workspaceClient.Search(ctx, &aucv1.WorkspaceSearchReq{
		PageRequest: pageRequest,
		Filters: &aucv1.WorkspaceFilters{
			Name: param.Name,
		},
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	return workspaces.List, nil
}

func (r *WorkspaceUsecase) Total(ctx context.Context, param *ListWorkspaceParams) (int, error) {
	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return 0, r.handleError.ErrInternal(ctx, err)
	}

	total, err := workspaceClient.TotalCount(ctx, &aucv1.WorkspaceFilters{
		Name: &wrapperspb.StringValue{Value: param.Name.GetValue()},
	})
	if err != nil {
		return 0, r.handleError.ErrInternal(ctx, err)
	}
	return int(total.Total), nil
}

func (r *WorkspaceUsecase) UserTotal(ctx context.Context, uuid uuid.UUID) (int, error) {
	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return 0, r.handleError.ErrInternal(ctx, err)
	}

	users, err := workspaceClient.Users(ctx, &aucv1.UUID{
		Uuid: uuid.String(),
	})
	if err != nil {
		return 0, r.handleError.ErrInternal(ctx, err)
	}
	return len(users.List), nil
}

func (r *WorkspaceUsecase) GetWorkspaceListOverview(ctx context.Context, workspaceNames []string) (*WorkspaceOverview, error) {
	result := &WorkspaceOverview{}
	// 获取工作空间统计信息
	workspaceSummarys, err := r.getWorkspaceSummary(ctx, &BatchStatusStatisticsParams{
		WorkspaceNames: workspaceNames,
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	result.WorkspaceSummarys = workspaceSummarys

	// 获取配额信息
	quotaList, err := r.quota.ListByTypeAndNames(ctx, OwnerTypeAndNames{
		OwnerType:  OwnerTypeWorkspace,
		OwnerNames: workspaceNames,
	})
	if err != nil {
		return nil, err
	}
	result.Quotas = quotaList
	return result, nil
}

func (r *WorkspaceUsecase) GetProjectListOverview(ctx context.Context, projectNames []string) (*ProjectOverview, error) {
	result := &ProjectOverview{}
	// 获取工作空间统计信息
	projectSummarys, err := r.getProjectSummary(ctx, &BatchStatusStatisticsParams{
		Namespaces: projectNames,
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	result.ProjectSummarys = projectSummarys

	// 获取配额信息
	quotaList, err := r.quota.ListByTypeAndNames(ctx, OwnerTypeAndNames{
		OwnerType:  OwnerTypeProject,
		OwnerNames: projectNames,
	})
	if err != nil {
		return nil, err
	}
	result.Quotas = quotaList
	return result, nil
}

func (r *WorkspaceUsecase) getWorkspaceSummary(ctx context.Context, params *BatchStatusStatisticsParams) ([]*WorkspaceSummary, error) {
	summaryMap := make(map[string]*WorkspaceSummary, len(params.WorkspaceNames))
	for _, workspaceName := range params.WorkspaceNames {
		summaryMap[workspaceName] = &WorkspaceSummary{
			WorkspaceName: workspaceName,
		}
	}

	aggregateStatus := func(statusCount []*BatchStatusStatisticsRepo, getStat func(*WorkspaceSummary) *ResourceCount) {
		for _, sc := range statusCount {
			if summary, exists := summaryMap[sc.WorkspaceName]; exists {
				stat := getStat(summary)
				switch sc.Status {
				case string(corev1.PodFailed):
					stat.Failed += sc.Count
				case string(corev1.PodPending):
					stat.Pending += sc.Count
				case string(corev1.PodRunning):
					stat.Running += sc.Count
				}
				stat.Total += sc.Count
			}
		}
	}

	// 处理容器实例
	instanceStatusCount, err := r.instance.BatchStatusStatistics(ctx, params)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	aggregateStatus(instanceStatusCount, func(ws *WorkspaceSummary) *ResourceCount {
		return &ws.Instance
	})

	// 处理推理服务
	inferenceStatusCount, err := r.inference.BatchStatusStatistics(ctx, params)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	aggregateStatus(inferenceStatusCount, func(ws *WorkspaceSummary) *ResourceCount {
		return &ws.Inference
	})

	// 处理训练任务
	trainingJobStatusCount, err := r.trainingJob.BatchStatusStatistics(ctx, params)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	aggregateStatus(trainingJobStatusCount, func(ws *WorkspaceSummary) *ResourceCount {
		return &ws.TrainingJob
	})

	// 按原始顺序返回结果
	result := make([]*WorkspaceSummary, 0, len(params.WorkspaceNames))
	for _, workspaceName := range params.WorkspaceNames {
		result = append(result, summaryMap[workspaceName])
	}

	return result, nil
}

func (r *WorkspaceUsecase) getProjectSummary(ctx context.Context, params *BatchStatusStatisticsParams) ([]*ProjectSummary, error) {
	summaryMap := make(map[string]*ProjectSummary, len(params.Namespaces))
	for _, namespace := range params.Namespaces {
		summaryMap[namespace] = &ProjectSummary{
			ProjectName: namespace,
		}
	}

	aggregateStatus := func(statusCount []*BatchStatusStatisticsRepo, getStat func(*ProjectSummary) *ResourceCount) {
		for _, sc := range statusCount {
			if summary, exists := summaryMap[sc.Namespace]; exists {
				stat := getStat(summary)
				switch sc.Status {
				case string(corev1.PodFailed):
					stat.Failed += sc.Count
				case string(corev1.PodPending):
					stat.Pending += sc.Count
				case string(corev1.PodRunning):
					stat.Running += sc.Count
				}
				stat.Total += sc.Count
			}
		}
	}

	// 处理容器实例
	instanceStatusCount, err := r.instance.BatchStatusStatistics(ctx, params)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	aggregateStatus(instanceStatusCount, func(ps *ProjectSummary) *ResourceCount {
		return &ps.Instance
	})

	// 处理推理服务
	inferenceStatusCount, err := r.inference.BatchStatusStatistics(ctx, params)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	aggregateStatus(inferenceStatusCount, func(ps *ProjectSummary) *ResourceCount {
		return &ps.Inference
	})

	// 处理训练任务
	trainingJobStatusCount, err := r.trainingJob.BatchStatusStatistics(ctx, params)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	aggregateStatus(trainingJobStatusCount, func(ps *ProjectSummary) *ResourceCount {
		return &ps.TrainingJob
	})

	// 按原始顺序返回结果
	result := make([]*ProjectSummary, 0, len(params.Namespaces))
	for _, namespace := range params.Namespaces {
		result = append(result, summaryMap[namespace])
	}

	return result, nil
}

func (r *WorkspaceUsecase) InstanceStatusCount(ctx context.Context, params *ResourceStatusCountParams) (*ResourceCount, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	bizParams := &StatusCountParams{}
	if workspaceName := params.WorkspaceName.GetValue(); workspaceName != "" {
		bizParams.WorkspaceName = &wrapperspb.StringValue{Value: workspaceName}
	}
	if projectName := params.ProjectName.GetValue(); projectName != "" {
		bizParams.Namespace = &wrapperspb.StringValue{Value: projectName}
	}

	var statusCount []*StatusCount
	var err error

	switch params.Type.GetValue() {
	case ResourceTypeInstances:
		statusCount, err = r.instance.GetStatusStatistics(ctx, bizParams)
	case ResourceTypeInference:
		statusCount, err = r.inference.GetStatusStatistics(ctx, bizParams)
	case ResourceTypeTrainingJob:
		statusCount, err = r.trainingJob.GetStatusStatistics(ctx, bizParams)
	default:
		return nil, r.handleError.ErrInvalidInput(ctx, fmt.Errorf("invalid resource type: %s", params.Type))
	}

	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.aggregateResourceStatus(statusCount), nil
}

// aggregateResourceStatus 聚合资源状态统计数据
func (r *WorkspaceUsecase) aggregateResourceStatus(statusCount []*StatusCount) *ResourceCount {
	result := &ResourceCount{}
	for _, sc := range statusCount {
		switch sc.Status {
		case string(corev1.PodRunning):
			result.Running = sc.Count
		case string(corev1.PodPending):
			result.Pending = sc.Count
		case string(corev1.PodFailed):
			result.Failed = sc.Count
		}
		result.Total += sc.Count
	}
	return result
}
