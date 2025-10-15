package biz

import (
	"context"
	"testing"

	"nova/internal/kit"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type MockInstanceRepo struct {
	mock.Mock
}

func (m *MockInstanceRepo) Create(ctx context.Context, instance *Instance) error {
	args := m.Called(ctx, instance)
	return args.Error(0)
}

func (m *MockInstanceRepo) Get(ctx context.Context, id uuid.UUID) (*Instance, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Instance), args.Error(1)
}

func (m *MockInstanceRepo) Update(ctx context.Context, instance *Instance) error {
	args := m.Called(ctx, instance)
	return args.Error(0)
}

func (m *MockInstanceRepo) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockInstanceRepo) List(ctx context.Context, params *ListInstanceParams, page *kit.PageRequest) ([]*Instance, error) {
	args := m.Called(ctx, params, page)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Instance), args.Error(1)
}

func (m *MockInstanceRepo) Total(ctx context.Context, params *ListInstanceParams) (int, error) {
	args := m.Called(ctx, params)
	return args.Int(0), args.Error(1)
}

func (m *MockInstanceRepo) Exist(ctx context.Context, id uuid.UUID) (bool, error) {
	args := m.Called(ctx, id)
	return args.Bool(0), args.Error(1)
}

func (m *MockInstanceRepo) Detail(ctx context.Context, uuid uuid.UUID) (*Instance, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Instance), args.Error(1)
}

func (m *MockInstanceRepo) FindByName(ctx context.Context, namespace, name string) (*Instance, error) {
	args := m.Called(ctx, namespace, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Instance), args.Error(1)
}

func (m *MockInstanceRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

func (m *MockInstanceRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*Instance, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Instance), args.Error(1)
}

func (m *MockInstanceRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	args := m.Called(ctx, uuids)
	return args.Error(0)
}

func (m *MockInstanceRepo) DetailByName(ctx context.Context, name string) (*Instance, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Instance), args.Error(1)
}

func (m *MockInstanceRepo) GetStatusStatistics(ctx context.Context, params *StatusCountParams) ([]*StatusCount, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*StatusCount), args.Error(1)
}

type InstanceUsecaseSuite struct {
	suite.Suite
	mockRepo *MockInstanceRepo
}

func (s *InstanceUsecaseSuite) SetupTest() {
	s.mockRepo = new(MockInstanceRepo)
	// s.instanceUsecase = NewInstanceUsecase(s.mockRepo)
}

func TestInstanceServiceSuite(t *testing.T) {
	suite.Run(t, new(InstanceUsecaseSuite))
}
