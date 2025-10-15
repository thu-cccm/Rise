package biz

import (
	"context"
	"errors"
	"os"
	"testing"

	"nova/internal/constant"
	"nova/internal/kit/cerrors"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type MockCloudShellManager struct {
	mock.Mock
}

func (m *MockCloudShellManager) Reset(ctx context.Context, namespace, appName string) error {
	args := m.Called(ctx, namespace, appName)
	return args.Error(0)
}

type CloudShellUsecaseTestSuite struct {
	suite.Suite
	mockInstance   *MockInstanceRepo
	mockJob        *MockTrainingJobRepo
	mockCloudShell *MockCloudShellManager
	usecase        *CloudShellUsecase
	ctx            context.Context
}

func (s *CloudShellUsecaseTestSuite) SetupTest() {
	s.mockInstance = new(MockInstanceRepo)
	s.mockJob = new(MockTrainingJobRepo)
	s.mockCloudShell = new(MockCloudShellManager)
	s.usecase = &CloudShellUsecase{
		instance:    s.mockInstance,
		job:         s.mockJob,
		cloudshell:  s.mockCloudShell,
		handleError: cerrors.NewHandleError(log.DefaultLogger),
	}
	s.ctx = context.Background()
	os.Setenv("NAMESPACE", "test-namespace")
}

func (s *CloudShellUsecaseTestSuite) TearDownTest() {
	os.Unsetenv("NAMESPACE")
}

func (s *CloudShellUsecaseTestSuite) TestReset_SuccessInstance() {
	ownerUUID := uuid.New()
	instanceName := "test-instance"
	params := &ResetCloudshellParams{
		OwnerType: &wrappers.StringValue{Value: string(constant.TaskTypeInstance)},
		OwnerUUID: &wrappers.StringValue{Value: ownerUUID.String()},
	}

	instance := &Instance{Name: instanceName}
	s.mockInstance.On("Detail", s.ctx, ownerUUID).Return(instance, nil)
	s.mockCloudShell.On("Reset", s.ctx, "test-namespace", instanceName).Return(nil)

	err := s.usecase.Reset(s.ctx, params)

	assert.NoError(s.T(), err)
	s.mockInstance.AssertExpectations(s.T())
	s.mockCloudShell.AssertExpectations(s.T())
}

func (s *CloudShellUsecaseTestSuite) TestReset_SuccessTrainingJob() {
	ownerUUID := uuid.New()
	jobName := "test-job"
	params := &ResetCloudshellParams{
		OwnerType: &wrappers.StringValue{Value: string(constant.TaskTypeTrainingJob)},
		OwnerUUID: &wrappers.StringValue{Value: ownerUUID.String()},
	}

	job := &TrainingJob{Name: jobName}
	s.mockJob.On("Detail", s.ctx, ownerUUID).Return(job, nil)
	s.mockCloudShell.On("Reset", s.ctx, "test-namespace", jobName).Return(nil)

	err := s.usecase.Reset(s.ctx, params)

	assert.NoError(s.T(), err)
	s.mockJob.AssertExpectations(s.T())
	s.mockCloudShell.AssertExpectations(s.T())
}

func (s *CloudShellUsecaseTestSuite) TestReset_InvalidUUID() {
	params := &ResetCloudshellParams{
		OwnerType: &wrappers.StringValue{Value: string(constant.TaskTypeInstance)},
		OwnerUUID: &wrappers.StringValue{Value: "invalid-uuid"},
	}

	err := s.usecase.Reset(s.ctx, params)

	assert.Error(s.T(), err)
}

func (s *CloudShellUsecaseTestSuite) TestReset_MissingParams() {
	params := &ResetCloudshellParams{
		OwnerType: &wrappers.StringValue{Value: string(constant.TaskTypeInstance)},
		// Missing OwnerUUID
	}

	err := s.usecase.Reset(s.ctx, params)

	assert.Error(s.T(), err)
}

func (s *CloudShellUsecaseTestSuite) TestReset_CloudShellError() {
	ownerUUID := uuid.New()
	instanceName := "test-instance"
	params := &ResetCloudshellParams{
		OwnerType: &wrappers.StringValue{Value: string(constant.TaskTypeInstance)},
		OwnerUUID: &wrappers.StringValue{Value: ownerUUID.String()},
	}

	instance := &Instance{Name: instanceName}
	s.mockInstance.On("Detail", s.ctx, ownerUUID).Return(instance, nil)

	expectedErr := errors.New("cloudshell reset error")
	s.mockCloudShell.On("Reset", s.ctx, "test-namespace", instanceName).Return(expectedErr)

	err := s.usecase.Reset(s.ctx, params)

	assert.Error(s.T(), err)
	s.mockInstance.AssertExpectations(s.T())
	s.mockCloudShell.AssertExpectations(s.T())
}

func TestCloudShellUsecase(t *testing.T) {
	suite.Run(t, new(CloudShellUsecaseTestSuite))
}
