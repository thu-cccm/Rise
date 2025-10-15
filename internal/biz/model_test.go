package biz

import (
	"context"
	"slices"
	"testing"

	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockModelRepo struct {
	mock.Mock
}

func (m *MockModelRepo) Create(ctx context.Context, model *Model) error {
	args := m.Called(ctx, model)
	return args.Error(0)
}

func (m *MockModelRepo) Update(ctx context.Context, model *Model) error {
	args := m.Called(ctx, model)
	return args.Error(0)
}

func (m *MockModelRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

func (m *MockModelRepo) Get(ctx context.Context, uuid uuid.UUID) (*Model, error) {
	args := m.Called(ctx, uuid)
	return args.Get(0).(*Model), args.Error(1)
}

func (m *MockModelRepo) GetByName(ctx context.Context, name string) (*Model, error) {
	args := m.Called(ctx, name)
	return args.Get(0).(*Model), args.Error(1)
}

func (m *MockModelRepo) Exist(ctx context.Context, name string) (bool, error) {
	args := m.Called(ctx, name)
	return args.Bool(0), args.Error(1)
}

func (m *MockModelRepo) Total(ctx context.Context, params *ListModelParams) (int, error) {
	args := m.Called(ctx, params)
	return args.Int(0), args.Error(1)
}

func (m *MockModelRepo) List(ctx context.Context, params *ListModelParams, page *kit.PageRequest) ([]*Model, error) {
	args := m.Called(ctx, params, page)
	return args.Get(0).([]*Model), args.Error(1)
}

func (m *MockModelRepo) SetIsEnabled(ctx context.Context, uuid uuid.UUID, isEnabled bool) error {
	args := m.Called(ctx, uuid, isEnabled)
	return args.Error(0)
}

func (m *MockModelRepo) GetManufacturerWithModels(ctx context.Context) ([]*Model, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*Model), args.Error(1)
}

type MockInferenceRepo struct {
	mock.Mock
}

// GetStatusStatistics implements InferenceRepo.
func (m *MockInferenceRepo) GetStatusStatistics(ctx context.Context, params *StatusCountParams) ([]*StatusCount, error) {
	panic("unimplemented")
}

func (m *MockInferenceRepo) Create(ctx context.Context, inference *Inference) error {
	args := m.Called(ctx, inference)
	return args.Error(0)
}

func (m *MockInferenceRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

func (m *MockInferenceRepo) DeleteVersion(ctx context.Context, inferenceID int64, version int64) error {
	args := m.Called(ctx, inferenceID, version)
	return args.Error(0)
}

func (m *MockInferenceRepo) Detail(ctx context.Context, uuid uuid.UUID) (*Inference, error) {
	args := m.Called(ctx, uuid)
	return args.Get(0).(*Inference), args.Error(1)
}

func (m *MockInferenceRepo) DetailByName(ctx context.Context, name string) (*Inference, error) {
	args := m.Called(ctx, name)
	return args.Get(0).(*Inference), args.Error(1)
}

func (m *MockInferenceRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	args := m.Called(ctx, uuid)
	return args.Bool(0), args.Error(1)
}

func (m *MockInferenceRepo) ExistByNamespaceAndModel(ctx context.Context, namespace string, modelUUID uuid.UUID) (bool, error) {
	args := m.Called(ctx, namespace, modelUUID)
	return args.Bool(0), args.Error(1)
}

func (m *MockInferenceRepo) ExistByNamespaceAndTaskName(ctx context.Context, namespace, name string) (bool, error) {
	args := m.Called(ctx, namespace, name)
	return args.Bool(0), args.Error(1)
}

func (m *MockInferenceRepo) FindByName(ctx context.Context, namespace string, name string) (*Inference, error) {
	args := m.Called(ctx, namespace, name)
	return args.Get(0).(*Inference), args.Error(1)
}

func (m *MockInferenceRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	args := m.Called(ctx, uuids)
	return args.Error(0)
}

func (m *MockInferenceRepo) Rollback(ctx context.Context, inference *Inference, version int64) error {
	args := m.Called(ctx, inference, version)
	return args.Error(0)
}

func (m *MockInferenceRepo) Update(ctx context.Context, inference *Inference) error {
	args := m.Called(ctx, inference)
	return args.Error(0)
}

func (m *MockInferenceRepo) Upgrade(ctx context.Context, inference *Inference) error {
	args := m.Called(ctx, inference)
	return args.Error(0)
}

func (m *MockInferenceRepo) List(ctx context.Context, params *ListInferenceParams, page *kit.PageRequest) ([]*Inference, error) {
	args := m.Called(ctx, params, page)
	return args.Get(0).([]*Inference), args.Error(1)
}

func (m *MockInferenceRepo) Total(ctx context.Context, params *ListInferenceParams) (int, error) {
	args := m.Called(ctx, params)
	return args.Int(0), args.Error(1)
}

func (m *MockInferenceRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

func TestModelUsecase_Create(t *testing.T) {
	mockRepo := new(MockModelRepo)
	mockInferenceRepo := new(MockInferenceRepo)
	mockImage := new(ImageUsecase)
	logger := log.DefaultLogger
	uc := NewModelUsecase(mockRepo, mockInferenceRepo, mockImage, logger)

	params := &CreateModelParams{
		Name:            "test-model",
		AliasName:       "Test Model",
		Manufacturer:    "Test Inc",
		ContextLength:   2048,
		MaxOutputTokens: 4096,
		Path:            "/path/to/model",
		Type:            "tenant",
		WorkspaceName:   "test-workspace",
		ProjectName:     "test-project",
		Port:            8080,
	}

	tests := []struct {
		name    string
		params  *CreateModelParams
		setup   func()
		wantErr bool
	}{
		{
			name:   "success",
			params: params,
			setup: func() {
				mockRepo.On("Create", context.Background(), mock.MatchedBy(func(arg *Model) bool {
					return arg.Name == params.Name
				})).Return(nil)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup()
			}
			err := uc.Create(context.Background(), tt.params)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestModelUsecase_Update(t *testing.T) {
	mockRepo := new(MockModelRepo)
	mockInferenceRepo := new(MockInferenceRepo)
	mockImage := new(ImageUsecase)
	logger := log.DefaultLogger
	uc := NewModelUsecase(mockRepo, mockInferenceRepo, mockImage, logger)

	tests := []struct {
		name    string
		params  *UpdateModelParams
		setup   func()
		wantErr bool
	}{
		{
			name: "success",
			params: &UpdateModelParams{
				UUID:            uuid.New().String(),
				AliasName:       "Updated Model",
				Manufacturer:    "Updated Inc",
				ContextLength:   4096,
				MaxOutputTokens: 8192,
				Port:            8081,
			},
			setup: func() {
				mockRepo.On("Update", mock.Anything, mock.Anything).Return(nil)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup()
			}
			err := uc.Update(context.Background(), tt.params)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestModelUsecase_Delete(t *testing.T) {
	mockRepo := new(MockModelRepo)
	mockInferenceRepo := new(MockInferenceRepo)
	mockImage := new(ImageUsecase)
	logger := log.DefaultLogger
	uc := NewModelUsecase(mockRepo, mockInferenceRepo, mockImage, logger)

	testUUID := uuid.New()
	mockRepo.On("Delete", mock.Anything, testUUID).Return(nil)

	err := uc.Delete(context.Background(), testUUID)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestModelUsecase_Get(t *testing.T) {
	mockRepo := new(MockModelRepo)
	mockInferenceRepo := new(MockInferenceRepo)
	mockImage := new(ImageUsecase)
	logger := log.DefaultLogger
	uc := NewModelUsecase(mockRepo, mockInferenceRepo, mockImage, logger)

	testUUID := uuid.New()
	expectedModel := &Model{UUID: testUUID}
	mockRepo.On("Get", mock.Anything, testUUID).Return(expectedModel, nil)
	mockInferenceRepo.On("List", mock.Anything, mock.Anything, mock.Anything).Return([]*Inference{}, nil)

	model, err := uc.Get(context.Background(), testUUID)
	assert.NoError(t, err)
	assert.Equal(t, expectedModel, model)
	mockRepo.AssertExpectations(t)
	mockInferenceRepo.AssertExpectations(t)
}

func TestModelUsecase_GetByName(t *testing.T) {
	mockRepo := new(MockModelRepo)
	mockInferenceRepo := new(MockInferenceRepo)
	mockImage := new(ImageUsecase)
	logger := log.DefaultLogger
	uc := NewModelUsecase(mockRepo, mockInferenceRepo, mockImage, logger)

	// Mock InferenceRepo List method
	mockInferenceRepo.On("List", mock.Anything, mock.Anything, mock.Anything).Return([]*Inference{}, nil)

	testName := "test-model"
	expectedModel := &Model{Name: testName}
	mockRepo.On("GetByName", mock.Anything, testName).Return(expectedModel, nil)

	model, err := uc.GetByName(context.Background(), &GetModelByNameParams{Name: testName})
	assert.NoError(t, err)
	assert.Equal(t, expectedModel, model)
	mockRepo.AssertExpectations(t)
}

func TestModelUsecase_List(t *testing.T) {
	mockRepo := new(MockModelRepo)
	mockInferenceRepo := new(MockInferenceRepo)
	mockImage := new(ImageUsecase)
	logger := log.DefaultLogger
	uc := NewModelUsecase(mockRepo, mockInferenceRepo, mockImage, logger)

	expectedModels := []*Model{{
		Name:         "model1",
		Manufacturer: "test",
	}, {
		Name:         "model2",
		Manufacturer: "test",
	}}
	mockRepo.On("List", mock.Anything, mock.Anything, mock.Anything).Return(expectedModels, nil)
	mockInferenceRepo.On("List", mock.Anything, mock.Anything, mock.Anything).Return([]*Inference{}, nil)

	models, err := uc.List(context.Background(), &ListModelParams{}, &kit.PageRequest{})
	assert.NoError(t, err)
	assert.True(t, slices.EqualFunc(expectedModels, models, func(a, b *Model) bool {
		return a.Name == b.Name
	}))
	mockRepo.AssertExpectations(t)
}

func TestModelUsecase_Total(t *testing.T) {
	mockRepo := new(MockModelRepo)
	mockInferenceRepo := new(MockInferenceRepo)
	mockImage := new(ImageUsecase)
	logger := log.DefaultLogger
	uc := NewModelUsecase(mockRepo, mockInferenceRepo, mockImage, logger)

	expectedTotal := 10
	mockRepo.On("Total", mock.Anything, mock.Anything).Return(expectedTotal, nil)

	total, err := uc.Total(context.Background(), &ListModelParams{})
	assert.NoError(t, err)
	assert.Equal(t, expectedTotal, total)
	mockRepo.AssertExpectations(t)
}

func TestModelUsecase_Enabled(t *testing.T) {
	mockRepo := new(MockModelRepo)
	mockInferenceRepo := new(MockInferenceRepo)
	mockImage := new(ImageUsecase)
	logger := log.DefaultLogger
	uc := NewModelUsecase(mockRepo, mockInferenceRepo, mockImage, logger)

	testUUID := uuid.New()
	mockRepo.On("SetIsEnabled", mock.Anything, testUUID, true).Return(nil)

	err := uc.Enabled(context.Background(), testUUID)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestModelUsecase_Disabled(t *testing.T) {
	mockRepo := new(MockModelRepo)
	mockInferenceRepo := new(MockInferenceRepo)
	mockImage := new(ImageUsecase)
	logger := log.DefaultLogger
	uc := NewModelUsecase(mockRepo, mockInferenceRepo, mockImage, logger)

	testUUID := uuid.New()
	mockRepo.On("SetIsEnabled", mock.Anything, testUUID, false).Return(nil)

	err := uc.Disabled(context.Background(), testUUID)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestModelUsecase_GetManufacturerWithModels(t *testing.T) {
	mockRepo := new(MockModelRepo)
	mockInferenceRepo := new(MockInferenceRepo)
	mockImage := new(ImageUsecase)
	logger := log.DefaultLogger
	uc := NewModelUsecase(mockRepo, mockInferenceRepo, mockImage, logger)

	expectedModels := []*Model{{
		Name:         "model1",
		Manufacturer: "test",
	}, {
		Name:         "model2",
		Manufacturer: "test",
	}}
	mockRepo.On("GetManufacturerWithModels", mock.Anything).Return(expectedModels, nil)

	result, err := uc.GetManufacturerWithModels(context.Background())
	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockRepo.AssertExpectations(t)
}
