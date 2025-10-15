package biz

import (
	"context"
	"testing"

	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

// MockLabelRepo is a mock implementation of LabelRepo
type MockLabelRepo struct {
	mock.Mock
}

func (m *MockLabelRepo) Create(ctx context.Context, label *Label) error {
	args := m.Called(ctx, label)
	return args.Error(0)
}

func (m *MockLabelRepo) Update(ctx context.Context, label *Label) error {
	args := m.Called(ctx, label)
	return args.Error(0)
}

func (m *MockLabelRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	args := m.Called(ctx, uuid)
	return args.Bool(0), args.Error(1)
}

func (m *MockLabelRepo) Detail(ctx context.Context, uuid uuid.UUID) (*Label, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Label), args.Error(1)
}

func (m *MockLabelRepo) Total(ctx context.Context, params *ListLabelParams) (int, error) {
	args := m.Called(ctx, params)
	return args.Int(0), args.Error(1)
}

func (m *MockLabelRepo) List(ctx context.Context, params *ListLabelParams, page *kit.PageRequest) ([]*Label, error) {
	args := m.Called(ctx, params, page)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Label), args.Error(1)
}

// LabelUsecaseSuite defines the test suite for LabelUsecase
type LabelUsecaseSuite struct {
	suite.Suite
	mockRepo     *MockLabelRepo
	labelUsecase *LabelUsecase
}

func (s *LabelUsecaseSuite) SetupTest() {
	s.mockRepo = new(MockLabelRepo)
	s.labelUsecase = NewLabelUsecase(s.mockRepo, log.DefaultLogger)
}

// Execute the test suite
func TestLabelServiceSuite(t *testing.T) {
	suite.Run(t, new(LabelUsecaseSuite))
}

func (s *LabelUsecaseSuite) TestCreate() {
	ctx := context.Background()

	// Test case 1: Create a valid label
	label := &Label{
		Name:     "test-label",
		Category: "environment",
	}

	expectedUUID := s.labelUsecase.GenerateUUID(label)

	s.mockRepo.On("Exist", ctx, expectedUUID).Return(false, nil).Once()
	s.mockRepo.On("Create", ctx, mock.MatchedBy(func(l *Label) bool {
		return l.UUID == expectedUUID && l.Name == label.Name && l.Category == label.Category
	})).Return(nil).Once()
	s.mockRepo.On("Detail", ctx, expectedUUID).Return(label, nil).Once()

	result, err := s.labelUsecase.Create(ctx, label)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(label.Name, result.Name)
	s.Equal(label.Category, result.Category)
	s.mockRepo.AssertExpectations(s.T())

	// Test case 2: Create a label that already exists
	s.mockRepo.On("Exist", ctx, expectedUUID).Return(true, nil).Once()

	result, err = s.labelUsecase.Create(ctx, label)

	s.Error(err)
	s.Nil(result)
	s.mockRepo.AssertExpectations(s.T())

	// Test case 3: Create with invalid input
	invalidLabel := &Label{
		Name:     "", // Invalid: empty name
		Category: "environment",
	}

	result, err = s.labelUsecase.Create(ctx, invalidLabel)

	s.Error(err)
	s.Nil(result)
}

func (s *LabelUsecaseSuite) TestUpdate() {
	ctx := context.Background()
	labelUUID := uuid.New()

	// Test case 1: Update successfully
	label := &Label{
		ID:       1,
		UUID:     labelUUID,
		Name:     "old-name",
		Category: "old-category",
	}

	updateVO := &UpdateLabelVO{
		UUID:     labelUUID,
		Name:     "new-name",
		Category: "new-category",
	}

	s.mockRepo.On("Detail", ctx, labelUUID).Return(label, nil).Once()
	s.mockRepo.On("Update", ctx, mock.MatchedBy(func(l *Label) bool {
		return l.Name == updateVO.Name && l.Category == updateVO.Category
	})).Return(nil).Once()

	result, err := s.labelUsecase.Update(ctx, updateVO)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(updateVO.Name, result.Name)
	s.Equal(updateVO.Category, result.Category)
	s.mockRepo.AssertExpectations(s.T())

	// Test case 2: Update with invalid input
	invalidVO := &UpdateLabelVO{
		UUID:     labelUUID,
		Name:     "", // Invalid: empty name
		Category: "new-category",
	}

	result, err = s.labelUsecase.Update(ctx, invalidVO)

	s.Error(err)
	s.Nil(result)
}

