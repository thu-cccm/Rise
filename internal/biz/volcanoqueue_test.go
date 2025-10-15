package biz

import (
	"context"
	"errors"
	"testing"

	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	v1 "k8s.io/api/core/v1"
	v1beta1 "volcano.sh/apis/pkg/apis/scheduling/v1beta1"
)

type MockVolcanoQueueRepo struct {
	mock.Mock
}

func (m *MockVolcanoQueueRepo) Create(ctx context.Context, bizVolcanoQueue *VolcanoQueue, workspaceNames []string) error {
	args := m.Called(ctx, bizVolcanoQueue, workspaceNames)
	return args.Error(0)
}

func (m *MockVolcanoQueueRepo) Update(ctx context.Context, bizVolcanoQueue *VolcanoQueue, workspaceNames []string) error {
	args := m.Called(ctx, bizVolcanoQueue, workspaceNames)
	return args.Error(0)
}

func (m *MockVolcanoQueueRepo) SyncStatus(ctx context.Context, queues *v1beta1.QueueList) error {
	args := m.Called(ctx, queues)
	return args.Error(0)
}

func (m *MockVolcanoQueueRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	args := m.Called(ctx, uuid)
	return args.Bool(0), args.Error(1)
}

func (m *MockVolcanoQueueRepo) Detail(ctx context.Context, uuid uuid.UUID) (*VolcanoQueue, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*VolcanoQueue), args.Error(1)
}

func (m *MockVolcanoQueueRepo) DetailByName(ctx context.Context, name string) (*VolcanoQueue, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*VolcanoQueue), args.Error(1)
}

func (m *MockVolcanoQueueRepo) List(ctx context.Context, params *ListVolcanoQueueParams, page *kit.PageRequest) ([]*VolcanoQueue, error) {
	args := m.Called(ctx, params, page)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*VolcanoQueue), args.Error(1)
}

func (m *MockVolcanoQueueRepo) Total(ctx context.Context, params *ListVolcanoQueueParams) (int, error) {
	args := m.Called(ctx, params)
	return args.Int(0), args.Error(1)
}

func (m *MockVolcanoQueueRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

func (m *MockVolcanoQueueRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

func (m *MockVolcanoQueueRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*VolcanoQueue, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*VolcanoQueue), args.Error(1)
}

func (m *MockVolcanoQueueRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	args := m.Called(ctx, uuids)
	return args.Error(0)
}

type MockVolcanoManager struct {
	mock.Mock
}

// ApplyConfigMap implements manager.VolcanoManagerInterface.
func (m *MockVolcanoManager) ApplyConfigMap(ctx context.Context, cm *v1.ConfigMap) error {
	panic("unimplemented")
}

// GetConfigMap implements manager.VolcanoManagerInterface.
func (m *MockVolcanoManager) GetConfigMap(ctx context.Context, name string, namespace string) (*v1.ConfigMap, error) {
	panic("unimplemented")
}

func (m *MockVolcanoManager) ApplyQueue(ctx context.Context, queue *v1beta1.Queue) error {
	args := m.Called(ctx, queue)
	return args.Error(0)
}

func (m *MockVolcanoManager) ListQueues(ctx context.Context) (*v1beta1.QueueList, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1beta1.QueueList), args.Error(1)
}

func (m *MockVolcanoManager) GetQueue(ctx context.Context, name string) (*v1beta1.Queue, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1beta1.Queue), args.Error(1)
}

func (m *MockVolcanoManager) DeleteQueue(ctx context.Context, name string) error {
	args := m.Called(ctx, name)
	return args.Error(0)
}

type VolcanoQueueUsecaseSuite struct {
	suite.Suite
	mockRepo            *MockVolcanoQueueRepo
	mockVolcanoManager  *MockVolcanoManager
	volcanoQueueUsecase *VolcanoQueueUsecase
}

func (s *VolcanoQueueUsecaseSuite) SetupTest() {
	s.mockRepo = new(MockVolcanoQueueRepo)
	s.mockVolcanoManager = new(MockVolcanoManager)
	s.volcanoQueueUsecase = NewVolcanoQueueUsecase(s.mockRepo, log.DefaultLogger, s.mockVolcanoManager)
}

