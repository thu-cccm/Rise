package service

import (
	"context"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

var swrEndpoints = pb.SWREndpoints{
	Endpoints: []*pb.SWREndpoint{
		{
			Name:     "中国-香港",
			Region:   "ap-southeast-1",
			Endpoint: "https://swr-api.ap-southeast-1.myhuaweicloud.com",
		},
		{
			Name:     "华东-上海二",
			Region:   "cn-east-2",
			Endpoint: "https://swr-api.cn-east-2.myhuaweicloud.com",
		},
		{
			Name:     "华东-上海一",
			Region:   "cn-east-3",
			Endpoint: "https://swr-api.cn-east-3.myhuaweicloud.com",
		},
		{
			Name:     "华北-北京一",
			Region:   "cn-north-1",
			Endpoint: "https://swr-api.cn-north-1.myhuaweicloud.com",
		},
		{
			Name:     "华北-乌兰察布-汽车一",
			Region:   "cn-north-11",
			Endpoint: "https://swr-api.cn-north-11.myhuaweicloud.com",
		},
		{
			Name:     "华北-北京二",
			Region:   "cn-north-2",
			Endpoint: "https://swr-api.cn-north-2.myhuaweicloud.com",
		},
		{
			Name:     "华北-北京四",
			Region:   "cn-north-4",
			Endpoint: "https://swr-api.cn-north-4.myhuaweicloud.com",
		},
		{
			Name:     "华北-乌兰察布一",
			Region:   "cn-north-9",
			Endpoint: "https://swr-api.cn-north-9.myhuaweicloud.com",
		},
		{
			Name:     "华南-广州",
			Region:   "cn-south-1",
			Endpoint: "https://swr-api.cn-south-1.myhuaweicloud.com",
		},
		{
			Name:     "华南-深圳",
			Region:   "cn-south-2",
			Endpoint: "https://swr-api.cn-south-2.myhuaweicloud.com",
		},
		{
			Name:     "西南-贵阳一",
			Region:   "cn-southwest-2",
			Endpoint: "https://swr-api.cn-southwest-2.myhuaweicloud.com",
		},
	},
}

type RegistryService struct {
	registry *biz.RegistryUsecase
	pb.UnimplementedRegistryServiceServer
}

func NewRegistryService(registry *biz.RegistryUsecase) *RegistryService {
	return &RegistryService{
		registry: registry,
	}
}

func (s *RegistryService) ListSWREndpoints(ctx context.Context, req *pb.Empty) (*pb.SWREndpoints, error) {
	return &swrEndpoints, nil
}

func (s *RegistryService) Create(ctx context.Context, req *pb.CreateRegistryReq) (*pb.Registry, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	registry := &biz.Registry{}
	err := copier.Copy(registry, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	if registry.Type == "" {
		registry.Type = biz.RegistryTypeHarbor
	}
	img, err := s.registry.Create(ctx, registry)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Registry{}

	if err := copier.Copy(result, img); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *RegistryService) ChangeBaseInfo(ctx context.Context, req *pb.RegistryBaseInfoReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	vo := &biz.RegistryBaseInfoVo{
		UUID:               uuid,
		Name:               req.GetName(),
		Domain:             req.GetDomain(),
		IsEnabled:          req.GetIsEnabled(),
		InsecureSkipVerify: req.GetInsecureSkipVerify(),
	}
	err = s.registry.ChangeBaseInfo(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *RegistryService) TotalCount(ctx context.Context, req *pb.RegistryFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListRegistryParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.registry.Total(ctx, param)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *RegistryService) List(ctx context.Context, req *pb.RegistryReq) (*pb.Registries, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListRegistryParams{}
	if err := copier.Copy(param, filters); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.registry.List(ctx, param, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.Registries{List: []*pb.Registry{}}

	if err := copier.CopyWithOption(&result.List, list, timeToStrOption()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *RegistryService) Delete(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.registry.Delete(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *RegistryService) Exist(ctx context.Context, req *pb.ExistRegistryReq) (*pb.ExistRegistryResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("request is empty")
	}
	exist, err := s.registry.Exist(ctx, &biz.ExistRegistryParams{Name: req.GetName()})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.ExistRegistryResp{Exist: exist}, nil
}

func (s *RegistryService) ListProject(ctx context.Context, req *pb.ListProjectReq) (*pb.ListProjectResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("request is empty")
	}

	param := &biz.ListProjectParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	projects, err := s.registry.ListProject(ctx, param)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.ListProjectResp{ProjectNames: projects}, nil
}

func (s *RegistryService) ListRepository(ctx context.Context, req *pb.ListRepositoryReq) (*pb.ListRepositoryResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("request is empty")
	}

	param := &biz.ListOCIRepositoryParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	repositoryNames, err := s.registry.ListRepository(ctx, param)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.ListRepositoryResp{RepositoryNames: repositoryNames}, nil
}
