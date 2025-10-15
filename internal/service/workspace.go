package service

import (
	"context"
	"fmt"

	"nova/internal/biz"
	"nova/internal/kit"
	"nova/internal/kit/middleware/auth"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type WorkspaceService struct {
	workspace *biz.WorkspaceUsecase
	pb.UnimplementedWorkspaceServiceServer
}

func NewWorkspaceService(workspace *biz.WorkspaceUsecase) *WorkspaceService {
	return &WorkspaceService{
		workspace: workspace,
	}
}

func (s *WorkspaceService) Summary(ctx context.Context, req *pb.WorkspaceName) (*pb.SummaryResponse, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	summary, err := s.workspace.WorkspaceSummary(ctx, req.WorkspaceName)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.SummaryResponse{}
	if err = copier.Copy(result, summary); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *WorkspaceService) GetWorkspaceGPUTypes(ctx context.Context, req *pb.WorkspaceName) (*pb.GPUTypes, error) {
	gpuTypes, err := s.workspace.GetWorkspaceGPUTypes(ctx, biz.WorkspaceName{WorkspaceName: req.WorkspaceName})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.GPUTypes{}
	if err = copier.Copy(result, gpuTypes); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}

func (s *WorkspaceService) CreateWorkspace(ctx context.Context, req *pb.CreateWorkspaceReq) (*pb.UUID, error) {
	userInfo, err := auth.GetUserInfo(ctx)
	if err != nil {
		return nil, pb.ErrorInternalError(err.Error())
	}
	fmt.Println("this is user", userInfo)

	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	uuid, err := s.workspace.CreateWorkspace(ctx, biz.CreateWorkspaceParams{
		WorkspaceName: req.WorkspaceName,
		AliasName:     req.AliasName,
		Description:   req.Description,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.UUID{Uuid: uuid.Uuid}, nil
}

func (s *WorkspaceService) DeleteWorkspace(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.workspace.DeleteWorkspace(ctx, biz.Uuid{Uuid: req.Uuid})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *WorkspaceService) CreateProject(ctx context.Context, req *pb.CreateProjectReq) (*pb.UUID, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	projectUuid, err := s.workspace.CreateProject(ctx, biz.CreateProjectParams{
		WorkspaceName: req.WorkspaceName,
		ProjectName:   req.ProjectName,
		AliasName:     req.AliasName,
		Description:   req.Description,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.UUID{Uuid: projectUuid.Uuid}, nil
}

func (s *WorkspaceService) InitProjectQuota(ctx context.Context, req *pb.InitProjectQuotaReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.workspace.InitProjectQuota(ctx, biz.InitProjectQuotaParams{
		WorkspaceName: req.WorkspaceName,
		ProjectName:   req.ProjectName,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *WorkspaceService) GetProjectSettings(ctx context.Context, req *pb.ProjectName) (*pb.ProjectSettings, error) {
	settings, err := s.workspace.GetProjectSettings(ctx, biz.ProjectName{ProjectName: req.ProjectName})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.ProjectSettings{PreemptibleMode: settings.PreemptibleMode}, nil
}

func (s *WorkspaceService) SetPreemptibleMode(ctx context.Context, req *pb.SetPreemptibleModeReq) (*pb.Empty, error) {
	err := s.workspace.SetPreemptibleMode(ctx, biz.SetPreemptibleModeParams{
		WorkspaceName: req.WorkspaceName,
		ProjectName:   req.ProjectName,
		Mode:          req.Mode,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *WorkspaceService) FixWorkspaceResourcePoolAndQuota(ctx context.Context) error {
	return s.workspace.FixWorkspaceResourcePoolAndQuota(ctx)
}

func (s *WorkspaceService) AddUser(ctx context.Context, req *pb.WorkspaceUserRole) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	err := s.workspace.AddUser(ctx, biz.WorkspaceUserRole{
		WorkspaceUUId: req.WorkspaceUUID,
		UserUUID:      req.UserUUID,
		RoleUUID:      req.RoleUUID,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *WorkspaceService) AddUsers(ctx context.Context, req *pb.AddWorkspaceUsersRequest) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.workspace.AddUsers(ctx, biz.AddWorkspaceUsersRequest{
		WorkspaceUUID: req.WorkspaceUUID,
		RoleUUID:      req.RoleUUID,
		UserUUIDs:     req.UserUUIDs,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *WorkspaceService) RemoveUser(ctx context.Context, req *pb.WorkspaceUserRole) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.workspace.RemoveUser(ctx, biz.WorkspaceUserRole{
		WorkspaceUUId: req.WorkspaceUUID,
		UserUUID:      req.UserUUID,
		RoleUUID:      req.RoleUUID,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *WorkspaceService) ConfigureUserWorkspaceProjects(ctx context.Context, req *pb.ConfigureWorkspaceProjectsParam) (*pb.Empty, error) {
	var r = &pb.Empty{}
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	var bizCuwp = &biz.ConfigureWorkspaceProjectsUUIDParam{}
	err := copier.Copy(&bizCuwp, &req)
	if err != nil {
		return r, err
	}

	err = s.workspace.ConfigureUserWorkspaceProjects(ctx, bizCuwp)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return r, nil
}

func (s *WorkspaceService) GetWorkspaceOverview(ctx context.Context, req *pb.WorkspaceName) (*pb.WorkspaceOverviewResponse, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	overview, err := s.workspace.GetWorkspaceOverview(ctx, req.WorkspaceName)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.WorkspaceOverviewResponse{}
	if err = copier.Copy(result, overview); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *WorkspaceService) GetProjectOverview(ctx context.Context, req *pb.ProjectName) (*pb.ProjectOverviewResponse, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	overview, err := s.workspace.GetProjectOverview(ctx, req.ProjectName)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.ProjectOverviewResponse{}
	if err = copier.Copy(result, overview); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *WorkspaceService) Search(ctx context.Context, req *pb.WorkspaceSearchReq) (*pb.Workspaces, error) {
	var r = &pb.Workspaces{}
	var apiFilter = req.GetFilters()
	var bizFilter = &biz.ListWorkspaceParams{}

	if apiFilter != nil {
		err := copier.Copy(bizFilter, apiFilter)
		if err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}
	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	workspaces, err := s.workspace.List(ctx, bizFilter, page)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	err = copier.Copy(&r.List, &workspaces)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	workspaceNames := make([]string, 0, len(r.List))
	for _, workspace := range r.List {
		workspaceNames = append(workspaceNames, workspace.Name)
	}

	overview, err := s.workspace.GetWorkspaceListOverview(ctx, workspaceNames)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	for _, workspace := range r.List {
		if err := s.populateWorkspaceOverview(ctx, workspace, overview); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func (s *WorkspaceService) TotalCount(ctx context.Context, req *pb.WorkspaceFilters) (*pb.Total, error) {
	var r = &pb.Total{}
	var bizFilter = &biz.ListWorkspaceParams{}
	if req != nil {
		err := copier.Copy(bizFilter, req)
		if err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	total, err := s.workspace.Total(ctx, bizFilter)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	r.Total = int64(total)

	return r, nil
}

// populateWorkspaceOverview 填充工作空间的概览信息（实例统计、配额统计、用户统计）
func (s *WorkspaceService) populateWorkspaceOverview(ctx context.Context, workspace *pb.Workspace, overview *biz.WorkspaceOverview) error {
	// 实例统计
	for _, workspaceSummary := range overview.WorkspaceSummarys {
		if workspaceSummary.WorkspaceName == workspace.Name {
			workspace.Summary = &pb.SummaryResponse{}
			if err := copier.Copy(workspace.Summary, workspaceSummary); err != nil {
				return pb.ErrorTransformError(err.Error())
			}
			break
		}
	}

	// 配额统计
	for _, quota := range overview.Quotas {
		if quota.OwnerType == biz.OwnerTypeWorkspace && quota.OwnerName == workspace.Name {
			workspace.Quota = &pb.Workspace_Quota{}
			if err := copier.Copy(workspace.Quota, quota); err != nil {
				return pb.ErrorTransformError(err.Error())
			}
			break
		}
	}

	// 用户统计
	workspaceUuid, err := uuid.Parse(workspace.Uuid)
	if err != nil {
		return pb.ErrorInvalidArgument("uuid is empty")
	}
	userTotal, err := s.workspace.UserTotal(ctx, workspaceUuid)
	if err != nil {
		return pb.ErrorDomainError(err.Error())
	}
	workspace.UserTotal = int64(userTotal)

	return nil
}

func (s *WorkspaceService) InstanceStatusCount(ctx context.Context, req *pb.InstanceStatusCountReq) (*pb.InstanceStatusCountResponse, error) {
	var bizParams = &biz.ResourceStatusCountParams{}
	if req != nil {
		err := copier.Copy(bizParams, req)
		if err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}
	summary, err := s.workspace.InstanceStatusCount(ctx, bizParams)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.InstanceStatusCountResponse{}
	if err = copier.Copy(result, summary); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}
