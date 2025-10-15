package server

import (
	"context"
	"os"
	"sync"
	"time"

	"nova/internal/conf"
	"nova/internal/kit/middleware/auth"
	"nova/internal/kit/middleware/header"
	"nova/internal/rpc"
	"nova/internal/service"
	aucv1 "nova/protos/auc/v1"
	v1 "nova/protos/nova/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/go-kratos/swagger-api/openapiv2"
	"google.golang.org/grpc/metadata"
)

// NewHTTPServer new a HTTP server.
func NewHTTPServer(c *conf.Bootstrap,
	rpc rpc.IRpcClient,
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
) *http.Server {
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

	var twoFACache = &twoFAConfigCache{
		expiry:      1 * time.Minute,
		lastUpdated: time.Now().Add(-1 * time.Minute),
		rpc:         rpc,
	}

	twoFAConfigUpdateMiddleware := func() middleware.Middleware {
		return func(handler middleware.Handler) middleware.Handler {
			return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
				if twoFACache.IsExpired() {
					ctx = Later(ctx, func() {
						updateCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
						defer cancel()
						twoFACache.UpdateTwoFAConfigCache(updateCtx)
					})
				}
				return handler(ctx, req)
			}
		}
	}

	twoFAVerifyMatcher := func(ctx context.Context, operation string) bool {
		twoFACache.RLock()
		defer twoFACache.RUnlock()

		if !twoFACache.enabled {
			return false
		}
		for _, path := range twoFACache.verifyList {
			if path == operation {
				return true
			}
		}
		return false
	}

	opts := []http.ServerOption{
		http.Middleware(
			twoFAConfigUpdateMiddleware(),
			LaterMiddleware(),
			recovery.Recovery(),
			tracing.Server(),
			validate.Validator(),
			selector.Server(
				auth.Auth(),
			).Match(whiteListMatcher).Build(),
			selector.Server(
				auth.AuthTwoFA(),
			).Match(twoFAVerifyMatcher).Build(),
			header.HeaderToMetadata(),
			// 所有请求日志
			logging.Server(logger),
		),
	}
	if c.Server.Http.Network != "" {
		opts = append(opts, http.Network(c.Server.Http.Network))
	}
	if c.Server.Http.Addr != "" {
		opts = append(opts, http.Address(c.Server.Http.Addr))
	}
	if c.Server.Http.Timeout != nil {
		opts = append(opts, http.Timeout(c.Server.Http.Timeout.AsDuration()))
	}
	srv := http.NewServer(opts...)
	v1.RegisterDataStorageServiceHTTPServer(srv, dataStorage)
	v1.RegisterImageServiceHTTPServer(srv, image)
	v1.RegisterRegistryServiceHTTPServer(srv, registry)
	v1.RegisterInstanceServiceHTTPServer(srv, instance)
	v1.RegisterFlavorServiceHTTPServer(srv, flavor)
	v1.RegisterRepositoryServiceHTTPServer(srv, repository)
	v1.RegisterQuotaServiceHTTPServer(srv, quota)
	v1.RegisterWorkspaceServiceHTTPServer(srv, workspace)
	v1.RegisterStorageEngineServiceHTTPServer(srv, storageEngine)
	v1.RegisterVolcanoConfigmapServiceHTTPServer(srv, volcanoConfigmap)
	v1.RegisterTrainingJobServiceHTTPServer(srv, trainingJob)
	v1.RegisterVolcanoQueueServiceHTTPServer(srv, volcanoQueue)
	v1.RegisterSecretServiceHTTPServer(srv, secret)
	v1.RegisterEventServiceHTTPServer(srv, event)
	v1.RegisterStatusConditionServiceHTTPServer(srv, statusCondition)
	v1.RegisterCloudShellServiceHTTPServer(srv, cloudShell)
	v1.RegisterResourcePoolServiceHTTPServer(srv, resourcePool)
	v1.RegisterLabelServiceHTTPServer(srv, label)
	v1.RegisterRecycleServiceHTTPServer(srv, recycle)
	v1.RegisterRecycleStrategyServiceHTTPServer(srv, recycleStrategy)
	v1.RegisterSettingServiceHTTPServer(srv, setting)
	v1.RegisterBillingServiceHTTPServer(srv, billing)
	v1.RegisterBillRecordServiceHTTPServer(srv, billRecord)
	v1.RegisterInferenceServiceHTTPServer(srv, inference)
	v1.RegisterAuthServiceHTTPServer(srv, authService)
	v1.RegisterModelServiceHTTPServer(srv, model)
	v1.RegisterModelBillingServiceHTTPServer(srv, modelBilling)
	v1.RegisterProjectServiceHTTPServer(srv, project)
	v1.RegisterSftpUserServiceHTTPServer(srv, sftp)
	v1.RegisterPodGroupServiceHTTPServer(srv, podGroup)
	srv.HandlePrefix("/q/", openapiv2.NewHandler())
	srv.HandleFunc("/ws", service.WebSocketHandler)
	return srv
}

type twoFAConfigCache struct {
	sync.RWMutex
	enabled     bool
	verifyList  []string
	lastUpdated time.Time
	expiry      time.Duration
	rpc         rpc.IRpcClient
}

func (twoFACache *twoFAConfigCache) UpdateTwoFAConfigCache(ctx context.Context) error {
	adminToken := os.Getenv("ADMIN_JWT_TOKEN")
	if adminToken != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "x-token", adminToken)
	}

	hasEnabled := false
	configmap, err := twoFACache.rpc.ConfigMapService()
	if err != nil {
		return err
	}

	resp, err := configmap.GetTwoFAEnableList(ctx, &aucv1.Empty{})
	if err != nil {
		return err
	}
	for _, v := range resp.List {
		if v.IsEnabled != nil && v.IsEnabled.Value == true {
			hasEnabled = true
			break
		}
	}

	latestList, err := configmap.GetTwoFAVerifyList(ctx, &aucv1.Empty{})
	if err != nil {
		return err
	}

	twoFACache.Lock()
	defer twoFACache.Unlock()
	twoFACache.enabled = hasEnabled
	twoFACache.verifyList = latestList.Nova
	twoFACache.lastUpdated = time.Now()

	return nil
}

func (twoFACache *twoFAConfigCache) IsExpired() bool {
	twoFACache.RLock()
	defer twoFACache.RUnlock()
	return time.Since(twoFACache.lastUpdated) > twoFACache.expiry
}

type laterKey struct{}

func Later(ctx context.Context, task func()) context.Context {
	tasks, ok := ctx.Value(laterKey{}).([]func())
	if !ok {
		tasks = make([]func(), 0)
	}
	return context.WithValue(ctx, laterKey{}, append(tasks, task))
}

func RunLater(ctx context.Context) {
	tasks, ok := ctx.Value(laterKey{}).([]func())
	if !ok {
		return
	}
	for i := len(tasks) - 1; i >= 0; i-- {
		tasks[i]()
	}
}

func LaterMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			defer RunLater(ctx)
			return handler(ctx, req)
		}
	}
}
