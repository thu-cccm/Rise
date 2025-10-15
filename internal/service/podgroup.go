package service

import (
	"context"

	"nova/internal/biz"
	pb "nova/protos/nova/v1"
)

type PodGroupService struct {
	uc *biz.PodGroupUsecase
	pb.UnimplementedPodGroupServiceServer
}

func NewPodGroupService(uc *biz.PodGroupUsecase) *PodGroupService {
	return &PodGroupService{uc: uc}
}

func (s *PodGroupService) WorkloadMapping(ctx context.Context, req *pb.Empty) (*pb.WorkloadMap, error) {
	return &pb.WorkloadMap{
		WorkloadMap:         biz.WorkloadMap,
		PodGroupWorkloadMap: biz.PodGroupWorkloadMap,
	}, nil
}

func (s *PodGroupService) Describe(ctx context.Context, req *pb.DescribePodGroupReq) (*pb.PodGroupDescribe, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}
	vo := &biz.DescribeVO{}
	if err := Copy(vo, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	describe, err := s.uc.Describe(ctx, vo)
	if err != nil {
		return nil, err
	}

	return &pb.PodGroupDescribe{Describe: describe}, nil
}
