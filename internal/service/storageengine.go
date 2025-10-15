package service

import (
	"context"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

type StorageEngineService struct {
	storageEngine *biz.StorageEngineUsecase
	auth          *AuthService
	pb.UnimplementedStorageEngineServiceServer
}

func NewStorageEngineService(storageEngine *biz.StorageEngineUsecase, auth *AuthService) *StorageEngineService {
	return &StorageEngineService{
		storageEngine: storageEngine,
		auth:          auth,
	}
}

func (s *StorageEngineService) CreateStorageEngine(
	ctx context.Context, req *pb.CreateStorageEngineReq,
) (*pb.StorageEngine, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	bizStorageEngine := &biz.StorageEngine{}
	err := copier.Copy(bizStorageEngine, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	storageEngine, err := s.storageEngine.Create(ctx, bizStorageEngine)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.StorageEngine{}

	if err := copier.Copy(result, storageEngine); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *StorageEngineService) TotalCount(
	ctx context.Context, req *pb.StorageEngineFilters,
) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListStorageEngineParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.storageEngine.Total(ctx, param)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *StorageEngineService) List(
	ctx context.Context, req *pb.StorageEngineReq,
) (*pb.StorageEngines, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListStorageEngineParams{}
	if err := copier.Copy(param, filters); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.storageEngine.List(ctx, param, page)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.StorageEngines{List: []*pb.StorageEngine{}}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *StorageEngineService) Enabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is invalid")
	}

	err = s.storageEngine.Enabled(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *StorageEngineService) Disabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is invalid")
	}

	err = s.storageEngine.Disabled(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *StorageEngineService) Change(ctx context.Context, req *pb.ChangeStorageEngineReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	vo := biz.ChangeStorageEngineVO{}
	err := copier.Copy(&vo, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	err = s.storageEngine.Change(ctx, vo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	return nil, nil
}

func (s *StorageEngineService) DeleteStorageEngine(
	ctx context.Context, req *pb.UUID,
) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.storageEngine.DeleteStorageEngine(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

// TODO DELETE BEGIN

func (s *StorageEngineService) CreateTenantStorageEngine(
	ctx context.Context, req *pb.CreateTenantStorageEngineReq,
) (*pb.StorageEngine, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	bizStorageEngine := &biz.StorageEngine{}
	err := copier.Copy(bizStorageEngine, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	bizStorageEngine.Scope = taskv1.StorageEngineScopeTenant
	storageEngine, err := s.storageEngine.Create(ctx, bizStorageEngine)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.StorageEngine{}

	if err := copier.Copy(result, storageEngine); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *StorageEngineService) TotalCountTenant(
	ctx context.Context, req *pb.StorageEngineTenantFilters,
) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListStorageEngineParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.storageEngine.Total(ctx, param)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *StorageEngineService) ListTenant(
	ctx context.Context, req *pb.StorageEngineTenantReq,
) (*pb.StorageEngines, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListStorageEngineParams{}
	if err := copier.Copy(param, filters); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.storageEngine.List(ctx, param, page)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.StorageEngines{List: []*pb.StorageEngine{}}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *StorageEngineService) DeleteTenantStorageEngine(
	ctx context.Context, req *pb.UUID,
) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.storageEngine.DeleteTenantStorageEngine(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

// TODO DELETE END

func (s *StorageEngineService) ExistStorageEngine(
	ctx context.Context, req *pb.ExistStorageEngineReq,
) (*pb.ExistStorageEngineResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("request is empty")
	}

	params := &biz.ExistStorageEngineParams{}
	err := copier.Copy(params, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	exist, err := s.storageEngine.Exist(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.ExistStorageEngineResp{Exist: exist}, nil
}

func (s *StorageEngineService) StorageClassList(
	ctx context.Context, req *pb.Empty,
) (*pb.StorageClassListResp, error) {

	list, err := s.storageEngine.StorageClassList(ctx)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.StorageClassListResp{}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}
