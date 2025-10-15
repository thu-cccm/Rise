package rpc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc"

	auc "nova/protos/auc/v1"

	"github.com/stretchr/testify/suite"
)

// MockEventMessageServiceClient is a mock of EventMessageServiceClient interface
type MockEventMessageServiceClient struct {
	mock.Mock
}

// Create mocks the Create method
func (m *MockEventMessageServiceClient) Create(ctx context.Context, params *auc.CreateEventMessageParams, opts ...grpc.CallOption) (*auc.EventMessage, error) {
	args := m.Called(ctx, params, opts)
	return args.Get(0).(*auc.EventMessage), args.Error(1)
}

// Search mocks the Search method
func (m *MockEventMessageServiceClient) Search(ctx context.Context, in *auc.EventMessageSearchReq, opts ...grpc.CallOption) (*auc.EventMessages, error) {
	args := m.Called(ctx, in, opts)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*auc.EventMessages), args.Error(1)
}

// TotalCount mocks the TotalCount method
func (m *MockEventMessageServiceClient) TotalCount(ctx context.Context, in *auc.EventMessageTotalReq, opts ...grpc.CallOption) (*auc.Total, error) {
	args := m.Called(ctx, in, opts)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*auc.Total), args.Error(1)
}

// Received mocks the Received method
func (m *MockEventMessageServiceClient) Received(ctx context.Context, in *auc.ID, opts ...grpc.CallOption) (*auc.Empty, error) {
	args := m.Called(ctx, in, opts)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*auc.Empty), args.Error(1)
}

// ReadAll mocks the ReadAll method
func (m *MockEventMessageServiceClient) ReadAll(ctx context.Context, in *auc.ReadAllReq, opts ...grpc.CallOption) (*auc.Empty, error) {
	args := m.Called(ctx, in, opts)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*auc.Empty), args.Error(1)
}

type EventMessageSenderTestSuite struct {
	suite.Suite
	mockRpcClient   *MockRpcClient
	mockEventClient *MockEventMessageServiceClient
	sender          IEventMessageSender
	ctx             context.Context
	defaultTestCase struct {
		userName string
		title    string
		body     string
		href     string
	}
}

func TestEventMessageSenderSuite(t *testing.T) {
	suite.Run(t, new(EventMessageSenderTestSuite))
}

func (s *EventMessageSenderTestSuite) SetupTest() {
	s.mockRpcClient = new(MockRpcClient)
	s.mockEventClient = new(MockEventMessageServiceClient)
	s.sender = NewEventMessageSender(s.mockRpcClient)
	s.ctx = context.Background()

	// 设置默认测试数据
	s.defaultTestCase = struct {
		userName string
		title    string
		body     string
		href     string
	}{
		userName: "testUser",
		title:    "Test Title",
		body:     "Test Body",
		href:     "http://test.com",
	}

	// 设置通用的 mock
	s.mockRpcClient.On("EventMsgClient").Return(s.mockEventClient, nil)
}

func (s *EventMessageSenderTestSuite) TearDownTest() {
	s.mockRpcClient.AssertExpectations(s.T())
	s.mockEventClient.AssertExpectations(s.T())
}

func (s *EventMessageSenderTestSuite) TestToastWarning() {
	s.mockEventClient.On("Create",
		s.ctx,
		&auc.CreateEventMessageParams{
			ReceiverName: s.defaultTestCase.userName,
			Title:        s.defaultTestCase.title,
			Message: &auc.Message{
				Body: s.defaultTestCase.body,
				Href: s.defaultTestCase.href,
			},
			Status:    EVENT_STATUS_WARNING,
			EventType: EVENT_TYPE_TOAST,
		},
		mock.Anything,
	).Return(&auc.EventMessage{}, nil)

	err := s.sender.ToastWarning(
		s.ctx,
		s.defaultTestCase.userName,
		s.defaultTestCase.title,
		s.defaultTestCase.body,
		s.defaultTestCase.href,
	)

	assert.NoError(s.T(), err)
}

func (s *EventMessageSenderTestSuite) TestToastInfo() {
	s.mockEventClient.On("Create",
		s.ctx,
		&auc.CreateEventMessageParams{
			ReceiverName: s.defaultTestCase.userName,
			Title:        s.defaultTestCase.title,
			Message: &auc.Message{
				Body: s.defaultTestCase.body,
				Href: s.defaultTestCase.href,
			},
			Status:    EVENT_STATUS_INFO,
			EventType: EVENT_TYPE_TOAST,
		},
		mock.Anything,
	).Return(&auc.EventMessage{}, nil)

	err := s.sender.ToastInfo(
		s.ctx,
		s.defaultTestCase.userName,
		s.defaultTestCase.title,
		s.defaultTestCase.body,
		s.defaultTestCase.href,
	)

	assert.NoError(s.T(), err)
}

func (s *EventMessageSenderTestSuite) TestToastSuccess() {
	s.mockEventClient.On("Create",
		s.ctx,
		&auc.CreateEventMessageParams{
			ReceiverName: s.defaultTestCase.userName,
			Title:        s.defaultTestCase.title,
			Message: &auc.Message{
				Body: s.defaultTestCase.body,
				Href: s.defaultTestCase.href,
			},
			Status:    EVENT_STATUS_SUCCESS,
			EventType: EVENT_TYPE_TOAST,
		},
		mock.Anything,
	).Return(&auc.EventMessage{}, nil)

	err := s.sender.ToastSuccess(
		s.ctx,
		s.defaultTestCase.userName,
		s.defaultTestCase.title,
		s.defaultTestCase.body,
		s.defaultTestCase.href,
	)

	assert.NoError(s.T(), err)
}

func (s *EventMessageSenderTestSuite) TestToastError() {
	s.mockEventClient.On("Create",
		s.ctx,
		&auc.CreateEventMessageParams{
			ReceiverName: s.defaultTestCase.userName,
			Title:        s.defaultTestCase.title,
			Message: &auc.Message{
				Body: s.defaultTestCase.body,
				Href: s.defaultTestCase.href,
			},
			Status:    EVENT_STATUS_ERROR,
			EventType: EVENT_TYPE_TOAST,
		},
		mock.Anything,
	).Return(&auc.EventMessage{}, nil)

	err := s.sender.ToastError(
		s.ctx,
		s.defaultTestCase.userName,
		s.defaultTestCase.title,
		s.defaultTestCase.body,
		s.defaultTestCase.href,
	)

	assert.NoError(s.T(), err)
}
