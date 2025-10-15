package server

import (
	"context"

	"nova/internal/conf"
	"nova/internal/kit/middleware/auth"
	"nova/internal/kit/middleware/header"
	"nova/internal/service"

	v1 "nova/protos/nova/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(c *conf.Bootstrap,
	dataStorage *service.DataStorageService,
	image *service.ImageService,
	registry *service.RegistryService,
	instance *service.InstanceService,
	flavor *service.FlavorService,
	repository *service.RepositoryService,
	quota *service.QuotaService,
	workspace *service.WorkspaceService,
	storageEngine *service.StorageEngineService,
	volcanoConfigmap *service.VolcanoConfigmapService,
	trainingJob *service.TrainingJobService,
	volcanoQueue *service.VolcanoQueueService,
	secret *service.SecretService,
	event *service.EventService,
	statusCondition *service.StatusConditionService,
	cloudShell *service.CloudShellService,
	resourcePool *service.ResourcePoolService,
	label *service.LabelService,
	recycle *service.RecycleService,
	recycleStrategy *service.RecycleStrategyService,
	setting *service.SettingService,
	billing *service.BillingService,
	billRecord *service.BillRecordService,
	inference *service.InferenceService,
	authService *service.AuthService,
	model *service.ModelService,
	modelBilling *service.ModelBillingService,
	project *service.ProjectService,
	sftp *service.SftpUserService,
	podGroup *service.PodGroupService,
	logger log.Logger,
) *grpc.Server {
	whiteMap := make(map[string]struct{})
	if c.Auth != nil && c.Auth.Whitelist != nil {
		for _, path := range c.Auth.Whitelist {
			whiteMap[path] = struct{}{}
		}
	}

	whiteListMatcher := func(ctx context.Context, operation string) bool {
		_, ok := whiteMap[operation]
		return !ok
	}

	opts := []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			tracing.Server(),
			validate.Validator(),
			selector.Server(
				auth.Auth(),
			).Match(whiteListMatcher).Build(),
			header.HeaderToMetadata(),
			// 所有请求日志
			// logging.Server(logger),
		),
	}
	if c.Server.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Server.Grpc.Network))
	}
	if c.Server.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Server.Grpc.Addr))
	}
	if c.Server.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Server.Grpc.Timeout.AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	v1.RegisterDataStorageServiceServer(srv, dataStorage)
	v1.RegisterImageServiceServer(srv, image)
	v1.RegisterRegistryServiceServer(srv, registry)
	v1.RegisterInstanceServiceServer(srv, instance)
	v1.RegisterFlavorServiceServer(srv, flavor)
	v1.RegisterRepositoryServiceServer(srv, repository)
	v1.RegisterQuotaServiceServer(srv, quota)
	v1.RegisterWorkspaceServiceServer(srv, workspace)
	v1.RegisterStorageEngineServiceServer(srv, storageEngine)
	v1.RegisterVolcanoConfigmapServiceServer(srv, volcanoConfigmap)
	v1.RegisterTrainingJobServiceServer(srv, trainingJob)
	v1.RegisterVolcanoQueueServiceServer(srv, volcanoQueue)
	v1.RegisterSecretServiceServer(srv, secret)
	v1.RegisterEventServiceServer(srv, event)
	v1.RegisterStatusConditionServiceServer(srv, statusCondition)
	v1.RegisterCloudShellServiceServer(srv, cloudShell)
	v1.RegisterResourcePoolServiceServer(srv, resourcePool)
	v1.RegisterLabelServiceServer(srv, label)
	v1.RegisterRecycleServiceServer(srv, recycle)
	v1.RegisterRecycleStrategyServiceServer(srv, recycleStrategy)
	v1.RegisterSettingServiceServer(srv, setting)
	v1.RegisterBillingServiceServer(srv, billing)
	v1.RegisterBillRecordServiceServer(srv, billRecord)
	v1.RegisterInferenceServiceServer(srv, inference)
	v1.RegisterAuthServiceServer(srv, authService)
	v1.RegisterModelServiceServer(srv, model)
	v1.RegisterModelBillingServiceServer(srv, modelBilling)
	v1.RegisterProjectServiceServer(srv, project)
	v1.RegisterSftpUserServiceServer(srv, sftp)
	v1.RegisterPodGroupServiceServer(srv, podGroup)
	return srv
}