// 执行测试套件
func TestUserServiceSuite(t *testing.T) {
	suite.Run(t, new(VolcanoQueueUsecaseSuite))
}

func (s *VolcanoQueueUsecaseSuite) TestCreate() {
	ctx := context.Background()
	testUUID := uuid.New()
	workspaceNames := []string{"workspace1", "workspace2"}

	volcanoQueue := &VolcanoQueue{
		Name:        "test-queue",
		AliasName:   "Test Queue",
		Reclaimable: true,
		Weight:      10,
		Creator:     "test-user",
	}

	s.Run("success", func() {
		s.mockRepo.On("Exist", ctx, mock.Anything).Return(false, nil).Once()
		s.mockVolcanoManager.On("ApplyQueue", ctx, mock.Anything).Return(nil).Once()
		s.mockRepo.On("Create", ctx, mock.Anything, workspaceNames).Return(nil).Once()
		s.mockRepo.On("Detail", ctx, mock.Anything).Return(&VolcanoQueue{
			ID:          1,
			UUID:        testUUID,
			Name:        volcanoQueue.Name,
			AliasName:   volcanoQueue.AliasName,
			Reclaimable: volcanoQueue.Reclaimable,
			Weight:      volcanoQueue.Weight,
			Creator:     volcanoQueue.Creator,
		}, nil).Once()

		result, err := s.volcanoQueueUsecase.Create(ctx, volcanoQueue, workspaceNames)

		assert.NoError(s.T(), err)
		assert.NotNil(s.T(), result)
		assert.Equal(s.T(), volcanoQueue.Name, result.Name)
		s.mockRepo.AssertExpectations(s.T())
		s.mockVolcanoManager.AssertExpectations(s.T())
	})

	s.Run("already exists", func() {
		s.mockRepo.On("Exist", ctx, mock.Anything).Return(true, nil).Once()

		result, err := s.volcanoQueueUsecase.Create(ctx, volcanoQueue, workspaceNames)

		assert.Error(s.T(), err)
		assert.Nil(s.T(), result)
		s.mockRepo.AssertExpectations(s.T())
	})

	s.Run("volcano manager error", func() {
		s.mockRepo.On("Exist", ctx, mock.Anything).Return(false, nil).Once()
		s.mockVolcanoManager.On("ApplyQueue", ctx, mock.Anything).Return(errors.New("volcano error")).Once()

		result, err := s.volcanoQueueUsecase.Create(ctx, volcanoQueue, workspaceNames)

		assert.Error(s.T(), err)
		assert.Nil(s.T(), result)
		s.mockRepo.AssertExpectations(s.T())
		s.mockVolcanoManager.AssertExpectations(s.T())
	})
}

func (s *VolcanoQueueUsecaseSuite) TestChange() {
	ctx := context.Background()
	testUUID := uuid.New()
	workspaceNames := []string{"workspace1", "workspace2"}

	changeVO := VolcanoQueueChangeVO{
		UUID:           testUUID,
		AliasName:      "Updated Queue",
		Reclaimable:    false,
		Weight:         20,
		WorkspaceNames: workspaceNames,
	}

	s.Run("success", func() {
		s.mockRepo.On("Detail", ctx, testUUID).Return(&VolcanoQueue{
			ID:          1,
			UUID:        testUUID,
			Name:        "test-queue",
			AliasName:   "Test Queue",
			Reclaimable: true,
			Weight:      10,
		}, nil).Once()
		s.mockVolcanoManager.On("ApplyQueue", ctx, mock.Anything).Return(nil).Once()
		s.mockRepo.On("Update", ctx, mock.Anything, workspaceNames).Return(nil).Once()

		err := s.volcanoQueueUsecase.Change(ctx, changeVO)

		assert.NoError(s.T(), err)
		s.mockRepo.AssertExpectations(s.T())
		s.mockVolcanoManager.AssertExpectations(s.T())
	})

	s.Run("detail error", func() {
		s.mockRepo.On("Detail", ctx, testUUID).Return(nil, errors.New("detail error")).Once()

		err := s.volcanoQueueUsecase.Change(ctx, changeVO)

		assert.Error(s.T(), err)
		s.mockRepo.AssertExpectations(s.T())
	})
}

