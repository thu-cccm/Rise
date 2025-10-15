package service

import (
	"context"

	"nova/internal/biz"

	pb "nova/protos/nova/v1"
)

type SftpUserService struct {
	sftp *biz.SftpUsecase
	pb.UnimplementedSftpUserServiceServer
}

func NewSftpUserService(sftp *biz.SftpUsecase) *SftpUserService {
	return &SftpUserService{
		sftp: sftp,
	}
}

func (s *SftpUserService) Create(ctx context.Context, req *pb.CreateSftpReq) (*pb.SftpUser, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	vo := biz.CreateSftpVO{}
	if err := Copy(&vo, req); err != nil {
		return nil, pb.ErrorInvalidArgument("%s", err.Error())
	}
	sftp, err := s.sftp.Create(ctx, &vo)
	if err != nil {
		return nil, pb.ErrorDomainError("%s", err.Error())
	}
	result := &pb.SftpUser{}
	if err := Copy(result, sftp); err != nil {
		return nil, pb.ErrorTransformError("%s", err.Error())
	}
	return result, nil
}

func (s *SftpUserService) Update(ctx context.Context, req *pb.UpdateSftpReq) (*pb.SftpUser, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	vo := biz.UpdateSftpVO{}
	if err := Copy(&vo, req); err != nil {
		return nil, pb.ErrorInvalidArgument("%s", err.Error())
	}
	sftp, err := s.sftp.Update(ctx, &vo)
	if err != nil {
		return nil, pb.ErrorDomainError("%s", err.Error())
	}
	result := &pb.SftpUser{}
	if err := Copy(result, sftp); err != nil {
		return nil, pb.ErrorTransformError("%s", err.Error())
	}
	return result, nil
}

func (s *SftpUserService) ResetPassword(ctx context.Context, req *pb.Empty) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	if err := s.sftp.ResetPassword(ctx); err != nil {
		return nil, pb.ErrorDomainError("%s", err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *SftpUserService) Search(ctx context.Context, req *pb.Empty) (*pb.SftpUsers, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	sftps, err := s.sftp.Search(ctx)
	if err != nil {
		return nil, pb.ErrorDomainError("%s", err.Error())
	}
	result := &pb.SftpUsers{
		List: []*pb.SftpUser{},
	}
	if err := Copy(&result.List, sftps); err != nil {
		return nil, pb.ErrorTransformError("%s", err.Error())
	}
	return result, nil
}

func (s *SftpUserService) TotalCount(ctx context.Context, req *pb.Empty) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	total, err := s.sftp.TotalCount(ctx)
	if err != nil {
		return nil, pb.ErrorDomainError("%s", err.Error())
	}
	return &pb.Total{Total: int64(total)}, nil
}

func (s *SftpUserService) SecretInfo(ctx context.Context, req *pb.Empty) (*pb.SftpSecret, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	secret, err := s.sftp.SecretInfo(ctx)
	if err != nil {
		return nil, pb.ErrorDomainError("%s", err.Error())
	}
	result := &pb.SftpSecret{}
	if err := Copy(result, secret); err != nil {
		return nil, pb.ErrorTransformError("%s", err.Error())
	}
	return result, nil
}

func (s *SftpUserService) ListModelNames(ctx context.Context, req *pb.Empty) (*pb.ModelNames, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	modelNames, err := s.sftp.ListModelNames(ctx)
	if err != nil {
		return nil, pb.ErrorDomainError("%s", err.Error())
	}
	return &pb.ModelNames{List: modelNames}, nil
}
