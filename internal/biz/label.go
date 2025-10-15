package biz

import (
	"context"
	"fmt"
	"sort"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
)

type Label struct {
	ID        int64
	UUID      uuid.UUID
	Name      string `validate:"required"`
	Category  string `validate:"required"`
	IsEnabled bool
}

func (l *Label) CategoryToLabel() string {
	return CategoryMap[l.Category]
}

type ListLabelParams struct {
	Name      *wrappers.StringValue
	Category  *wrappers.StringValue
	IsEnabled *wrappers.BoolValue
	UUIDs     []*wrappers.StringValue `validate:"omitempty,dive,uuid"`
	HasImages bool
}

type LabelRepo interface {
	Create(ctx context.Context, label *Label) error
	Update(ctx context.Context, label *Label) error
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Detail(ctx context.Context, uuid uuid.UUID) (*Label, error)
	Total(ctx context.Context, params *ListLabelParams) (int, error)
	List(ctx context.Context, params *ListLabelParams, page *kit.PageRequest) ([]*Label, error)
}

type LabelUsecase struct {
	repo        LabelRepo
	handleError *cerrors.HandleError
}

type UpdateLabelVO struct {
	UUID     uuid.UUID `validate:"required"`
	Name     string    `validate:"required"`
	Category string    `validate:"required"`
}

const (
	InferenceEngineVLLM       = "vLLM"
	InferenceEngineSGLang     = "SGLang"
	InferenceEngineMindIE     = "MindIE"
	InferenceEngineVLLMAscend = "vLLM-Ascend"
)

const (
	CategoryImage            = "image"            // 镜像
	CategoryCardManufacturer = "cardManufacturer" // 显卡芯片提供方

	CategoryInferenceEngine = "inferenceEngine" // 推理引擎
	CategoryTaskScenario    = "taskScenario"    // 任务场景
	CategoryModelSize       = "modelSize"       // 模型大小
	CategoryContextLength   = "contextLength"   // 上下文长度
	CategoryModelProvider   = "modelProvider"   // 模型提供方
	CategoryDevelopmentTool = "developmentTool" // 开发工具
)

var CategoryMap = map[string]string{
	CategoryImage:            "镜像",
	CategoryCardManufacturer: "显卡厂商",
	CategoryInferenceEngine:  "推理引擎",
	CategoryTaskScenario:     "任务场景",
	CategoryModelSize:        "模型大小",
	CategoryContextLength:    "上下文长度",
	CategoryModelProvider:    "模型提供方",
	CategoryDevelopmentTool:  "开发工具",
}

type Category struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

func (r *LabelUsecase) GenerateUUID(label *Label) uuid.UUID {
	return kit.GeneratorUUID(label.Name, label.Category)
}

func NewLabelUsecase(
	repo LabelRepo,
	logger log.Logger,
) *LabelUsecase {
	return &LabelUsecase{
		repo:        repo,
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *LabelUsecase) Create(ctx context.Context, label *Label) (*Label, error) {
	if err := kit.Validate(label); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	label.UUID = r.GenerateUUID(label)
	label.IsEnabled = true

	exist, err := r.repo.Exist(ctx, label.UUID)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if exist {
		return nil, r.handleError.ErrAlreadyExists(ctx, fmt.Errorf("name=%s", label.Name))
	}

	if err := r.repo.Create(ctx, label); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	return r.repo.Detail(ctx, label.UUID)
}

func (r *LabelUsecase) Update(ctx context.Context, vo *UpdateLabelVO) (*Label, error) {
	if err := kit.Validate(vo); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	label, err := r.repo.Detail(ctx, vo.UUID)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	label.Name = vo.Name
	label.Category = vo.Category
	if err := r.repo.Update(ctx, label); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	return label, nil
}

func (r *LabelUsecase) Detail(ctx context.Context, uuid uuid.UUID) (*Label, error) {
	return r.repo.Detail(ctx, uuid)
}

func (r *LabelUsecase) List(
	ctx context.Context,
	params *ListLabelParams,
	page *kit.PageRequest,
) ([]*Label, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.List(ctx, params, page)
}

func (r *LabelUsecase) ListIDsByUUIDs(ctx context.Context, uuids []string) ([]int64, error) {
	if len(uuids) == 0 {
		return nil, nil
	}
	labelUUIDs := kit.MapFunc(uuids, func(s string) *wrappers.StringValue {
		return &wrappers.StringValue{Value: s}
	})
	labels, err := r.List(
		ctx,
		&ListLabelParams{
			UUIDs: labelUUIDs,
		},
		nil,
	)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(labels, func(l *Label) int64 {
		return l.ID
	}), nil
}

func (r *LabelUsecase) TotalCount(ctx context.Context, params *ListLabelParams) (int, error) {
	if err := kit.Validate(params); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Total(ctx, params)
}

func (r *LabelUsecase) Enabled(ctx context.Context, uuid uuid.UUID) error {
	label, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if label.IsEnabled {
		return nil
	}
	label.IsEnabled = true
	if err := r.repo.Update(ctx, label); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (r *LabelUsecase) Disabled(ctx context.Context, uuid uuid.UUID) error {
	label, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if !label.IsEnabled {
		return nil
	}
	label.IsEnabled = false
	if err := r.repo.Update(ctx, label); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (r *LabelUsecase) ListCategories(ctx context.Context) ([]*Category, error) {
	categories := make([]*Category, 0, len(CategoryMap))
	for value, label := range CategoryMap {
		categories = append(categories, &Category{Label: label, Value: value})
	}
	sort.Slice(categories, func(i, j int) bool {
		return categories[i].Label < categories[j].Label
	})
	return categories, nil
}

func GetLabelCategory(category string, labels []*Label) *Label {
	for _, label := range labels {
		if category == label.Category {
			return label
		}
	}
	return nil
}
