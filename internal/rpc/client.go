package rpc

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"nova/internal/conf"

	auc "nova/protos/auc/v1"
	vgpu "nova/protos/vgpu/v1"

	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	srcgrpc "google.golang.org/grpc"
	novanotebook "rise.io/novanotebook/generated/clientset/versioned"
	"sigs.k8s.io/controller-runtime/pkg/client/config"
	volcano "volcano.sh/apis/pkg/client/clientset/versioned"
)

// IRpcClient defines the interface for RPC client operations
type IRpcClient interface {
	INovaClient
	IAucClient
	IVgpuClient
}

type INovaClient interface {
	NovaNotebookClient() (*novanotebook.Clientset, error)
	NovaInferenceClient() (*novanotebook.Clientset, error)
	TrainingJobClient() (*novanotebook.Clientset, error)
	NovaTensorboardClient() (*novanotebook.Clientset, error)
	VolcanoClient() (*volcano.Clientset, error)
}

type IAucClient interface {
	ConfigMapService() (auc.ConfigMapServiceClient, error)
	EventMsgClient() (auc.EventMessageServiceClient, error)
	WorkspaceClient() (auc.WorkspaceServiceClient, error)
	ProjectClient() (auc.ProjectServiceClient, error)
	AuditLogClient() (auc.AuditLogServiceClient, error)
	ApiKeyClient() (auc.ApiKeyServiceClient, error)
	UserClient() (auc.UserServiceClient, error)
}

type IVgpuClient interface {
	VgpuTaskClient() (vgpu.TaskClient, error)
	VgpuPoolClient() (vgpu.PoolClient, error)
	VgpuNodeClient() (vgpu.NodeClient, error)
	VgpuTemplateClient() (vgpu.TemplateClient, error)
}

// RpcClient implements the IRpcClient interface
type RpcClient struct {
	ctx     context.Context
	config  *conf.Bootstrap
	connMap sync.Map
}

// NewClient creates a new RPC client with the given context and configuration
func NewClient(ctx context.Context, config *conf.Bootstrap) IRpcClient {
	client := &RpcClient{
		ctx:    ctx,
		config: config,
	}

	return client
}

// newConn creates a new gRPC connection to the specified target service
func (r *RpcClient) newConn(target string) error {
	var endpoint string

	endpoint = os.Getenv(fmt.Sprintf("%s_DEV", strings.ToUpper(target)))
	if endpoint == "" {
		endpoint = fmt.Sprintf("%s.%s.svc.cluster.local:9000", target, os.Getenv("NAMESPACE"))
	}

	conn, err := grpc.DialInsecure(
		context.Background(),
		grpc.WithEndpoint(endpoint),
		grpc.WithMiddleware(
			recovery.Recovery(),
			tracing.Client(),
		),
		grpc.WithTimeout(3*time.Second),
		grpc.WithOptions(srcgrpc.WithStatsHandler(&tracing.ClientHandler{})),
	)
	if err != nil {
		return err
	}
	r.connMap.Store(target, conn)
	go func(c *srcgrpc.ClientConn) {
		<-r.ctx.Done()
		c.Close()
	}(conn)

	return nil
}

// getConn retrieves an existing connection or creates a new one if it doesn't exist
func (r *RpcClient) getConn(target string) (*srcgrpc.ClientConn, error) {
	if _, ok := r.connMap.Load(target); !ok {
		err := r.newConn(target)
		if err != nil {
			return nil, err
		}
	}
	conn, _ := r.connMap.Load(target)

	return conn.(*srcgrpc.ClientConn), nil
}

// NovaNotebookClient returns a client for interacting with Nova Notebook resources
func (r *RpcClient) NovaNotebookClient() (*novanotebook.Clientset, error) {
	return novanotebook.NewForConfig(config.GetConfigOrDie())
}

// NovaInferenceClient returns a client for interacting with Nova Inference resources
func (r *RpcClient) NovaInferenceClient() (*novanotebook.Clientset, error) {
	return r.NovaNotebookClient()
}

// TrainingJobClient returns a client for interacting with training job resources
func (r *RpcClient) TrainingJobClient() (*novanotebook.Clientset, error) {
	return r.NovaNotebookClient()
}

// NovaTensorboardClient returns a client for interacting with Nova Tensorboard resources
func (r *RpcClient) NovaTensorboardClient() (*novanotebook.Clientset, error) {
	return r.NovaNotebookClient()
}

// VolcanoClient returns a client for interacting with Volcano resources
func (r *RpcClient) VolcanoClient() (*volcano.Clientset, error) {
	return volcano.NewForConfig(config.GetConfigOrDie())
}

// ConfigMapService returns a client for the ConfigMap service
func (c *RpcClient) ConfigMapService() (auc.ConfigMapServiceClient, error) {
	client, err := c.getConn("auc")
	if err != nil {
		return nil, err
	}
	return auc.NewConfigMapServiceClient(client), nil
}

// EventMsgClient returns a client for the Event Message service
func (c *RpcClient) EventMsgClient() (auc.EventMessageServiceClient, error) {
	client, err := c.getConn("auc")
	if err != nil {
		return nil, err
	}
	return auc.NewEventMessageServiceClient(client), nil
}

func (c *RpcClient) WorkspaceClient() (auc.WorkspaceServiceClient, error) {
	client, err := c.getConn("auc")
	if err != nil {
		return nil, err
	}
	return auc.NewWorkspaceServiceClient(client), nil
}

func (c *RpcClient) ProjectClient() (auc.ProjectServiceClient, error) {
	client, err := c.getConn("auc")
	if err != nil {
		return nil, err
	}
	return auc.NewProjectServiceClient(client), nil
}

func (c *RpcClient) AuditLogClient() (auc.AuditLogServiceClient, error) {
	client, err := c.getConn("auc")
	if err != nil {
		return nil, err
	}
	return auc.NewAuditLogServiceClient(client), nil
}

func (c *RpcClient) ApiKeyClient() (auc.ApiKeyServiceClient, error) {
	client, err := c.getConn("auc")
	if err != nil {
		return nil, err
	}
	return auc.NewApiKeyServiceClient(client), nil
}

func (c *RpcClient) UserClient() (auc.UserServiceClient, error) {
	client, err := c.getConn("auc")
	if err != nil {
		return nil, err
	}
	return auc.NewUserServiceClient(client), nil
}

// VgpuPoolClient returns a client for the VGPU Pool service
func (c *RpcClient) VgpuPoolClient() (vgpu.PoolClient, error) {
	conn, err := c.getConn("vgpu")
	if err != nil {
		return nil, err
	}
	return vgpu.NewPoolClient(conn), nil
}

// VgpuTaskClient returns a client for the VGPU Task service
func (c *RpcClient) VgpuTaskClient() (vgpu.TaskClient, error) {
	conn, err := c.getConn("vgpu")
	if err != nil {
		return nil, err
	}
	return vgpu.NewTaskClient(conn), nil
}

// VgpuNodeClient returns a client for the VGPU Node service
func (c *RpcClient) VgpuNodeClient() (vgpu.NodeClient, error) {
	conn, err := c.getConn("vgpu")
	if err != nil {
		return nil, err
	}
	return vgpu.NewNodeClient(conn), nil
}

func (c *RpcClient) VgpuTemplateClient() (vgpu.TemplateClient, error) {
	conn, err := c.getConn("vgpu")
	if err != nil {
		return nil, err
	}
	return vgpu.NewTemplateClient(conn), nil
}
