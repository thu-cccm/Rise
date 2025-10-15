package biz

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/kit/resperms"
	"nova/internal/rpc"

	pb "nova/protos/nova/v1"

	aucV1 "nova/protos/auc/v1"
	aucv1 "nova/protos/auc/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

type ProjectUserRole struct {
	Uuid     string `validate:"required,uuid"`
	UserUUID string `validate:"required,uuid"`
	RoleUUID string `validate:"required,uuid"`
}

type AddProjectUsersRequest struct {
	ProjectUUID string   `validate:"required,uuid"`
	RoleUUID    string   `validate:"required,uuid"`
	UserUUIDs   []string `validate:"required,dive,uuid"`
}

type SearchListProjectParams struct {
	Name          *wrappers.StringValue
	WorkspaceUUID *wrappers.StringValue
}

type ProjectUsecase struct {
	flavor       *FlavorUsecase
	quota        *QuotaUsecase
	resourcePool *ResourcePoolUsecase
	inference    InferenceRepo

	rpc rpc.IRpcClient

	log         *log.Helper
	handleError *cerrors.HandleError
}

func NewProjectUsecase(
	flavor *FlavorUsecase,
	quota *QuotaUsecase,
	resourcePool *ResourcePoolUsecase,
	inference InferenceRepo,

	rpc rpc.IRpcClient,

	logger log.Logger,
) *ProjectUsecase {
	return &ProjectUsecase{
		flavor:       flavor,
		quota:        quota,
		resourcePool: resourcePool,
		inference:    inference,

		rpc: rpc,

		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

type CheckFlavorsAvailableParams struct {
	FlavorUUIDs       []string `validate:"dive,required,uuid"`
	ProjectName       string   `validate:"required"`
	RequiredResources *RequiredResources
}

type RequiredResources struct {
	GPUMemory int64 `json:"gpu_memory,omitempty"`
}

type CheckFlavorAvailableParams struct {
	FlavorUUID  string `validate:"required,uuid"`
	ProjectName string `validate:"required"`
}

func (r *ProjectUsecase) CheckFlavorsAvailable(ctx context.Context, params CheckFlavorsAvailableParams) (map[string]*pb.CheckFlavorsAvailableDetail, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	projectClient, err := r.rpc.ProjectClient()
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	project, err := projectClient.DetailByName(ctx, &aucV1.Name{
		Name: params.ProjectName,
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	workspace, err := workspaceClient.Detail(ctx, &aucV1.UUID{
		Uuid: project.WorkspaceUUID,
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	resourcePools, err := r.resourcePool.List(ctx, &ListResourcePoolParams{
		WorkspaceName: workspace.Name,
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	results := make(map[string]*pb.CheckFlavorsAvailableDetail)
	for _, flavorUUID := range params.FlavorUUIDs {
		results[flavorUUID] = &pb.CheckFlavorsAvailableDetail{Enable: true}
	}

	var wg sync.WaitGroup
	var mu sync.Mutex

	wg.Add(len(params.FlavorUUIDs))
	for _, flavorUUID := range params.FlavorUUIDs {
		go func(flavorID string) {
			defer wg.Done()
			err := r.quota.HasEnoughRemaining(ctx, HasEnoughRemainingParams{
				ProjectName: params.ProjectName,
				FlavorUUID:  uuid.MustParse(flavorID),
				Replicas:    1,
			})
			if err != nil {
				mu.Lock()
				results[flavorID].Enable = false
				results[flavorID].Msg = err.Error()
				mu.Unlock()
				return
			}

			flavor, _ := r.flavor.Detail(ctx, uuid.MustParse(flavorID))
			if flavor.Type == FlavorTypeCPU {
				return
			}

			if params.RequiredResources != nil {
				if flavor.GpuFlavorInfo.MemoryPerVGpu*flavor.GpuFlavorInfo.VgpuCount < params.RequiredResources.GPUMemory {
					mu.Lock()
					results[flavorID].Enable = false
					results[flavorID].Msg = fmt.Sprintf("规格显存不满足最低需求: %dGiB", params.RequiredResources.GPUMemory)
					mu.Unlock()
					return
				}
			}

			var resourcePoolName string
			for _, resourcePool := range resourcePools {
				if resourcePool.GpuAllocationMode == GpuAllocationModeShared && flavor.IsShareGPU() {
					resourcePoolName = resourcePool.Name
					break
				}
				if resourcePool.GpuAllocationMode == GpuAllocationModeDedicated && flavor.IsPrivateGPU() {
					resourcePoolName = resourcePool.Name
					break
				}
			}
			err = r.resourcePool.CheckFlavorAvailable(ctx, CheckFlavorResourcePoolAvailableParams{
				Flavor:           flavor,
				ResourcePoolName: resourcePoolName,
			})
			if err != nil {
				mu.Lock()
				results[flavorID].Enable = false
				results[flavorID].Msg = fmt.Sprintf("无法调度：%s", err.Error())
				mu.Unlock()
				return
			}
		}(flavorUUID)
	}
	wg.Wait()
	return results, nil
}

func (r *ProjectUsecase) AddUser(ctx context.Context, params ProjectUserRole) error {
	return r.AddUsers(ctx, AddProjectUsersRequest{
		ProjectUUID: params.Uuid,
		RoleUUID:    params.RoleUUID,
		UserUUIDs:   []string{params.UserUUID},
	})
}

func (r *ProjectUsecase) AddUsers(ctx context.Context, params AddProjectUsersRequest) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	projectClient, err := r.rpc.ProjectClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	_, err = projectClient.AddUsers(ctx, &aucV1.AddProjectUsersRequest{
		ProjectUUID: params.ProjectUUID,
		RoleUUID:    params.RoleUUID,
		UserUUIDs:   params.UserUUIDs,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	project, err := projectClient.Detail(ctx, &aucV1.UUID{
		Uuid: params.ProjectUUID,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	authModelNames, err := r.getAuthModelNames(ctx, project.Name)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if len(authModelNames) > 0 {
		err = r.operateUserAndModel(ctx, "add", project.Name, params.UserUUIDs, authModelNames)
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
	}
	return nil
}

func (r *ProjectUsecase) RemoveUser(ctx context.Context, params ProjectUserRole) error {
	if err := kit.Validate(params); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	projectClient, err := r.rpc.ProjectClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	project, err := projectClient.Detail(ctx, &aucV1.UUID{
		Uuid: params.Uuid,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	authModelNames, err := r.getAuthModelNames(ctx, project.Name)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if len(authModelNames) > 0 {
		err = r.operateUserAndModel(ctx, "del", project.Name, []string{params.UserUUID}, authModelNames)
		if err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
	}

	_, err = projectClient.RemoveUser(ctx, &aucv1.ProjectUserRole{
		Uuid:     params.Uuid,
		UserUUID: params.UserUUID,
		RoleUUID: params.RoleUUID,
	})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (r *ProjectUsecase) getAuthModelNames(ctx context.Context, namespace string) ([]string, error) {
	inferences, err := r.inference.List(ctx, &ListInferenceParams{
		Namespace: &wrapperspb.StringValue{Value: namespace},
	}, nil)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	modelNameSet := make(map[string]struct{})
	for _, inference := range inferences {
		if inference.AuthScope == "project" {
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
func (r *ProjectUsecase) operateUserAndModel(ctx context.Context, operateType, workspaceName string, userUUIDs, modelNames []string) error {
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

func (r *ProjectUsecase) List(ctx context.Context, param *SearchListProjectParams, page *kit.PageRequest) ([]*aucv1.Project, error) {
	projectClient, err := r.rpc.ProjectClient()
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	// 转换分页请求
	pageRequest, err := kit.ConvertPageRequest(ctx, page)
	if err != nil {
		return nil, err
	}

	projects, err := projectClient.Search(ctx, &aucv1.ProjectSearchReq{
		PageRequest: pageRequest,
		Filters: &aucv1.ProjectFilters{
			Name:          param.Name,
			WorkspaceUUID: param.WorkspaceUUID,
		},
	})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	return projects.List, nil
}

func (r *ProjectUsecase) Total(ctx context.Context, param *SearchListProjectParams) (int, error) {
	if err := resperms.CheckUserProject(ctx, param.Name.GetValue()); err != nil {
		return 0, r.handleError.ErrPermissionDenied(ctx, err)
	}

	projectClient, err := r.rpc.ProjectClient()
	if err != nil {
		return 0, r.handleError.ErrInternal(ctx, err)
	}

	total, err := projectClient.TotalCount(ctx, &aucv1.ProjectFilters{
		Name:          param.Name,
		WorkspaceUUID: param.WorkspaceUUID,
	})
	if err != nil {
		return 0, r.handleError.ErrInternal(ctx, err)
	}
	return int(total.Total), nil
}

func (r *ProjectUsecase) UserTotal(ctx context.Context, uuid uuid.UUID) (int, error) {
	projectClient, err := r.rpc.ProjectClient()
	if err != nil {
		return 0, r.handleError.ErrInternal(ctx, err)
	}

	users, err := projectClient.Users(ctx, &aucv1.UUID{
		Uuid: uuid.String(),
	})
	if err != nil {
		return 0, r.handleError.ErrInternal(ctx, err)
	}
	return len(users.List), nil
}
