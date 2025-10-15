package biz

import (
	"context"
	"errors"
	"testing"
	"time"

	"nova/internal"
	"nova/internal/conf"
	"nova/internal/constant"
	"nova/internal/kit"

	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type MockEventRepo struct {
	mock.Mock
}

func (m *MockEventRepo) Upsert(ctx context.Context, event *Event) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockEventRepo) List(ctx context.Context, params *ListEventParams, page *kit.PageRequest) ([]*Event, error) {
	args := m.Called(ctx, params, page)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Event), args.Error(1)
}

func (m *MockEventRepo) Total(ctx context.Context, params *ListEventParams) (int, error) {
	args := m.Called(ctx, params)
	return args.Int(0), args.Error(1)
}

func (m *MockEventRepo) ListObjectKinds(ctx context.Context, params *ListObjectKindsParams) ([]*ObjectKind, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]*ObjectKind), args.Error(1)
}

func (m *MockEventRepo) ListObjectNames(ctx context.Context, params *ListObjectNamesParams) ([]string, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockEventRepo) ListReasons(ctx context.Context, params *ListReasonsParams) ([]string, error) {
	args := m.Called(ctx, params)
	return args.Get(0).([]string), args.Error(1)
}

type EventUsecaseSuite struct {
	suite.Suite
	mockRepo            *MockEventRepo
	mockInstanceRepo    *MockInstanceRepo
	mockTrainingJobRepo *MockTrainingJobRepo
	eventUsecase        *EventUsecase
}

func (s *EventUsecaseSuite) SetupTest() {
	logger := internal.NewLogger(&conf.Bootstrap{})
	s.mockRepo = new(MockEventRepo)
	s.mockInstanceRepo = new(MockInstanceRepo)
	s.mockTrainingJobRepo = new(MockTrainingJobRepo)
	s.eventUsecase = NewEventUsecase(s.mockRepo, s.mockInstanceRepo, nil, s.mockTrainingJobRepo, logger)
}

// 执行测试套件
func TestEventServiceSuite(t *testing.T) {
	suite.Run(t, new(EventUsecaseSuite))
}

func (s *EventUsecaseSuite) TestUpsert() {
	ctx := context.Background()
	testUUID := uuid.New().String()
	now := time.Now()

	event := &Event{
		UUID:            uuid.New().String(),
		OwnerType:       string(constant.TaskTypeTrainingJob),
		OwnerUUID:       testUUID,
		ObjectKind:      "Pod",
		ObjectName:      "test-pod",
		Count:           1,
		FirstTimestamp:  now,
		LastTimestamp:   now,
		Type:            "Normal",
		Reason:          "Created",
		Message:         "Created pod",
		SourceComponent: "kubelet",
	}

	s.Run("success with training job", func() {
		parsedUUID, _ := uuid.Parse(testUUID)
		s.mockTrainingJobRepo.On("Exist", ctx, parsedUUID).Return(true, nil).Once()
		s.mockRepo.On("Upsert", ctx, event).Return(nil).Once()

		err := s.eventUsecase.Upsert(ctx, event)

		assert.NoError(s.T(), err)
		s.mockTrainingJobRepo.AssertExpectations(s.T())
		s.mockRepo.AssertExpectations(s.T())
	})

	s.Run("success with instance", func() {
		event.OwnerType = string(constant.TaskTypeInstance)
		parsedUUID, _ := uuid.Parse(testUUID)
		s.mockInstanceRepo.On("Exist", ctx, parsedUUID).Return(true, nil).Once()
		s.mockRepo.On("Upsert", ctx, event).Return(nil).Once()

		err := s.eventUsecase.Upsert(ctx, event)

		assert.NoError(s.T(), err)
		s.mockInstanceRepo.AssertExpectations(s.T())
		s.mockRepo.AssertExpectations(s.T())
	})

	s.Run("empty owner type", func() {
		event.OwnerType = ""

		err := s.eventUsecase.Upsert(ctx, event)

		assert.Error(s.T(), err)
	})

	s.Run("empty owner uuid", func() {
		event.OwnerType = string(constant.TaskTypeTrainingJob)
		event.OwnerUUID = ""

		err := s.eventUsecase.Upsert(ctx, event)

		assert.Error(s.T(), err)
	})

	s.Run("invalid uuid", func() {
		event.OwnerType = string(constant.TaskTypeTrainingJob)
		event.OwnerUUID = "invalid-uuid"

		err := s.eventUsecase.Upsert(ctx, event)

		assert.Error(s.T(), err)
	})

	s.Run("training job not found", func() {
		event.OwnerType = string(constant.TaskTypeTrainingJob)
		event.OwnerUUID = testUUID
		parsedUUID, _ := uuid.Parse(testUUID)
		s.mockTrainingJobRepo.On("Exist", ctx, parsedUUID).Return(false, nil).Once()

		err := s.eventUsecase.Upsert(ctx, event)

		assert.Error(s.T(), err)
		s.mockTrainingJobRepo.AssertExpectations(s.T())
	})

	s.Run("instance not found", func() {
		event.OwnerType = string(constant.TaskTypeInstance)
		event.OwnerUUID = testUUID
		parsedUUID, _ := uuid.Parse(testUUID)
		s.mockInstanceRepo.On("Exist", ctx, parsedUUID).Return(false, nil).Once()

		err := s.eventUsecase.Upsert(ctx, event)

		assert.Error(s.T(), err)
		s.mockInstanceRepo.AssertExpectations(s.T())
	})

	s.Run("repo error", func() {
		event.OwnerType = string(constant.TaskTypeTrainingJob)
		event.OwnerUUID = testUUID
		parsedUUID, _ := uuid.Parse(testUUID)
		s.mockTrainingJobRepo.On("Exist", ctx, parsedUUID).Return(true, nil).Once()
		s.mockRepo.On("Upsert", ctx, event).Return(errors.New("upsert error")).Once()

		err := s.eventUsecase.Upsert(ctx, event)

		assert.Error(s.T(), err)
		s.mockTrainingJobRepo.AssertExpectations(s.T())
		s.mockRepo.AssertExpectations(s.T())
	})
}

