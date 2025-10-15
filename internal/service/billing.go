package service

import (
	"context"
	"time"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

const (
	billingDurationUnit = time.Minute
)

type BillingService struct {
	billing *biz.BillingUsecase
	pb.UnimplementedBillingServiceServer
}

func NewBillingService(billing *biz.BillingUsecase) *BillingService {
	return &BillingService{
		billing: billing,
	}
}

func (s *BillingService) Create(ctx context.Context, req *pb.CreateBillingReq) (*pb.Billing, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	bizBilling := &biz.Billing{}
	err := copier.CopyWithOption(bizBilling, req, multiConverterOption(int64ToDurationConverter(billingDurationUnit)))
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	billing, err := s.billing.Create(ctx, bizBilling)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Billing{}

	if err := copier.CopyWithOption(
		result,
		billing,
		multiConverterOption(timeToStrConverter(), durationToInt64Converter(billingDurationUnit)),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillingService) TotalCount(ctx context.Context, req *pb.BillingFilters) (*pb.Total, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListBillingParams{}
	if err := copier.Copy(param, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	total, err := s.billing.Total(ctx, param)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *BillingService) List(ctx context.Context, req *pb.BillingReq) (*pb.Billings, error) {
	filters := req.GetFilters()
	if filters == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	param := &biz.ListBillingParams{}
	if err := copier.Copy(param, filters); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	list, err := s.billing.List(ctx, param, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.Billings{List: []*pb.Billing{}}
	if err := copier.CopyWithOption(
		&result.List,
		list,
		multiConverterOption(timeToStrConverter(), durationToInt64Converter(billingDurationUnit)),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *BillingService) Detail(ctx context.Context, req *pb.UUID) (*pb.Billing, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	billing, err := s.billing.Detail(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.Billing{}
	if err := copier.CopyWithOption(
		result,
		billing,
		multiConverterOption(timeToStrConverter(), durationToInt64Converter(billingDurationUnit)),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}

func (s *BillingService) Change(ctx context.Context, req *pb.ChangeBillingReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}
	vo := &biz.ChangeBillingVO{}
	err := copier.CopyWithOption(vo, req, multiConverterOption(int64ToDurationConverter(billingDurationUnit)))
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	err = s.billing.Change(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return nil, nil
}

func (s *BillingService) Delete(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("uuid is empty")
	}
	err = s.billing.Delete(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *BillingService) Exist(ctx context.Context, req *pb.BillingExistReq) (*pb.BillingExistResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("req is empty")
	}

	params := &biz.ExistBillingParams{}
	err := copier.Copy(params, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	exist, err := s.billing.Exist(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.BillingExistResp{Exist: exist}, nil
}

func (s *BillingService) CreateModelBilling(ctx context.Context, req *pb.CreateModelBillingReq) (*pb.Empty, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	bizReq := &biz.CreateModelBillingReq{}
	err := copier.Copy(bizReq, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	err = s.billing.CreateModelBilling(ctx, bizReq)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return nil, nil
}

func (s *BillingService) ModelBillingExist(ctx context.Context, req *pb.ModelBillingExistReq) (*pb.BillingExistResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	params := &biz.ModelBillingExistReq{}
	err := copier.Copy(params, req)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	exist, err := s.billing.ModelBillingExist(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.BillingExistResp{Exist: exist}, nil
}
