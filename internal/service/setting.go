package service

import (
	"context"

	"nova/internal/biz"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type SettingService struct {
	setting *biz.SettingUsecase
	pb.UnimplementedSettingServiceServer
}

func NewSettingService(setting *biz.SettingUsecase) *SettingService {
	return &SettingService{
		setting: setting,
	}
}

func (s *SettingService) Create(ctx context.Context, req *pb.CreateSettingRequest) (*pb.Setting, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	config, err := s.setting.Create(ctx, biz.CreateSettingParams{
		OwnerType: req.GetOwnerType(),
		OwnerName: req.GetOwnerName(),
		Key:       req.GetKey(),
		Value:     req.GetValue(),
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Setting{}
	copier.Copy(result, config)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return result, nil
}

func (s *SettingService) Update(ctx context.Context, req *pb.UpdateSettingRequest) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.setting.Update(ctx, biz.UpdateSettingParams{
		UUID:  req.GetUuid(),
		Value: req.GetValue(),
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *SettingService) DetailByOwnerKey(ctx context.Context, req *pb.OwnerKeyRequest) (*pb.Setting, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	config, err := s.setting.DetailByOwnerKey(ctx, biz.DetailByOwnerKeySettingParams{
		OwnerType: req.GetOwnerType(),
		OwnerName: req.GetOwnerName(),
		Key:       req.GetKey(),
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Setting{}
	copier.Copy(result, config)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return result, nil
}

func (s *SettingService) DetailByUUID(ctx context.Context, req *pb.UUID) (*pb.Setting, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	config, err := s.setting.DetailByUUID(ctx, biz.DetailByUUIDSettingParams{
		UUID: req.GetUuid(),
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Setting{}
	copier.Copy(result, config)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return result, nil
}

func (s *SettingService) List(ctx context.Context, req *pb.Owner) (*pb.Settings, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	configs, err := s.setting.List(ctx, biz.Owner{
		OwnerType: req.GetOwnerType(),
		OwnerName: req.GetOwnerName(),
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Settings{
		Items: []*pb.Setting{},
	}
	copier.Copy(&result.Items, &configs)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return result, nil
}

func (s *SettingService) Delete(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.setting.Delete(ctx, uuid.MustParse(req.GetUuid()))
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}
