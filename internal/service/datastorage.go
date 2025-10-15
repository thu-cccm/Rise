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

type DataStorageService struct {
	dataStorage *biz.DataStorageUsecase
	auth        *AuthService
	pb.UnimplementedDataStorageServiceServer
}

func NewDataStorageService(dataStorage *biz.DataStorageUsecase, auth *AuthService) *DataStorageService {
	return &DataStorageService{
		dataStorage: dataStorage,
		auth:        auth,
	}
}

func (s *DataStorageService) CreateDataStorage(
	ctx context.Context, req *pb.CreateDataStorageReq,
) (*pb.DataStorage, error) {

	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	bizCreatDataStorageVo := &biz.CreatDataStorageVo{}
	err := copier.Copy(bizCreatDataStorageVo, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	dataStorage, err := s.dataStorage.Create(ctx, bizCreatDataStorageVo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.DataStorage{}

	if err := copier.Copy(result, dataStorage); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *DataStorageService) TotalCount(
	ctx context.Context, req *pb.DataStorageFilters,
) (*pb.Total, error) {
	param := &biz.ListDataStorageParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.dataStorage.Total(ctx, param)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *DataStorageService) List(
	ctx context.Context, req *pb.DataStorageReq,
) (*pb.DataStorages, error) {
	filters := req.GetFilters()
	pageRequest := req.GetPageRequest()
	param := &biz.ListDataStorageParams{}
	page := &kit.PageRequest{}

	if filters != nil {
		if err := copier.Copy(param, filters); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	if pageRequest != nil {
		apiToPageRequest(page, req.GetPageRequest())
	}

	list, err := s.dataStorage.List(ctx, param, page)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.DataStorages{List: []*pb.DataStorage{}}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *DataStorageService) Enabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pbErrorInvalidUUID
	}

	err = s.dataStorage.Enabled(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *DataStorageService) Disabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pbErrorInvalidUUID
	}
	err = s.dataStorage.Disabled(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *DataStorageService) Change(ctx context.Context, req *pb.ChangeDataStorageReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	vo := biz.ChangeDataStorageVO{}
	err := copier.Copy(&vo, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	err = s.dataStorage.Change(ctx, vo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	return nil, nil
}

func (s *DataStorageService) DeleteDataStorage(
	ctx context.Context, req *pb.UUID,
) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pbErrorInvalidUUID
	}
	err = s.dataStorage.DeleteDataStorage(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

// TODO DELETE BEGIN

func (s *DataStorageService) CreateTenantDataStorage(
	ctx context.Context, req *pb.CreateTenantDataStorageReq,
) (*pb.DataStorage, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	bizCreatDataStorageVo := &biz.CreatDataStorageVo{}
	err := copier.Copy(bizCreatDataStorageVo, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	bizCreatDataStorageVo.Scope = taskv1.StorageEngineScopeTenant
	dataStorage, err := s.dataStorage.Create(ctx, bizCreatDataStorageVo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.DataStorage{}

	if err := copier.Copy(result, dataStorage); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *DataStorageService) TotalCountTenant(
	ctx context.Context, req *pb.DataStorageFilters,
) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListDataStorageParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.dataStorage.Total(ctx, param)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *DataStorageService) ListTenant(
	ctx context.Context, req *pb.DataStorageReq,
) (*pb.DataStorages, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListDataStorageParams{}
	if err := copier.Copy(param, filters); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.dataStorage.List(ctx, param, page)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.DataStorages{List: []*pb.DataStorage{}}
	if err := copier.Copy(&result.List, list); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *DataStorageService) DeleteTenantDataStorage(
	ctx context.Context, req *pb.UUID,
) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.dataStorage.DeleteTenantDataStorage(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

// TODO DELETE END

func (s *DataStorageService) ExistDataStorage(
	ctx context.Context, req *pb.ExistDataStorageReq,
) (*pb.ExistDataStorageResp, error) {

	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}

	existDataStorageParams := &biz.ExistDataStorageParams{}
	err := copier.Copy(existDataStorageParams, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	exist, err := s.dataStorage.Exist(ctx, existDataStorageParams)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.ExistDataStorageResp{Exist: exist}, nil
}