func (s *LabelUsecaseSuite) TestEnabled() {
	ctx := context.Background()
	labelUUID := uuid.New()

	// Test case 1: Enable a disabled label
	disabledLabel := &Label{
		ID:        1,
		UUID:      labelUUID,
		Name:      "test-label",
		Category:  "environment",
		IsEnabled: false,
	}

	s.mockRepo.On("Detail", ctx, labelUUID).Return(disabledLabel, nil).Once()
	s.mockRepo.On("Update", ctx, mock.MatchedBy(func(l *Label) bool {
		return l.IsEnabled == true
	})).Return(nil).Once()

	err := s.labelUsecase.Enabled(ctx, labelUUID)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())

	// Test case 2: Enable an already enabled label
	enabledLabel := &Label{
		ID:        1,
		UUID:      labelUUID,
		Name:      "test-label",
		Category:  "environment",
		IsEnabled: true,
	}

	s.mockRepo.On("Detail", ctx, labelUUID).Return(enabledLabel, nil).Once()

	err = s.labelUsecase.Enabled(ctx, labelUUID)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *LabelUsecaseSuite) TestDisabled() {
	ctx := context.Background()
	labelUUID := uuid.New()

	// Test case 1: Disable an enabled label
	enabledLabel := &Label{
		ID:        1,
		UUID:      labelUUID,
		Name:      "test-label",
		Category:  "environment",
		IsEnabled: true,
	}

	s.mockRepo.On("Detail", ctx, labelUUID).Return(enabledLabel, nil).Once()
	s.mockRepo.On("Update", ctx, mock.MatchedBy(func(l *Label) bool {
		return l.IsEnabled == false
	})).Return(nil).Once()

	err := s.labelUsecase.Disabled(ctx, labelUUID)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())

	// Test case 2: Disable an already disabled label
	disabledLabel := &Label{
		ID:        1,
		UUID:      labelUUID,
		Name:      "test-label",
		Category:  "environment",
		IsEnabled: false,
	}

	s.mockRepo.On("Detail", ctx, labelUUID).Return(disabledLabel, nil).Once()

	err = s.labelUsecase.Disabled(ctx, labelUUID)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *LabelUsecaseSuite) TestDetail() {
	ctx := context.Background()
	labelUUID := uuid.New()

	expectedLabel := &Label{
		ID:       1,
		UUID:     labelUUID,
		Name:     "test-label",
		Category: "environment",
	}

	s.mockRepo.On("Detail", ctx, labelUUID).Return(expectedLabel, nil).Once()

	label, err := s.labelUsecase.Detail(ctx, labelUUID)

	s.NoError(err)
	s.NotNil(label)
	s.Equal(expectedLabel.Name, label.Name)
	s.Equal(expectedLabel.Category, label.Category)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *LabelUsecaseSuite) TestList() {
	ctx := context.Background()

	params := &ListLabelParams{
		Name:      &wrappers.StringValue{Value: "test"},
		Category:  &wrappers.StringValue{Value: "env"},
		IsEnabled: &wrappers.BoolValue{Value: true},
	}

	page := &kit.PageRequest{
		PageSize: 10,
		Way:      &kit.PageRequest_PageNo{PageNo: 1},
	}

	expectedLabels := []*Label{
		{
			ID:       1,
			UUID:     uuid.New(),
			Name:     "test-label-1",
			Category: "environment",
		},
		{
			ID:       2,
			UUID:     uuid.New(),
			Name:     "test-label-2",
			Category: "environment",
		},
	}

	s.mockRepo.On("List", ctx, params, page).Return(expectedLabels, nil).Once()

	labels, err := s.labelUsecase.List(ctx, params, page)

	s.NoError(err)
	s.NotNil(labels)
	s.Len(labels, 2)
	s.Equal(expectedLabels[0].Name, labels[0].Name)
	s.Equal(expectedLabels[1].Name, labels[1].Name)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *LabelUsecaseSuite) TestTotalCount() {
	ctx := context.Background()

	params := &ListLabelParams{
		Name:      &wrappers.StringValue{Value: "test"},
		Category:  &wrappers.StringValue{Value: "image"},
		IsEnabled: &wrappers.BoolValue{Value: true},
	}

	expectedTotal := 5

	s.mockRepo.On("Total", ctx, params).Return(expectedTotal, nil).Once()

	total, err := s.labelUsecase.TotalCount(ctx, params)

	s.NoError(err)
	s.Equal(expectedTotal, total)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *LabelUsecaseSuite) TestListIDsByUUIDs() {
	ctx := context.Background()

	uuids := []string{
		uuid.New().String(),
		uuid.New().String(),
	}

	expectedLabels := []*Label{
		{
			ID:       1,
			UUID:     uuid.MustParse(uuids[0]),
			Name:     "test-label-1",
			Category: "environment",
		},
		{
			ID:       2,
			UUID:     uuid.MustParse(uuids[1]),
			Name:     "test-label-2",
			Category: "environment",
		},
	}

	// Convert string UUIDs to StringValue for the params
	labelUUIDs := make([]*wrappers.StringValue, len(uuids))
	for i, u := range uuids {
		labelUUIDs[i] = &wrappers.StringValue{Value: u}
	}

	s.mockRepo.On("List", ctx, mock.MatchedBy(func(params *ListLabelParams) bool {
		return len(params.UUIDs) == len(uuids)
	}), mock.Anything).Return(expectedLabels, nil).Once()

	ids, err := s.labelUsecase.ListIDsByUUIDs(ctx, uuids)

	s.NoError(err)
	s.NotNil(ids)
	s.Len(ids, 2)
	s.Equal(int64(1), ids[0])
	s.Equal(int64(2), ids[1])
	s.mockRepo.AssertExpectations(s.T())
}
