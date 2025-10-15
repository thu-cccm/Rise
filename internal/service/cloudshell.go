package service

import (
	"context"

	"nova/internal/biz"

	pb "nova/protos/nova/v1"

	"github.com/jinzhu/copier"
)

type CloudShellService struct {
	usecase *biz.CloudShellUsecase
	pb.UnimplementedCloudShellServiceServer
}

func NewCloudShellService(usecase *biz.CloudShellUsecase) *CloudShellService {
	return &CloudShellService{
		usecase: usecase,
	}
}

func (s *CloudShellService) Reset(ctx context.Context, req *pb.ResetCloudShellReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	params := &biz.ResetCloudshellParams{}
	if err := copier.Copy(params, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	err := s.usecase.Reset(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}
