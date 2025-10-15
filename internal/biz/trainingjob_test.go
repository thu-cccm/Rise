package biz

import (
	"context"
	"testing"

	"nova/internal/kit"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type MockTrainingJobRepo struct {
	mock.Mock
}

func (m *MockTrainingJobRepo) Create(ctx context.Context, trainingJob *TrainingJob) error {
	args := m.Called(ctx, trainingJob)
	return args.Error(0)
}

func (m *MockTrainingJobRepo) Update(ctx context.Context, trainingJob *TrainingJob) error {
	args := m.Called(ctx, trainingJob)
	return args.Error(0)
}

func (m *MockTrainingJobRepo) Detail(ctx context.Context, uuid uuid.UUID) (*TrainingJob, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*TrainingJob), args.Error(1)
}

func (m *MockTrainingJobRepo) FindByName(ctx context.Context, namespace, name string) (*TrainingJob, error) {
	args := m.Called(ctx, namespace, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*TrainingJob), args.Error(1)
}

func (m *MockTrainingJobRepo) Total(ctx context.Context, params *ListTrainingJobParams) (int, error) {
	args := m.Called(ctx, params)
	return args.Int(0), args.Error(1)
}

func (m *MockTrainingJobRepo) List(ctx context.Context, params *ListTrainingJobParams, page *kit.PageRequest) ([]*TrainingJob, error) {
	args := m.Called(ctx, params, page)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*TrainingJob), args.Error(1)
}

func (m *MockTrainingJobRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	args := m.Called(ctx, uuid)
	return args.Bool(0), args.Error(1)
}

func (m *MockTrainingJobRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

func (m *MockTrainingJobRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

func (m *MockTrainingJobRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*TrainingJob, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*TrainingJob), args.Error(1)
}

func (m *MockTrainingJobRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	args := m.Called(ctx, uuids)
	return args.Error(0)
}

func (m *MockTrainingJobRepo) DetailByName(ctx context.Context, name string) (*TrainingJob, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*TrainingJob), args.Error(1)
}

func (m *MockTrainingJobRepo) GetStatusStatistics(ctx context.Context, params *StatusCountParams) ([]*StatusCount, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*StatusCount), args.Error(1)
}

type TrainingJobUsecaseSuite struct {
	suite.Suite
	mockRepo *MockTrainingJobRepo
}

func (s *TrainingJobUsecaseSuite) SetupTest() {
	s.mockRepo = new(MockTrainingJobRepo)
	// s.trainingJobUsecase = NewTrainingJobUsecase(s.mockRepo)
}

func TestTrainingJobServiceSuite(t *testing.T) {
	suite.Run(t, new(TrainingJobUsecaseSuite))
}
