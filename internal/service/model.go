package service

import (
	"context"
	"math"

	"nova/internal/biz"
	"nova/internal/kit"
	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type ModelService struct {
	uc *biz.ModelUsecase
	pb.UnimplementedModelServiceServer
}

func NewModelService(uc *biz.ModelUsecase) *ModelService {
	return &ModelService{uc: uc}
}

func (s *ModelService) Create(ctx context.Context, req *pb.CreateModelReq) (*pb.Model, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	params := &biz.CreateModelParams{}
	err := copier.CopyWithOption(params, req,
		multiConverterOption(
			strToTimeConverter(),
			pbStructToStructConverter[biz.ModelConfiguration](),
		),
	)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	err = s.uc.Create(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.Model{}

	model, err := s.uc.GetByName(ctx, &biz.GetModelByNameParams{Name: params.Name})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	if err := copier.CopyWithOption(result, model, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}

func (s *ModelService) Update(ctx context.Context, req *pb.UpdateModelReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	params := &biz.UpdateModelParams{}
	err := copier.CopyWithOption(params, req,
		multiConverterOption(
			strToTimeConverter(),
			pbStructToStructConverter[biz.ModelConfiguration](),
		),
	)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	err = s.uc.Update(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *ModelService) Delete(ctx context.Context, req *pb.DeleteModelReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.uc.Delete(ctx, uuid.MustParse(req.GetUuid()))
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *ModelService) Get(ctx context.Context, req *pb.GetModelReq) (*pb.Model, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	model, err := s.uc.Get(ctx, uuid.MustParse(req.GetUuid()))
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Model{}
	if err := copier.CopyWithOption(result, model,
		multiConverterOption(
			timeToStrConverter(),
			structToPbStructConverter[biz.ModelConfiguration](),
		),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}

func (s *ModelService) List(ctx context.Context, req *pb.ListModelReq) (*pb.Models, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	params := &biz.ListModelParams{}
	filters := req.GetFilters()
	if filters != nil {
		params.Name = filters.GetName()
		params.WorkspaceName = filters.GetWorkspaceName()
		params.ProjectName = filters.GetProjectName()
		params.Type = filters.GetType()
		params.IsEnabled = filters.GetIsEnabled()
		if filters.GetCategoryLabelIDs() != nil {
			for _, categoryLabelIDs := range filters.GetCategoryLabelIDs() {
				labelIDs := make([]int64, 0)
				for _, labelID := range categoryLabelIDs.GetLabelIDs() {
					labelIDs = append(labelIDs, labelID)
				}
				params.CategoryLabelIDs = append(params.CategoryLabelIDs, labelIDs)
			}
		}
	}
	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	models, err := s.uc.List(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Models{}
	if err := copier.CopyWithOption(&result.List, models, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}

func (s *ModelService) TotalCount(ctx context.Context, req *pb.ListModelFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	params := &biz.ListModelParams{
		Name:          req.GetName(),
		WorkspaceName: req.GetWorkspaceName(),
		ProjectName:   req.GetProjectName(),
		Type:          req.GetType(),
		IsEnabled:     req.GetIsEnabled(),
	}
	if req.GetCategoryLabelIDs() != nil {
		for _, categoryLabelIDs := range req.GetCategoryLabelIDs() {
			labelIDs := make([]int64, 0)
			for _, labelID := range categoryLabelIDs.GetLabelIDs() {
				labelIDs = append(labelIDs, labelID)
			}
			params.CategoryLabelIDs = append(params.CategoryLabelIDs, labelIDs)
		}
	}
	total, err := s.uc.Total(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Total{Total: int64(total)}, nil
}

func (s *ModelService) ListDeployedModels(ctx context.Context, req *pb.ListDeployedModelReq) (*pb.Inferences, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	bizFilters := &biz.DeployedModelFilters{}
	err := copier.Copy(bizFilters, filters)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	inferences, err := s.uc.ListDeployedModels(ctx, bizFilters, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	// 将每个 Inference 的 Edges.Image 的 Size 除以 1024*1024
	for _, inference := range inferences {
		if inference.Edges.Image != nil && inference.Edges.Image.Size > 0 {
			inference.Edges.Image.Size = int64(math.Max(1, float64(inference.Edges.Image.Size/(1024*1024))))
		}
	}

	result := &pb.Inferences{}
	if err := copier.CopyWithOption(&result.List, inferences, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}

func (s *ModelService) TotalCountDeployedModels(ctx context.Context, req *pb.InferenceFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}

	filters := &biz.DeployedModelFilters{}
	err := copier.CopyWithOption(filters, req, strTotimeOption())
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.uc.TotalCountDeployedModels(ctx, filters)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Total{Total: int64(total)}, nil
}

func (s *ModelService) Enabled(ctx context.Context, req *pb.EnabledModelReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.uc.Enabled(ctx, uuid.MustParse(req.GetUuid()))
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *ModelService) Disabled(ctx context.Context, req *pb.DisabledModelReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	err := s.uc.Disabled(ctx, uuid.MustParse(req.GetUuid()))
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *ModelService) GetManufacturerWithModels(ctx context.Context, empty *pb.Empty) (*pb.ManufacturerWithModelsResp, error) {
	manufacturerWithModels, err := s.uc.GetManufacturerWithModels(ctx)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.ManufacturerWithModelsResp{}
	if err := copier.Copy(&result.List, manufacturerWithModels); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}
