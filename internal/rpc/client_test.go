package rpc

import (
	"context"
	"testing"

	"nova/internal/conf"

	promclient "github.com/prometheus-operator/prometheus-operator/pkg/client/versioned"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc"
	"k8s.io/client-go/kubernetes"
	novanotebook "rise.io/novanotebook/generated/clientset/versioned"
	ctrl "sigs.k8s.io/controller-runtime/pkg/client"
	volcano "volcano.sh/apis/pkg/client/clientset/versioned"

	auc "nova/protos/auc/v1"
	vgpu "nova/protos/vgpu/v1"
)

// MockClientConn is a mock of grpc.ClientConn
type MockClientConn struct {
	mock.Mock
}

func (m *MockClientConn) Close() error {
	args := m.Called()
	return args.Error(0)
}

// RpcClientTestSuite defines the test suite for RpcClient
type RpcClientTestSuite struct {
	suite.Suite
	ctx    context.Context
	config *conf.Bootstrap
	client *RpcClient
}

// SetupTest prepares the test environment before each test
func (s *RpcClientTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.config = &conf.Bootstrap{}
	s.client = &RpcClient{
		ctx:    s.ctx,
		config: s.config,
	}
}

// TestNewClient tests the NewClient function
func (s *RpcClientTestSuite) TestNewClient() {
	client := NewClient(s.ctx, s.config)

	s.NotNil(client)
	s.IsType(&RpcClient{}, client)
}

// TestClientMethods tests all client methods
func (s *RpcClientTestSuite) TestClientMethods() {
	_, err := s.client.NovaNotebookClient()
	s.Nil(err)

	_, err = s.client.TrainingJobClient()
	s.Nil(err)

	_, err = s.client.NovaTensorboardClient()
	s.Nil(err)

	_, err = s.client.VolcanoClient()
	s.Nil(err)

	// Test gRPC client methods
	_, err = s.client.ConfigMapService()
	s.Nil(err)

	_, err = s.client.EventMsgClient()
	s.Nil(err)

	_, err = s.client.WorkspaceClient()
	s.Nil(err)

	_, err = s.client.ProjectClient()
	s.Nil(err)

	_, err = s.client.VgpuTaskClient()
	s.Nil(err)

	_, err = s.client.VgpuPoolClient()
	s.Nil(err)

	_, err = s.client.VgpuNodeClient()
	s.Nil(err)
}

// TestRpcClientSuite runs the test suite
func TestRpcClientSuite(t *testing.T) {
	suite.Run(t, new(RpcClientTestSuite))
}

// MockRpcClient implements IRpcClient for testing
type MockRpcClient struct {
	mock.Mock
}

// Helper function to handle common mock return pattern
func returnMockResult[T any](args mock.Arguments) (T, error) {
	var zero T
	if args.Get(0) == nil {
		return zero, args.Error(1)
	}
	return args.Get(0).(T), args.Error(1)
}

func (m *MockRpcClient) K8SRuntimeClient() (ctrl.Client, error) {
	return returnMockResult[ctrl.Client](m.Called())
}

func (m *MockRpcClient) NovaNotebookClient() (*novanotebook.Clientset, error) {
	return returnMockResult[*novanotebook.Clientset](m.Called())
}

func (m *MockRpcClient) NovaInferenceClient() (*novanotebook.Clientset, error) {
	return returnMockResult[*novanotebook.Clientset](m.Called())
}

func (m *MockRpcClient) K8SClient() (*kubernetes.Clientset, error) {
	return returnMockResult[*kubernetes.Clientset](m.Called())
}

func (m *MockRpcClient) TrainingJobClient() (*novanotebook.Clientset, error) {
	return returnMockResult[*novanotebook.Clientset](m.Called())
}

func (m *MockRpcClient) NovaTensorboardClient() (*novanotebook.Clientset, error) {
	return returnMockResult[*novanotebook.Clientset](m.Called())
}

func (m *MockRpcClient) VolcanoClient() (*volcano.Clientset, error) {
	return returnMockResult[*volcano.Clientset](m.Called())
}

func (m *MockRpcClient) PromClient() (*promclient.Clientset, error) {
	return returnMockResult[*promclient.Clientset](m.Called())
}

func (m *MockRpcClient) ConfigMapService() (auc.ConfigMapServiceClient, error) {
	return returnMockResult[auc.ConfigMapServiceClient](m.Called())
}

func (m *MockRpcClient) EventMsgClient() (auc.EventMessageServiceClient, error) {
	return returnMockResult[auc.EventMessageServiceClient](m.Called())
}

func (m *MockRpcClient) WorkspaceClient() (auc.WorkspaceServiceClient, error) {
	return returnMockResult[auc.WorkspaceServiceClient](m.Called())
}

func (m *MockRpcClient) ProjectClient() (auc.ProjectServiceClient, error) {
	return returnMockResult[auc.ProjectServiceClient](m.Called())
}

func (m *MockRpcClient) UserClient() (auc.UserServiceClient, error) {
	return returnMockResult[auc.UserServiceClient](m.Called())
}

func (m *MockRpcClient) AuditLogClient() (auc.AuditLogServiceClient, error) {
	return returnMockResult[auc.AuditLogServiceClient](m.Called())
}

func (m *MockRpcClient) ApiKeyClient() (auc.ApiKeyServiceClient, error) {
	return returnMockResult[auc.ApiKeyServiceClient](m.Called())
}

func (m *MockRpcClient) VgpuTaskClient() (vgpu.TaskClient, error) {
	return returnMockResult[vgpu.TaskClient](m.Called())
}

func (m *MockRpcClient) VgpuPoolClient() (vgpu.PoolClient, error) {
	return returnMockResult[vgpu.PoolClient](m.Called())
}

func (m *MockRpcClient) VgpuNodeClient() (vgpu.NodeClient, error) {
	return returnMockResult[vgpu.NodeClient](m.Called())
}

func (m *MockRpcClient) VgpuTemplateClient() (vgpu.TemplateClient, error) {
	return returnMockResult[vgpu.TemplateClient](m.Called())
}

func (m *MockRpcClient) GetConn(target string) (*grpc.ClientConn, error) {
	return returnMockResult[*grpc.ClientConn](m.Called(target))
}
