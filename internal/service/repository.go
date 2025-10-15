package service

import (
	"context"
	"math"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type RepositoryService struct {
	repository *biz.RepositoryUsecase
	auth       *AuthService
	pb.UnimplementedRepositoryServiceServer
}

func NewRepositoryService(repository *biz.RepositoryUsecase, auth *AuthService) *RepositoryService {
	return &RepositoryService{
		repository: repository,
		auth:       auth,
	}
}

func (s *RepositoryService) CreateRepository(ctx context.Context, req *pb.CreateRepositoryReq) (*pb.Repository, error) {

	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	vo := &biz.CreateRepositoryVO{}
	err := copier.Copy(vo, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	repository, err := s.repository.Create(ctx, vo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Repository{}

	if err := copier.CopyWithOption(result, repository, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *RepositoryService) SyncRepositoryDetail(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.repository.SyncRepositoryDetail(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *RepositoryService) TotalCount(ctx context.Context, req *pb.RepositoryFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListRepositoryParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.repository.TotalCount(ctx, param)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *RepositoryService) List(ctx context.Context, req *pb.RepositoryReq) (*pb.Repositorys, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListRepositoryParams{}
	if err := copier.Copy(param, filters); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.repository.List(ctx, param, page)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	// 将每个 Repository 的 Edges.Images 中的每个 Image 的 Size 除以 1024*1024
	for _, repo := range list {
		for _, img := range repo.Edges.Images {
			if img != nil && img.Size > 0 {
				// 数据库存储的size是字节，需要转换为MB，不满1MB的按1MB计算
				img.Size = int64(math.Max(1, float64(img.Size/(1024*1024))))
			}
		}
	}

	result := &pb.Repositorys{List: []*pb.Repository{}}
	if err := copier.CopyWithOption(&result.List, list, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *RepositoryService) Delete(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.repository.Delete(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *RepositoryService) ChangeInfo(ctx context.Context, req *pb.ChangeRepositoryReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}

	vo := biz.ChangeRepositoryVO{}
	if err := copier.Copy(&vo, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	if err := s.repository.ChangeInfo(ctx, vo); err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *RepositoryService) Detail(ctx context.Context, req *pb.UUID) (*pb.Repository, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	repository, err := s.repository.Detail(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	// 将每个 Repository 的 Edges.Images 中的每个 Image 的 Size 除以 1024*1024
	for _, img := range repository.Edges.Images {
		if img != nil && img.Size > 0 {
			// 数据库存储的size是字节，需要转换为MB，不满1MB的按1MB计算
			img.Size = int64(math.Max(1, float64(img.Size/(1024*1024))))
		}
	}

	result := &pb.Repository{}

	if err := copier.CopyWithOption(result, repository, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *RepositoryService) Validate(ctx context.Context, req *pb.ValidateRepositoryReq) (*pb.OK, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	vo := biz.ValidateRepositoryVO{}
	if err := copier.Copy(&vo, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	ok, msg, err := s.repository.ValidateRepository(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.OK{Ok: ok, Error: msg}, nil
}

// TODO DELETE BEGIN

func (s *RepositoryService) TotalCountTenant(ctx context.Context, req *pb.RepositoryFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListRepositoryParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.repository.TotalCount(ctx, param)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *RepositoryService) ListTenant(ctx context.Context, req *pb.RepositoryReq) (*pb.Repositorys, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListRepositoryParams{}
	if err := copier.Copy(param, filters); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.repository.List(ctx, param, page)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	for _, repo := range list {
		for _, img := range repo.Edges.Images {
			if img != nil && img.Size > 0 {
				// 数据库存储的size是字节，需要转换为MB，不满1MB的按1MB计算
				img.Size = int64(math.Max(1, float64(img.Size/(1024*1024))))
			}
		}
	}

	result := &pb.Repositorys{List: []*pb.Repository{}}
	if err := copier.CopyWithOption(&result.List, list, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

// tenant
func (s *RepositoryService) CreateTenantRepository(ctx context.Context, req *pb.CreateRepositoryReq) (*pb.Repository, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	vo := &biz.CreateRepositoryVO{}
	err := copier.Copy(vo, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	vo.Type = biz.TenantImage
	repository, err := s.repository.Create(ctx, vo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Repository{}

	if err := copier.CopyWithOption(result, repository, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *RepositoryService) TenantRepositoryDetail(ctx context.Context, req *pb.UUID) (*pb.Repository, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	repository, err := s.repository.Detail(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	// 将每个 Repository 的 Edges.Images 中的每个 Image 的 Size 除以 1024*1024
	for _, img := range repository.Edges.Images {
		if img != nil && img.Size > 0 {
			// 数据库存储的size是字节，需要转换为MB，不满1MB的按1MB计算
			img.Size = int64(math.Max(1, float64(img.Size/(1024*1024))))
		}
	}

	result := &pb.Repository{}

	if err := copier.CopyWithOption(result, repository, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *RepositoryService) SyncTenantRepositoryDetail(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req.GetUuid() == "" {
		return nil, pb.ErrorInvalidArgument("Invalid Argument")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.repository.SyncTenantRepositoryDetail(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *RepositoryService) DeleteTenant(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.repository.DeleteTenant(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *RepositoryService) ChangeTenantInfo(ctx context.Context, req *pb.ChangeRepositoryReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	if err := s.repository.ChangeTenantInfo(ctx, uuid, req.GetAliasName(), req.GetDescription()); err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

// TODO DELETE END

func (s *RepositoryService) RelatedAccounts(ctx context.Context, req *pb.UUID) (*pb.SecretData, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	secretData, err := s.repository.RelatedAccounts(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.SecretData{}

	if err := copier.Copy(result, secretData); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}