func (s *EventUsecaseSuite) TestList() {
	ctx := context.Background()
	params := &ListEventParams{
		OwnerType: &wrappers.StringValue{Value: string(constant.TaskTypeTrainingJob)},
		OwnerUUID: &wrappers.StringValue{Value: uuid.New().String()},
	}
	page := &kit.PageRequest{
		PageSize: 10,
	}

	s.Run("success", func() {
		expected := []*Event{
			{
				UUID:            uuid.New().String(),
				OwnerType:       string(constant.TaskTypeTrainingJob),
				OwnerUUID:       uuid.New().String(),
				ObjectKind:      "Pod",
				ObjectName:      "test-pod-1",
				Count:           1,
				FirstTimestamp:  time.Now(),
				LastTimestamp:   time.Now(),
				Type:            "Normal",
				Reason:          "Created",
				Message:         "Created pod",
				SourceComponent: "kubelet",
			},
			{
				UUID:            uuid.New().String(),
				OwnerType:       string(constant.TaskTypeTrainingJob),
				OwnerUUID:       uuid.New().String(),
				ObjectKind:      "Pod",
				ObjectName:      "test-pod-2",
				Count:           2,
				FirstTimestamp:  time.Now(),
				LastTimestamp:   time.Now(),
				Type:            "Warning",
				Reason:          "Failed",
				Message:         "Failed to start pod",
				SourceComponent: "kubelet",
			},
		}
		s.mockRepo.On("List", ctx, params, page).Return(expected, nil).Once()

		result, err := s.eventUsecase.List(ctx, params, page)

		assert.NoError(s.T(), err)
		assert.Equal(s.T(), expected, result)
		s.mockRepo.AssertExpectations(s.T())
	})

	s.Run("error", func() {
		s.mockRepo.On("List", ctx, params, page).Return(nil, errors.New("list error")).Once()

		result, err := s.eventUsecase.List(ctx, params, page)

		assert.Error(s.T(), err)
		assert.Nil(s.T(), result)
		s.mockRepo.AssertExpectations(s.T())
	})
}

func (s *EventUsecaseSuite) TestTotal() {
	ctx := context.Background()
	params := &ListEventParams{
		OwnerType: &wrappers.StringValue{Value: string(constant.TaskTypeTrainingJob)},
		OwnerUUID: &wrappers.StringValue{Value: uuid.New().String()},
	}

	s.Run("success", func() {
		s.mockRepo.On("Total", ctx, params).Return(5, nil).Once()

		result, err := s.eventUsecase.Total(ctx, params)

		assert.NoError(s.T(), err)
		assert.Equal(s.T(), 5, result)
		s.mockRepo.AssertExpectations(s.T())
	})

	s.Run("error", func() {
		s.mockRepo.On("Total", ctx, params).Return(0, errors.New("total error")).Once()

		result, err := s.eventUsecase.Total(ctx, params)

		assert.Error(s.T(), err)
		assert.Equal(s.T(), 0, result)
		s.mockRepo.AssertExpectations(s.T())
	})
}
