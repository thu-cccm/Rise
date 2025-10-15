package service

import (
	"context"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type LabelService struct {
	label *biz.LabelUsecase
	pb.UnimplementedLabelServiceServer
}

func NewLabelService(label *biz.LabelUsecase) *LabelService {
	return &LabelService{
		label: label,
	}
}

func (s *LabelService) Create(ctx context.Context, req *pb.CreateLabelReq) (*pb.Label, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	bizLabel := &biz.Label{}
	err := copier.Copy(bizLabel, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	label, err := s.label.Create(ctx, bizLabel)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Label{}

	if err := copier.Copy(result, label); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *LabelService) TotalCount(ctx context.Context, req *pb.LabelFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListLabelParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.label.TotalCount(ctx, param)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *LabelService) List(ctx context.Context, req *pb.LabelReq) (*pb.Labels, error) {
	filters := req.GetFilters()

	param := &biz.ListLabelParams{}
	if filters != nil {
		if err := copier.Copy(param, filters); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.label.List(ctx, param, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.Labels{List: []*pb.Label{}}
	if err := copier.CopyWithOption(&result.List, list, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *LabelService) Enabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	if err := s.label.Enabled(ctx, uuid); err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *LabelService) Disabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	if err := s.label.Disabled(ctx, uuid); err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *LabelService) ListCategories(ctx context.Context, req *pb.Empty) (*pb.Categories, error) {
	categories, err := s.label.ListCategories(ctx)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Categories{}
	if err := copier.Copy(&result.List, categories); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}