func (s *VolcanoQueueUsecaseSuite) TestDetail() {
	ctx := context.Background()
	testUUID := uuid.New()

	s.Run("success", func() {
		expected := &VolcanoQueue{
			ID:          1,
			UUID:        testUUID,
			Name:        "test-queue",
			AliasName:   "Test Queue",
			Reclaimable: true,
			Weight:      10,
		}
		s.mockRepo.On("Detail", ctx, testUUID).Return(expected, nil).Once()

		result, err := s.volcanoQueueUsecase.Detail(ctx, testUUID)

		assert.NoError(s.T(), err)
		assert.Equal(s.T(), expected, result)
		s.mockRepo.AssertExpectations(s.T())
	})

	s.Run("error", func() {
		s.mockRepo.On("Detail", ctx, testUUID).Return(nil, errors.New("detail error")).Once()

		result, err := s.volcanoQueueUsecase.Detail(ctx, testUUID)

		assert.Error(s.T(), err)
		assert.Nil(s.T(), result)
		s.mockRepo.AssertExpectations(s.T())
	})
}

func (s *VolcanoQueueUsecaseSuite) TestList() {
	ctx := context.Background()
	params := &ListVolcanoQueueParams{
		Name: &wrappers.StringValue{Value: "test"},
	}
	page := &kit.PageRequest{
		PageSize: 10,
	}

	s.Run("success", func() {
		expected := []*VolcanoQueue{
			{
				ID:          1,
				UUID:        uuid.New(),
				Name:        "test-queue-1",
				AliasName:   "Test Queue 1",
				Reclaimable: true,
				Weight:      10,
			},
			{
				ID:          2,
				UUID:        uuid.New(),
				Name:        "test-queue-2",
				AliasName:   "Test Queue 2",
				Reclaimable: false,
				Weight:      20,
			},
		}
		s.mockRepo.On("List", ctx, params, page).Return(expected, nil).Once()

		result, err := s.volcanoQueueUsecase.List(ctx, params, page)

		assert.NoError(s.T(), err)
		assert.Equal(s.T(), expected, result)
		s.mockRepo.AssertExpectations(s.T())
	})

	s.Run("error", func() {
		s.mockRepo.On("List", ctx, params, page).Return(nil, errors.New("list error")).Once()

		result, err := s.volcanoQueueUsecase.List(ctx, params, page)

		assert.Error(s.T(), err)
		assert.Nil(s.T(), result)
		s.mockRepo.AssertExpectations(s.T())
	})
}

func (s *VolcanoQueueUsecaseSuite) TestTotal() {
	ctx := context.Background()
	params := &ListVolcanoQueueParams{
		Name: &wrappers.StringValue{Value: "test"},
	}

	s.Run("success", func() {
		s.mockRepo.On("Total", ctx, params).Return(5, nil).Once()

		result, err := s.volcanoQueueUsecase.Total(ctx, params)

		assert.NoError(s.T(), err)
		assert.Equal(s.T(), 5, result)
		s.mockRepo.AssertExpectations(s.T())
	})

	s.Run("error", func() {
		s.mockRepo.On("Total", ctx, params).Return(0, errors.New("total error")).Once()

		result, err := s.volcanoQueueUsecase.Total(ctx, params)

		assert.Error(s.T(), err)
		assert.Equal(s.T(), 0, result)
		s.mockRepo.AssertExpectations(s.T())
	})
}

func (s *VolcanoQueueUsecaseSuite) TestSyncAllStatus() {
	ctx := context.Background()
	queueList := &v1beta1.QueueList{}

	s.Run("success", func() {
		s.mockVolcanoManager.On("ListQueues", ctx).Return(queueList, nil).Once()
		s.mockRepo.On("SyncStatus", ctx, queueList).Return(nil).Once()

		err := s.volcanoQueueUsecase.SyncAllStatus(ctx)

		assert.NoError(s.T(), err)
		s.mockRepo.AssertExpectations(s.T())
		s.mockVolcanoManager.AssertExpectations(s.T())
	})

	s.Run("list queues error", func() {
		s.mockVolcanoManager.On("ListQueues", ctx).Return(nil, errors.New("list error")).Once()

		err := s.volcanoQueueUsecase.SyncAllStatus(ctx)

		assert.Error(s.T(), err)
		s.mockVolcanoManager.AssertExpectations(s.T())
	})
}

