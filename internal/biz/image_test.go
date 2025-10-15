package biz

import (
	"context"
	"testing"
	"time"

	"nova/internal/kit"

	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

// MockImageRepo is a mock implementation of ImageRepo
type MockImageRepo struct {
	mock.Mock
}

func (m *MockImageRepo) Create(ctx context.Context, image *Image) (*Image, error) {
	args := m.Called(ctx, image)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Image), args.Error(1)
}

func (m *MockImageRepo) Update(ctx context.Context, image *Image) error {
	args := m.Called(ctx, image)
	return args.Error(0)
}

func (m *MockImageRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	args := m.Called(ctx, uuid)
	return args.Bool(0), args.Error(1)
}

func (m *MockImageRepo) Detail(ctx context.Context, uuid uuid.UUID) (*Image, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Image), args.Error(1)
}

func (m *MockImageRepo) List(ctx context.Context, params *ListImageParams, page *kit.PageRequest) ([]*Image, error) {
	args := m.Called(ctx, params, page)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Image), args.Error(1)
}

func (m *MockImageRepo) Total(ctx context.Context, params *ListImageParams) (int, error) {
	args := m.Called(ctx, params)
	return args.Int(0), args.Error(1)
}

func (m *MockImageRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

func (m *MockImageRepo) ChangeName(ctx context.Context, uuid uuid.UUID, name string) error {
	args := m.Called(ctx, uuid, name)
	return args.Error(0)
}

func (m *MockImageRepo) ChangeArch(ctx context.Context, uuid uuid.UUID, arch string) error {
	args := m.Called(ctx, uuid, arch)
	return args.Error(0)
}

func (m *MockImageRepo) UpdateDetail(ctx context.Context, uuid uuid.UUID, info ImageInfo) error {
	args := m.Called(ctx, uuid, info)
	return args.Error(0)
}

// ImageRepoTestSuite defines the test suite for ImageRepo
type ImageRepoTestSuite struct {
	suite.Suite
	mockRepo *MockImageRepo
}

func (s *ImageRepoTestSuite) SetupTest() {
	s.mockRepo = new(MockImageRepo)
}

// Execute the test suite
func TestImageRepoSuite(t *testing.T) {
	suite.Run(t, new(ImageRepoTestSuite))
}

func (s *ImageRepoTestSuite) TestCreate() {
	ctx := context.Background()

	// Test case: Create a valid image
	imageUUID := uuid.New()
	image := &Image{
		UUID:         imageUUID,
		Name:         "test-image",
		Category:     "test-category",
		RegistryID:   1,
		RepositoryID: 1,
		Artifact:     "test-artifact:latest",
		Type:         PublicImage,
		Creator:      "test-user",
		IsEnabled:    true,
	}

	s.mockRepo.On("Create", ctx, image).Return(image, nil).Once()

	result, err := s.mockRepo.Create(ctx, image)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(image.Name, result.Name)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ImageRepoTestSuite) TestUpdate() {
	ctx := context.Background()

	// Test case: Update an image
	imageUUID := uuid.New()
	image := &Image{
		ID:           1,
		UUID:         imageUUID,
		Name:         "test-image",
		Category:     "test-category",
		RegistryID:   1,
		RepositoryID: 1,
		Artifact:     "test-artifact:latest",
		Type:         PublicImage,
		Creator:      "test-user",
		IsEnabled:    true,
	}

	s.mockRepo.On("Update", ctx, image).Return(nil).Once()

	err := s.mockRepo.Update(ctx, image)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ImageRepoTestSuite) TestExist() {
	ctx := context.Background()

	// Test case 1: Image exists
	imageUUID := uuid.New()

	s.mockRepo.On("Exist", ctx, imageUUID).Return(true, nil).Once()

	exists, err := s.mockRepo.Exist(ctx, imageUUID)

	s.NoError(err)
	s.True(exists)
	s.mockRepo.AssertExpectations(s.T())

	// Test case 2: Image does not exist
	s.mockRepo.On("Exist", ctx, imageUUID).Return(false, nil).Once()

	exists, err = s.mockRepo.Exist(ctx, imageUUID)

	s.NoError(err)
	s.False(exists)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ImageRepoTestSuite) TestDetail() {
	ctx := context.Background()

	// Test case: Get image details
	imageUUID := uuid.New()
	expectedImage := &Image{
		ID:           1,
		UUID:         imageUUID,
		Name:         "test-image",
		Category:     "test-category",
		RegistryID:   1,
		RepositoryID: 1,
		Artifact:     "test-artifact:latest",
		Type:         PublicImage,
		Creator:      "test-user",
		IsEnabled:    true,
	}

	s.mockRepo.On("Detail", ctx, imageUUID).Return(expectedImage, nil).Once()

	image, err := s.mockRepo.Detail(ctx, imageUUID)

	s.NoError(err)
	s.NotNil(image)
	s.Equal(expectedImage.Name, image.Name)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ImageRepoTestSuite) TestDelete() {
	ctx := context.Background()

	// Test case: Delete an image
	imageUUID := uuid.New()

	s.mockRepo.On("Delete", ctx, imageUUID).Return(nil).Once()

	err := s.mockRepo.Delete(ctx, imageUUID)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ImageRepoTestSuite) TestChangeName() {
	ctx := context.Background()

	// Test case: Change image name
	imageUUID := uuid.New()
	newName := "new-image-name"

	s.mockRepo.On("ChangeName", ctx, imageUUID, newName).Return(nil).Once()

	err := s.mockRepo.ChangeName(ctx, imageUUID, newName)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ImageRepoTestSuite) TestChangeArch() {
	ctx := context.Background()

	// Test case: Change image architecture
	imageUUID := uuid.New()
	newArch := OSArchAMD64

	s.mockRepo.On("ChangeArch", ctx, imageUUID, newArch).Return(nil).Once()

	err := s.mockRepo.ChangeArch(ctx, imageUUID, newArch)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ImageRepoTestSuite) TestUpdateDetail() {
	ctx := context.Background()

	// Test case: Update image details
	imageUUID := uuid.New()
	imageInfo := ImageInfo{
		Size:   1024,
		Detail: "test-detail",
	}

	s.mockRepo.On("UpdateDetail", ctx, imageUUID, imageInfo).Return(nil).Once()

	err := s.mockRepo.UpdateDetail(ctx, imageUUID, imageInfo)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ImageRepoTestSuite) TestList() {
	ctx := context.Background()

	// Test case: List images
	params := &ListImageParams{
		Name:      &wrappers.StringValue{Value: "test"},
		Type:      &wrappers.StringValue{Value: PublicImage},
		IsEnabled: &wrappers.BoolValue{Value: true},
	}

	page := &kit.PageRequest{
		PageSize: 10,
		Way:      &kit.PageRequest_PageNo{PageNo: 1},
	}

	expectedImages := []*Image{
		{
			ID:           1,
			UUID:         uuid.New(),
			Name:         "test-image-1",
			Category:     "test-category",
			RegistryID:   1,
			RepositoryID: 1,
			Artifact:     "test-artifact-1:latest",
			Type:         PublicImage,
			Creator:      "test-user",
			IsEnabled:    true,
			CreatedAt:    time.Now(),
		},
		{
			ID:           2,
			UUID:         uuid.New(),
			Name:         "test-image-2",
			Category:     "test-category",
			RegistryID:   1,
			RepositoryID: 1,
			Artifact:     "test-artifact-2:latest",
			Type:         PublicImage,
			Creator:      "test-user",
			IsEnabled:    true,
			CreatedAt:    time.Now(),
		},
	}

	s.mockRepo.On("List", ctx, params, page).Return(expectedImages, nil).Once()

	images, err := s.mockRepo.List(ctx, params, page)

	s.NoError(err)
	s.NotNil(images)
	s.Len(images, 2)
	s.Equal(expectedImages[0].Name, images[0].Name)
	s.Equal(expectedImages[1].Name, images[1].Name)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ImageRepoTestSuite) TestTotal() {
	ctx := context.Background()

	// Test case: Get total count of images
	params := &ListImageParams{
		Name:      &wrappers.StringValue{Value: "test"},
		Type:      &wrappers.StringValue{Value: PublicImage},
		IsEnabled: &wrappers.BoolValue{Value: true},
	}

	expectedTotal := 10

	s.mockRepo.On("Total", ctx, params).Return(expectedTotal, nil).Once()

	total, err := s.mockRepo.Total(ctx, params)

	s.NoError(err)
	s.Equal(expectedTotal, total)
	s.mockRepo.AssertExpectations(s.T())
}
