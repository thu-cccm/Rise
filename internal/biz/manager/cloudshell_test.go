package manager

import (
	"context"
	"errors"
	"testing"

	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	cloudshellv1alpha1 "github.com/cloudtty/cloudtty/pkg/apis/cloudshell/v1alpha1"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
	ctrl "sigs.k8s.io/controller-runtime/pkg/client"
)

// MockK8sClient mocks the controller-runtime Client
type MockK8sClient struct {
	mock.Mock
	ctrl.Client
}

func (m *MockK8sClient) List(ctx context.Context, list ctrl.ObjectList, opts ...ctrl.ListOption) error {
	args := m.Called(ctx, list, opts)
	return args.Error(0)
}

func (m *MockK8sClient) Update(ctx context.Context, obj ctrl.Object, opts ...ctrl.UpdateOption) error {
	args := m.Called(ctx, obj, opts)
	return args.Error(0)
}

func (m *MockK8sClient) Scheme() *runtime.Scheme {
	args := m.Called()
	return args.Get(0).(*runtime.Scheme)
}

// MockIK8SClient mocks the IK8SClient interface
type MockIK8SClient struct {
	mock.Mock
	rpc.IK8SClient
}

func (m *MockIK8SClient) RuntimeClient() (ctrl.Client, error) {
	args := m.Called()
	// 检查第一个返回值是否为 nil，如果是则直接返回 nil
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	// 只有在第一个返回值不为 nil 时才进行类型转换
	return args.Get(0).(ctrl.Client), args.Error(1)
}

type CloudShellManagerTestSuite struct {
	suite.Suite
	mockK8sClient  *MockK8sClient
	mockIK8SClient *MockIK8SClient
	manager        CloudShellManagerInterface
	ctx            context.Context
	testData       struct {
		namespace  string
		appName    string
		cloudShell cloudshellv1alpha1.CloudShell
	}
}

func TestCloudShellManagerSuite(t *testing.T) {
	suite.Run(t, new(CloudShellManagerTestSuite))
}

func (s *CloudShellManagerTestSuite) SetupTest() {
	s.mockK8sClient = new(MockK8sClient)
	s.mockIK8SClient = new(MockIK8SClient)
	s.ctx = context.Background()

	scheme := runtime.NewScheme()
	cloudshellv1alpha1.AddToScheme(scheme)
	s.mockK8sClient.On("Scheme").Return(scheme).Maybe()

	// Setup the mock IK8SClient to return our mockK8sClient
	s.mockIK8SClient.On("RuntimeClient").Return(s.mockK8sClient, nil)

	s.manager = &CloudShellManager{
		handleError: cerrors.NewHandleError(log.DefaultLogger),
		k8sClient:   s.mockIK8SClient,
	}

	// Setup common test data
	s.testData.namespace = "test-namespace"
	s.testData.appName = "test-app"
	s.testData.cloudShell = cloudshellv1alpha1.CloudShell{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-cloudshell",
			Namespace: s.testData.namespace,
			Labels: map[string]string{
				taskv1.ManagedBy: s.testData.appName,
			},
		},
		Spec: cloudshellv1alpha1.CloudShellSpec{
			Cleanup: false,
		},
	}
}

func (s *CloudShellManagerTestSuite) setupCloudShellList() *cloudshellv1alpha1.CloudShellList {
	return &cloudshellv1alpha1.CloudShellList{
		Items: []cloudshellv1alpha1.CloudShell{s.testData.cloudShell},
	}
}

func (s *CloudShellManagerTestSuite) mockListSuccess() {
	cloudShells := s.setupCloudShellList()
	s.mockK8sClient.On("List", s.ctx, mock.AnythingOfType("*v1alpha1.CloudShellList"), mock.Anything).
		Run(func(args mock.Arguments) {
			list := args.Get(1).(*cloudshellv1alpha1.CloudShellList)
			*list = *cloudShells
		}).
		Return(nil)
}

func (s *CloudShellManagerTestSuite) TestReset_Success() {
	// Setup expectations
	s.mockListSuccess()
	s.mockK8sClient.On("Update", s.ctx, mock.AnythingOfType("*v1alpha1.CloudShell"), mock.Anything).
		Run(func(args mock.Arguments) {
			cloudShell := args.Get(1).(*cloudshellv1alpha1.CloudShell)
			assert.True(s.T(), cloudShell.Spec.Cleanup, "Cleanup should be toggled to true")
		}).
		Return(nil)

	// Execute the method
	err := s.manager.Reset(s.ctx, s.testData.namespace, s.testData.appName)

	// Assertions
	assert.NoError(s.T(), err)
}

func (s *CloudShellManagerTestSuite) TestReset_ListError() {
	expectedError := errors.New("list error")

	// Setup expectations
	s.mockK8sClient.On("List", s.ctx, mock.AnythingOfType("*v1alpha1.CloudShellList"), mock.Anything).
		Return(expectedError)

	// Execute the method
	err := s.manager.Reset(s.ctx, s.testData.namespace, s.testData.appName)

	// Assertions
	assert.Error(s.T(), err)
	assert.Contains(s.T(), err.Error(), expectedError.Error())
}

func (s *CloudShellManagerTestSuite) TestReset_UpdateError() {
	expectedError := errors.New("update error")

	// Setup expectations
	s.mockListSuccess()
	s.mockK8sClient.On("Update", s.ctx, mock.AnythingOfType("*v1alpha1.CloudShell"), mock.Anything).
		Return(expectedError)

	// Execute the method
	err := s.manager.Reset(s.ctx, s.testData.namespace, s.testData.appName)

	// Assertions
	assert.Error(s.T(), err)
	assert.Contains(s.T(), err.Error(), expectedError.Error())
}

func (s *CloudShellManagerTestSuite) TestReset_RuntimeClientError() {
	expectedError := errors.New("runtime client error")

	// 创建新的 mock 并设置预期调用
	errorMockIK8SClient := new(MockIK8SClient)
	// 明确设置返回 nil 和错误
	errorMockIK8SClient.On("RuntimeClient").Return(nil, expectedError).Once()

	// 创建新的 manager 实例，确保使用新的 mock
	errorManager := &CloudShellManager{
		handleError: cerrors.NewHandleError(log.DefaultLogger),
		k8sClient:   errorMockIK8SClient,
	}

	// 执行测试
	err := errorManager.Reset(s.ctx, s.testData.namespace, s.testData.appName)

	// 验证断言
	assert.Error(s.T(), err)
	assert.Contains(s.T(), err.Error(), expectedError.Error())

	// 验证 mock 调用
	errorMockIK8SClient.AssertExpectations(s.T())
}
