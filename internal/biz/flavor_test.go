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

// MockFlavorRepo is a mock implementation of FlavorRepo
type MockFlavorRepo struct {
	mock.Mock
}

func (m *MockFlavorRepo) Create(ctx context.Context, flavor *Flavor) error {
	args := m.Called(ctx, flavor)
	return args.Error(0)
}

func (m *MockFlavorRepo) Update(ctx context.Context, flavor *Flavor) error {
	args := m.Called(ctx, flavor)
	return args.Error(0)
}

func (m *MockFlavorRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	args := m.Called(ctx, uuid)
	return args.Bool(0), args.Error(1)
}

func (m *MockFlavorRepo) Detail(ctx context.Context, uuid uuid.UUID) (*Flavor, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Flavor), args.Error(1)
}

func (m *MockFlavorRepo) Total(ctx context.Context, params *ListFlavorParams) (int, error) {
	args := m.Called(ctx, params)
	return args.Int(0), args.Error(1)
}

func (m *MockFlavorRepo) List(ctx context.Context, params *ListFlavorParams, page *kit.PageRequest) ([]*Flavor, error) {
	args := m.Called(ctx, params, page)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Flavor), args.Error(1)
}

func (m *MockFlavorRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

func (m *MockFlavorRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

func (m *MockFlavorRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*Flavor, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Flavor), args.Error(1)
}

func (m *MockFlavorRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	args := m.Called(ctx, uuids)
	return args.Error(0)
}

// FlavorUsecaseSuite defines the test suite for FlavorUsecase
type FlavorUsecaseSuite struct {
	suite.Suite
	mockRepo      *MockFlavorRepo
	flavorUsecase *FlavorUsecase
}

func (s *FlavorUsecaseSuite) SetupTest() {
	s.mockRepo = new(MockFlavorRepo)
	s.flavorUsecase = NewFlavorUsecase(log.DefaultLogger, s.mockRepo)
}

// Execute the test suite
func TestFlavorServiceSuite(t *testing.T) {
	suite.Run(t, new(FlavorUsecaseSuite))
}

func (s *FlavorUsecaseSuite) TestCreate() {
	ctx := context.Background()

	// Test case 1: Create a valid flavor
	flavor := &Flavor{
		Name:        "test-flavor",
		Description: "Test flavor description",
		Vcpus:       2,
		RAM:         4096,
		Disk:        100,
		Type:        FlavorTypeCPU,
		Arch:        "amd64",
		IsEnabled:   true,
	}

	expectedUUID := s.flavorUsecase.GenerateUUID(flavor.Name)

	s.mockRepo.On("Exist", ctx, expectedUUID).Return(false, nil).Once()
	s.mockRepo.On("Create", ctx, mock.MatchedBy(func(f *Flavor) bool {
		return f.UUID == expectedUUID && f.Name == flavor.Name
	})).Return(nil).Once()
	s.mockRepo.On("Detail", ctx, expectedUUID).Return(flavor, nil).Once()

	result, err := s.flavorUsecase.Create(ctx, flavor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(flavor.Name, result.Name)
	s.mockRepo.AssertExpectations(s.T())

	// Test case 2: Create a flavor that already exists
	s.mockRepo.On("Exist", ctx, expectedUUID).Return(true, nil).Once()

	result, err = s.flavorUsecase.Create(ctx, flavor)

	s.Error(err)
	s.Nil(result)
	s.mockRepo.AssertExpectations(s.T())

	// Test case 3: Create with invalid input
	invalidFlavor := &Flavor{
		Name:        "", // Invalid: empty name
		Description: "Test flavor description",
		Vcpus:       0, // Invalid: must be > 0
		RAM:         4096,
		Disk:        100,
		Type:        FlavorTypeCPU,
	}

	result, err = s.flavorUsecase.Create(ctx, invalidFlavor)

	s.Error(err)
	s.Nil(result)
}

func (s *FlavorUsecaseSuite) TestChangeNameAndDescription() {
	ctx := context.Background()
	flavorUUID := uuid.New()

	// Test case 1: Change name and description successfully
	flavor := &Flavor{
		ID:          1,
		UUID:        flavorUUID,
		Name:        "old-name",
		Description: "Old description",
		Vcpus:       2,
		RAM:         4096,
		Disk:        100,
		Type:        FlavorTypeCPU,
	}

	changeVO := ChangeFlavorVO{
		Name:        "new-name",
		Description: "New description",
	}

	s.mockRepo.On("Detail", ctx, flavorUUID).Return(flavor, nil).Once()
	s.mockRepo.On("Update", ctx, mock.MatchedBy(func(f *Flavor) bool {
		return f.Name == changeVO.Name && f.Description == changeVO.Description
	})).Return(nil).Once()

	err := s.flavorUsecase.ChangeNameAndDescription(ctx, flavorUUID, changeVO)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())

	// Test case 2: Change with invalid input
	invalidVO := ChangeFlavorVO{
		Name:        "", // Invalid: empty name
		Description: "New description",
	}

	err = s.flavorUsecase.ChangeNameAndDescription(ctx, flavorUUID, invalidVO)

	s.Error(err)
}

func (s *FlavorUsecaseSuite) TestEnabled() {
	ctx := context.Background()
	flavorUUID := uuid.New()

	// Test case 1: Enable a disabled flavor
	disabledFlavor := &Flavor{
		ID:          1,
		UUID:        flavorUUID,
		Name:        "test-flavor",
		Description: "Test flavor description",
		Vcpus:       2,
		RAM:         4096,
		Disk:        100,
		Type:        FlavorTypeCPU,
		IsEnabled:   false,
	}

	s.mockRepo.On("Detail", ctx, flavorUUID).Return(disabledFlavor, nil).Once()
	s.mockRepo.On("Update", ctx, mock.MatchedBy(func(f *Flavor) bool {
		return f.IsEnabled == true
	})).Return(nil).Once()

	err := s.flavorUsecase.Enabled(ctx, flavorUUID)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())

	// Test case 2: Enable an already enabled flavor
	enabledFlavor := &Flavor{
		ID:          1,
		UUID:        flavorUUID,
		Name:        "test-flavor",
		Description: "Test flavor description",
		Vcpus:       2,
		RAM:         4096,
		Disk:        100,
		Type:        FlavorTypeCPU,
		IsEnabled:   true,
	}

	s.mockRepo.On("Detail", ctx, flavorUUID).Return(enabledFlavor, nil).Once()

	err = s.flavorUsecase.Enabled(ctx, flavorUUID)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *FlavorUsecaseSuite) TestDisabled() {
	ctx := context.Background()
	flavorUUID := uuid.New()

	// Test case 1: Disable an enabled flavor
	enabledFlavor := &Flavor{
		ID:          1,
		UUID:        flavorUUID,
		Name:        "test-flavor",
		Description: "Test flavor description",
		Vcpus:       2,
		RAM:         4096,
		Disk:        100,
		Type:        FlavorTypeCPU,
		IsEnabled:   true,
	}

	s.mockRepo.On("Detail", ctx, flavorUUID).Return(enabledFlavor, nil).Once()
	s.mockRepo.On("Update", ctx, mock.MatchedBy(func(f *Flavor) bool {
		return f.IsEnabled == false
	})).Return(nil).Once()

	err := s.flavorUsecase.Disabled(ctx, flavorUUID)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())

	// Test case 2: Disable an already disabled flavor
	disabledFlavor := &Flavor{
		ID:          1,
		UUID:        flavorUUID,
		Name:        "test-flavor",
		Description: "Test flavor description",
		Vcpus:       2,
		RAM:         4096,
		Disk:        100,
		Type:        FlavorTypeCPU,
		IsEnabled:   false,
	}

	s.mockRepo.On("Detail", ctx, flavorUUID).Return(disabledFlavor, nil).Once()

	err = s.flavorUsecase.Disabled(ctx, flavorUUID)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *FlavorUsecaseSuite) TestDelete() {
	ctx := context.Background()
	flavorUUID := uuid.New()

	s.mockRepo.On("Delete", ctx, flavorUUID).Return(nil).Once()

	err := s.flavorUsecase.Delete(ctx, flavorUUID)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *FlavorUsecaseSuite) TestDetail() {
	ctx := context.Background()
	flavorUUID := uuid.New()

	expectedFlavor := &Flavor{
		ID:          1,
		UUID:        flavorUUID,
		Name:        "test-flavor",
		Description: "Test flavor description",
		Vcpus:       2,
		RAM:         4096,
		Disk:        100,
		Type:        FlavorTypeCPU,
		IsEnabled:   true,
	}

	s.mockRepo.On("Detail", ctx, flavorUUID).Return(expectedFlavor, nil).Once()

	flavor, err := s.flavorUsecase.Detail(ctx, flavorUUID)

	s.NoError(err)
	s.NotNil(flavor)
	s.Equal(expectedFlavor.Name, flavor.Name)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *FlavorUsecaseSuite) TestList() {
	ctx := context.Background()

	params := &ListFlavorParams{
		Name:      &wrappers.StringValue{Value: "test"},
		Type:      &wrappers.StringValue{Value: FlavorTypeCPU},
		IsEnabled: &wrappers.BoolValue{Value: true},
	}

	page := &kit.PageRequest{
		PageSize: 10,
		Way:      &kit.PageRequest_PageNo{PageNo: 1},
	}

	expectedFlavors := []*Flavor{
		{
			ID:          1,
			UUID:        uuid.New(),
			Name:        "test-flavor-1",
			Description: "Test flavor 1",
			Vcpus:       2,
			RAM:         4096,
			Disk:        100,
			Type:        FlavorTypeCPU,
			IsEnabled:   true,
		},
		{
			ID:          2,
			UUID:        uuid.New(),
			Name:        "test-flavor-2",
			Description: "Test flavor 2",
			Vcpus:       4,
			RAM:         8192,
			Disk:        200,
			Type:        FlavorTypeCPU,
			IsEnabled:   true,
		},
	}

	s.mockRepo.On("List", ctx, params, page).Return(expectedFlavors, nil).Once()

	flavors, err := s.flavorUsecase.List(ctx, params, page)

	s.NoError(err)
	s.NotNil(flavors)
	s.Len(flavors, 2)
	s.Equal(expectedFlavors[0].Name, flavors[0].Name)
	s.Equal(expectedFlavors[1].Name, flavors[1].Name)
	s.mockRepo.AssertExpectations(s.T())

	// Test with invalid params
	invalidParams := &ListFlavorParams{
		Type: &wrappers.StringValue{Value: "invalid_type"}, // Invalid type
	}

	flavors, err = s.flavorUsecase.List(ctx, invalidParams, page)

	s.Error(err)
	s.Nil(flavors)
}

func (s *FlavorUsecaseSuite) TestTotal() {
	ctx := context.Background()

	params := &ListFlavorParams{
		Name:      &wrappers.StringValue{Value: "test"},
		Type:      &wrappers.StringValue{Value: FlavorTypeCPU},
		IsEnabled: &wrappers.BoolValue{Value: true},
	}

	expectedTotal := 10

	s.mockRepo.On("Total", ctx, params).Return(expectedTotal, nil).Once()

	total, err := s.flavorUsecase.Total(ctx, params)

	s.NoError(err)
	s.Equal(expectedTotal, total)
	s.mockRepo.AssertExpectations(s.T())

	// Test with invalid params
	invalidParams := &ListFlavorParams{
		Type: &wrappers.StringValue{Value: "invalid_type"}, // Invalid type
	}

	total, err = s.flavorUsecase.Total(ctx, invalidParams)

	s.Error(err)
	s.Equal(0, total)
}
