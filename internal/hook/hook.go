package hook

import (
	"context"
	"os"

	"nova/internal"
	"nova/internal/biz"
	"nova/internal/kit"

	"github.com/google/wire"
	"google.golang.org/grpc/metadata"
)

var ProviderSet = wire.NewSet(
	NewHock,
)

func NewHock(
	instanceUsecase *biz.InstanceUsecase,
	trainingJobUsecase *biz.TrainingJobUsecase,
	inferenceUsecase *biz.InferenceUsecase,
	cardUsecase *biz.CardUsecase,
	resourcePoolUsecase *biz.ResourcePoolUsecase,
	tracer *internal.Tracer,
) func(context.Context) error {
	return func(ctx context.Context) error {
		adminToken := os.Getenv("ADMIN_JWT_TOKEN")
		if adminToken != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "x-token", adminToken)
		}
		go instanceUsecase.SyncStatus(ctx)
		go trainingJobUsecase.SyncStatus(ctx)
		go inferenceUsecase.SyncStatus(ctx)
		go kit.InitWebSocket()
		go tracer.Run()
		return nil
	}
}
