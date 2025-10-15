package service

import (
	"context"

	"nova/internal/biz"

	pb "nova/protos/nova/v1"

	"github.com/jinzhu/copier"
)

type QuotaService struct {
	quota *biz.QuotaUsecase
	pb.UnimplementedQuotaServiceServer
}

func NewQuotaService(quota *biz.QuotaUsecase) *QuotaService {
	return &QuotaService{
		quota: quota,
	}
}

func (s *QuotaService) Detail(ctx context.Context, req *pb.Owner) (*pb.Quota, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	quota, err := s.quota.Detail(ctx, biz.Owner{
		OwnerType: req.GetOwnerType(),
		OwnerName: req.GetOwnerName(),
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Quota{}
	if quota != nil {
		option := multiConverterOption(timeToStrConverter(), twoDsliceToListValueConverter[string]())
		err = copier.CopyWithOption(&result, quota, option)
		if err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	return result, nil
}

func (s *QuotaService) ChangeQuotaCPU(ctx context.Context, req *pb.ChangeQuotaCPURequest) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.quota.ChangeQuotaCPU(ctx, biz.ChangeQuotaCPUParams{
		QuotaUUID: req.GetQuotaUUID(),
		Vcpus:     req.GetVcpus(),
		RAM:       req.GetRam(),
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Empty{}, nil
}

func (s *QuotaService) AddGPUQuota(ctx context.Context, req *pb.AddGPUQuotaRequest) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.quota.AddGPUQuota(ctx, biz.AddGPUQuotaParams{
		QuotaUUID:         req.GetQuotaUUID(),
		GpuAllocationMode: req.GetGpuAllocationMode(),
		Manufacturer:      req.GetManufacturer(),
		CardType:          req.GetCardType(),
		Cores:             req.GetCores(),
		Memory:            req.GetMemory(),
		VgpuCount:         req.GetVgpuCount(),
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *QuotaService) RemoveGPUQuota(ctx context.Context, req *pb.RemoveGPUQuotaRequest) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.quota.RemoveGPUQuota(ctx, biz.RemoveGPUQuotaParams{
		QuotaUUID:         req.GetQuotaUUID(),
		GpuAllocationMode: req.GetGpuAllocationMode(),
		CardType:          req.GetCardType(),
	})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *QuotaService) ConsumeQuota(ctx context.Context, req *pb.ConsumeQuotaRequest) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	params := &biz.ConsumeQuotaParams{}
	if err := copier.Copy(params, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	err := s.quota.ConsumeQuota(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *QuotaService) ReleaseQuota(ctx context.Context, req *pb.ReleaseQuotaRequest) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	params := &biz.ReleaseQuotaParams{}
	if err := copier.Copy(params, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	err := s.quota.ReleaseQuota(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}
