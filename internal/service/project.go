package service

import (
	"context"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type ProjectService struct {
	project   *biz.ProjectUsecase
	workspace *biz.WorkspaceUsecase
	pb.UnimplementedProjectServiceServer
}

func NewProjectService(project *biz.ProjectUsecase, workspace *biz.WorkspaceUsecase) *ProjectService {
	return &ProjectService{
		project:   project,
		workspace: workspace,
	}
}

func (s *ProjectService) AddUser(ctx context.Context, req *pb.ProjectUserRole) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	err := s.project.AddUser(ctx, biz.ProjectUserRole{
		Uuid:     req.Uuid,
		UserUUID: req.UserUUID,
		RoleUUID: req.RoleUUID,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *ProjectService) AddUsers(ctx context.Context, req *pb.AddProjectUsersRequest) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	err := s.project.AddUsers(ctx, biz.AddProjectUsersRequest{
		ProjectUUID: req.ProjectUUID,
		RoleUUID:    req.RoleUUID,
		UserUUIDs:   req.UserUUIDs,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *ProjectService) RemoveUser(ctx context.Context, req *pb.ProjectUserRole) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	err := s.project.RemoveUser(ctx, biz.ProjectUserRole{
		Uuid:     req.Uuid,
		UserUUID: req.UserUUID,
		RoleUUID: req.RoleUUID,
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *ProjectService) Search(ctx context.Context, req *pb.ProjectSearchReq) (*pb.Projects, error) {
	var r = &pb.Projects{}
	var apiFilter = req.GetFilters()
	var bizFilter = &biz.SearchListProjectParams{}

	if apiFilter != nil {
		err := copier.Copy(bizFilter, apiFilter)
		if err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}
	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	projects, err := s.project.List(ctx, bizFilter, page)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	err = copier.Copy(&r.List, &projects)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	projectNames := make([]string, 0, len(r.List))
	for _, project := range r.List {
		projectNames = append(projectNames, project.Name)
	}

	overview, err := s.workspace.GetProjectListOverview(ctx, projectNames)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	for _, project := range r.List {
		if err := s.populateProjectOverview(ctx, project, overview); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func (s *ProjectService) TotalCount(ctx context.Context, req *pb.ProjectFilters) (*pb.Total, error) {
	var r = &pb.Total{}
	var bizFilter = &biz.SearchListProjectParams{}
	if req != nil {
		err := copier.Copy(bizFilter, req)
		if err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	total, err := s.project.Total(ctx, bizFilter)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	r.Total = int64(total)

	return r, nil
}

// populateProjectOverview 填充项目的概览信息（实例统计、配额统计、用户统计）
func (s *ProjectService) populateProjectOverview(ctx context.Context, project *pb.Project, overview *biz.ProjectOverview) error {
	// 实例统计
	for _, projectSummary := range overview.ProjectSummarys {
		if projectSummary.ProjectName == project.Name {
			project.Summary = &pb.SummaryResponse{}
			if err := copier.Copy(project.Summary, projectSummary); err != nil {
				return pb.ErrorTransformError(err.Error())
			}
			break
		}
	}

	// 配额统计
	for _, quota := range overview.Quotas {
		if quota.OwnerType == biz.OwnerTypeProject && quota.OwnerName == project.Name {
			project.Quota = &pb.Project_Quota{}
			if err := copier.Copy(project.Quota, quota); err != nil {
				return pb.ErrorTransformError(err.Error())
			}
			break
		}
	}

	// 用户统计
	projectUuid, err := uuid.Parse(project.Uuid)
	if err != nil {
		return pb.ErrorInvalidArgument("uuid is empty")
	}
	userTotal, err := s.project.UserTotal(ctx, projectUuid)
	if err != nil {
		return pb.ErrorDomainError(err.Error())
	}
	project.UserTotal = int64(userTotal)

	return nil
}