func (s *VolcanoQueueUsecaseSuite) TestSyncStatus() {
	ctx := context.Background()
	testUUID := uuid.New()
	queueName := "test-queue"

	s.Run("success", func() {
		volcanoQueue := &VolcanoQueue{
			ID:    1,
			UUID:  testUUID,
			Name:  queueName,
			Edges: VolcanoQueueEdges{VolcanoQueueWorkspaces: []*VolcanoQueueWorkspace{}},
		}
		queue := &v1beta1.Queue{}

		s.mockRepo.On("Detail", ctx, testUUID).Return(volcanoQueue, nil).Once()
		s.mockVolcanoManager.On("GetQueue", ctx, queueName).Return(queue, nil).Once()
		s.mockRepo.On("Update", ctx, mock.Anything, mock.Anything).Return(nil).Once()

		err := s.volcanoQueueUsecase.SyncStatus(ctx, testUUID)

		assert.NoError(s.T(), err)
		s.mockRepo.AssertExpectations(s.T())
		s.mockVolcanoManager.AssertExpectations(s.T())
	})

	s.Run("detail error", func() {
		s.mockRepo.On("Detail", ctx, testUUID).Return(nil, errors.New("detail error")).Once()

		err := s.volcanoQueueUsecase.SyncStatus(ctx, testUUID)

		assert.Error(s.T(), err)
		s.mockRepo.AssertExpectations(s.T())
	})
}

func (s *VolcanoQueueUsecaseSuite) TestDelete() {
	ctx := context.Background()
	testUUID := uuid.New()
	queueName := "test-queue"

	s.Run("success", func() {
		s.mockRepo.On("Exist", ctx, testUUID).Return(true, nil).Once()
		s.mockRepo.On("Detail", ctx, testUUID).Return(&VolcanoQueue{
			ID:   1,
			UUID: testUUID,
			Name: queueName,
		}, nil).Once()
		s.mockVolcanoManager.On("DeleteQueue", ctx, queueName).Return(nil).Once()
		s.mockRepo.On("Delete", ctx, testUUID).Return(nil).Once()

		err := s.volcanoQueueUsecase.Delete(ctx, testUUID)

		assert.NoError(s.T(), err)
		s.mockRepo.AssertExpectations(s.T())
		s.mockVolcanoManager.AssertExpectations(s.T())
	})

	s.Run("not found", func() {
		s.mockRepo.On("Exist", ctx, testUUID).Return(false, nil).Once()

		err := s.volcanoQueueUsecase.Delete(ctx, testUUID)

		assert.Error(s.T(), err)
		s.mockRepo.AssertExpectations(s.T())
	})

	s.Run("detail error", func() {
		s.mockRepo.On("Exist", ctx, testUUID).Return(true, nil).Once()
		s.mockRepo.On("Detail", ctx, testUUID).Return(nil, errors.New("detail error")).Once()

		err := s.volcanoQueueUsecase.Delete(ctx, testUUID)

		assert.Error(s.T(), err)
		s.mockRepo.AssertExpectations(s.T())
	})
}

func (s *VolcanoQueueUsecaseSuite) TestGenerateUUID() {
	volcanoQueue := &VolcanoQueue{
		Name: "test-queue",
	}

	uuid1 := s.volcanoQueueUsecase.GenerateUUID(volcanoQueue.Name)
	uuid2 := s.volcanoQueueUsecase.GenerateUUID(volcanoQueue.Name)

	assert.Equal(s.T(), uuid1, uuid2, "UUIDs should be deterministic for the same name")

	volcanoQueue.Name = "different-queue"
	uuid3 := s.volcanoQueueUsecase.GenerateUUID(volcanoQueue.Name)

	assert.NotEqual(s.T(), uuid1, uuid3, "UUIDs should be different for different names")
}
