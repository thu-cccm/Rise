package service

import (
	"context"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type SecretService struct {
	secret *biz.SecretUsecase
	pb.UnimplementedSecretServiceServer
}

func NewSecretService(secret *biz.SecretUsecase) *SecretService {
	return &SecretService{
		secret: secret,
	}
}

func (s *SecretService) Create(ctx context.Context, req *pb.CreateSecretReq) (*pb.Secret, error) {
	bizSecret := &biz.Secret{}
	if err := copier.Copy(bizSecret, req); err != nil {
		return nil, pb.ErrorTransformError("%s", err.Error())
	}

	secret, err := s.secret.Create(ctx, bizSecret)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError("%s", err.Error())
	}

	result := &pb.Secret{}
	if err := copier.CopyWithOption(result, secret, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError("%s", err.Error())
	}
	return result, nil
}

func (s *SecretService) Detail(ctx context.Context, req *pb.UUID) (*pb.DetailSecret, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	secret, err := s.secret.Detail(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError("%s", err.Error())
	}

	result := &pb.DetailSecret{}
	if err := copier.CopyWithOption(result, secret, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError("%s", err.Error())
	}
	return result, nil
}

func (s *SecretService) Search(ctx context.Context, req *pb.SecretReq) (*pb.Secrets, error) {
	param := &biz.ListSecretParams{}
	if req.GetFilters() != nil {
		if err := copier.Copy(param, req.GetFilters()); err != nil {
			return nil, pb.ErrorTransformError("%s", err.Error())
		}
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.secret.List(ctx, param, page)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError("%s", err.Error())
	}

	result := &pb.Secrets{List: []*pb.Secret{}}
	if err := copier.CopyWithOption(&result.List, list, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError("%s", err.Error())
	}

	return result, nil
}

func (s *SecretService) TotalCount(ctx context.Context, req *pb.SecretFilters) (*pb.Total, error) {
	param := &biz.ListSecretParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError("%s", err.Error())
	}

	total, err := s.secret.TotalCount(ctx, param)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError("%s", err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *SecretService) Change(ctx context.Context, req *pb.ChangeSecretReq) (*pb.Empty, error) {
	vo := &biz.ChangeSecretVO{}
	if err := copier.Copy(vo, req); err != nil {
		return nil, pb.ErrorTransformError("%s", err.Error())
	}

	err := s.secret.Change(ctx, vo)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError("%s", err.Error())
	}

	return nil, nil
}

func (s *SecretService) Delete(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}

	err = s.secret.Delete(ctx, uuid)
	if err != nil {
		if pb.IsPermissionDenied(err) {
			return nil, pb.ErrorPermissionDenied("%s", err.Error())
		}
		return nil, pb.ErrorDomainError("%s", err.Error())
	}

	return nil, nil
}

func (s *SecretService) Exist(
	ctx context.Context,
	req *pb.ExistSecretReq,
) (*pb.ExistSecretResp, error) {
	param := &biz.ExistSecretParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError("%s", err.Error())
	}

	exist, err := s.secret.Exist(ctx, param)
	if err != nil {
		return nil, pb.ErrorDomainError("%s", err.Error())
	}
	return &pb.ExistSecretResp{Exist: exist}, nil
}
