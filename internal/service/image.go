package service

import (
	"context"

	"nova/internal/biz"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type ImageService struct {
	image *biz.ImageUsecase
	pb.UnimplementedImageServiceServer
}

func NewImageService(image *biz.ImageUsecase) *ImageService {
	return &ImageService{
		image: image,
	}
}

func (s *ImageService) CreateTenantImage(ctx context.Context, req *pb.CreateImageRequest) (*pb.Image, error) {
	image := &biz.Image{}
	err := copier.Copy(image, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	image.Type = biz.TenantImage
	img, err := s.image.CreateImage(ctx, image)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Image{}

	if err := copier.Copy(result, img); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ImageService) CreatePublicImage(ctx context.Context, req *pb.CreateImageRequest) (*pb.Image, error) {
	image := &biz.Image{}
	err := copier.Copy(image, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	image.Type = biz.PublicImage
	img, err := s.image.CreateImage(ctx, image)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Image{}

	if err := copier.Copy(result, img); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ImageService) ImageDetail(ctx context.Context, req *pb.ImageDetailReq) (*pb.Image, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	img, err := s.image.Detail(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Image{}

	if err := copier.CopyWithOption(result, img, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ImageService) ChangeImageName(ctx context.Context, req *pb.ChangeNameReq) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	vo := biz.ChangeImageNameVO{
		UUID: uuid,
		Name: req.GetName(),
	}
	err = s.image.ChangeImageName(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *ImageService) ChangeImageArch(ctx context.Context, req *pb.ChangeArchReq) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	vo := biz.ChangeImageArchVO{
		UUID: uuid,
		Arch: req.GetArch(),
	}
	err = s.image.ChangeImageArch(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *ImageService) ChangeImage(ctx context.Context, req *pb.ChangeImageReq) (*pb.Empty, error) {
	vo := biz.ChangeImageVO{}
	if err := copier.Copy(&vo, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	err := s.image.ChangeImage(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *ImageService) SyncImageDetail(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.image.SyncImageDetail(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *ImageService) DeleteImage(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.image.Delete(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *ImageService) Enabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.image.Enabled(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *ImageService) Disabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.image.Disabled(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

// TODO DELETE BEGIN

func (s *ImageService) DeletePublicImage(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.image.DeletePublicImage(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *ImageService) TenantImageDetail(ctx context.Context, req *pb.ImageDetailReq) (*pb.Image, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	img, err := s.image.Detail(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Image{}

	if err := copier.CopyWithOption(result, img, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *ImageService) TenantEnabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.image.TenantEnabled(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *ImageService) TenantDisabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.image.TenantDisabled(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *ImageService) DeleteTenantImage(ctx context.Context, req *pb.ImageDetailReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	vo := &biz.ImageVO{
		UUID:          uuid,
		WorkspaceName: req.WorkspaceName,
		Namespace:     req.Namespace,
	}
	err = s.image.DeleteTenantImage(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *ImageService) SyncTenantImageDetail(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.image.SyncTenantImageDetail(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *ImageService) ChangeTenantArch(ctx context.Context, req *pb.ChangeArchReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.image.ChangeTenantImageArch(ctx, uuid, req.Arch)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *ImageService) ChangeTenantImageName(ctx context.Context, req *pb.ChangeNameReq) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	vo := &biz.ImageVO{
		UUID:          uuid,
		WorkspaceName: req.WorkspaceName,
		Namespace:     req.Namespace,
	}
	err = s.image.ChangeTenantImageName(ctx, vo, req.Name)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

// TODO DELETE END
