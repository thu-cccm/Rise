package service

import (
	"context"
	"errors"
	"time"

	"nova/internal/biz"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	auc "nova/protos/auc/v1"

	pb "nova/protos/nova/v1"

	"github.com/go-kratos/kratos/v2/log"
)

type RecycleService struct {
	uc          *biz.RecycleUsecase
	rpc         rpc.IRpcClient
	handleError *cerrors.HandleError
	pb.UnimplementedRecycleServiceServer
}

func NewRecycleService(uc *biz.RecycleUsecase, logger log.Logger, rpc rpc.IRpcClient) *RecycleService {
	return &RecycleService{
		uc:          uc,
		rpc:         rpc,
		handleError: cerrors.NewHandleError(logger),
	}
}

// RecycleResourcesByTime 删除指定时间之前的资源数据
// duration 为负数，表示删除多久之前的数据
// 例如：duration = -30 * 24 * time.Hour 表示删除30天前的数据
func (s *RecycleService) RecycleResources(ctx context.Context) error {
	client, err := s.rpc.ConfigMapService()
	if err != nil {
		return err
	}
	settings, err := client.Search(ctx, &auc.ConfigMapSearchRequest{})
	if err != nil {
		return err
	}
	duration := -30 * 24 * time.Hour // Default 30 days
	for _, setting := range settings.GetList() {
		if setting.Key != "RECYCLE_EXP_DAY" {
			continue
		}

		value := setting.Value
		if len(value) == 0 {
			continue
		}

		// Handle 'd' suffix (e.g. "30d")
		if value[len(value)-1] == 'd' {
			value = value[:len(value)-1] + "h"
		}

		// Parse duration
		parsedDuration, err := time.ParseDuration(value + "h")
		if err != nil {
			continue
		}

		duration = -parsedDuration * 24 * time.Hour
		break
	}

	if duration >= 0 {
		return s.handleError.ErrInvalidInput(ctx, errors.New("duration should be negative"))
	}

	err = s.uc.RecycleResourcesByTime(ctx, duration)
	if err != nil {
		return s.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (s *RecycleService) Recover(ctx context.Context, req *pb.RecycleBaseReq) (*pb.Empty, error) {
	vo := biz.RecycleBaseVO{}
	if err := Copy(&vo, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	err := s.uc.Recover(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Empty{}, nil
}

func (s *RecycleService) Cleanup(ctx context.Context, req *pb.RecycleBaseReq) (*pb.Empty, error) {
	vo := biz.RecycleBaseVO{}
	if err := Copy(&vo, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	err := s.uc.Cleanup(ctx, vo)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Empty{}, nil
}
