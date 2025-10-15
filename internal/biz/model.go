package biz

import (
	"context"
	"slices"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	"google.golang.org/protobuf/types/known/wrapperspb"
	v1 "k8s.io/api/core/v1"
)

const (
	PublicNamespace = "gen-studio"

	ModelTypePublic = "public"
	ModelTypeTenant = "tenant"
)

type Model struct {
	ID                     int64                `json:"id"`
	UUID                   uuid.UUID            `json:"uuid"`
	Name                   string               `json:"name"`
	AliasName              string               `json:"alias_name"`
	Description            string               `json:"description"`
	Manufacturer           string               `json:"manufacturer"`
	ReleaseTime            time.Time            `json:"release_time"`
	ContextLength          int64                `json:"context_length"`
	MaxOutputTokens        int64                `json:"max_output_tokens"`
	Parameters             int64                `json:"parameters"`
	DataType               string               `json:"data_type"`
	Configuration          *ModelConfiguration  `json:"configuration"`
	Path                   string               `json:"path"`
	Type                   string               `json:"type"`
	WorkspaceName          string               `json:"workspace_name"`
	ProjectName            string               `json:"project_name"`
	Level                  int32                `json:"level"`
	IsEnabled              bool                 `json:"is_enabled"`
	IsDeleted              bool                 `json:"is_deleted"`
	LabelIDs               []int64              `json:"label_ids"`
	Envs                   []*KeyValue          `json:"envs"`
	InferEngineAndArgsList []InferEngineAndArgs `json:"infer_engine_and_args_list"`
	Port                   int32                `json:"port"`
	DeployedChangeEnabled  bool                 `json:"deployed_change_enabled"`
	Edges                  ModelEdges

	IsExperienceable bool `json:"is_experienceable"`
}

type ModelConfiguration struct {
	Architectures         []string `json:"architectures"`           // 模型架构列表（如"Qwen2ForCausalLM"）
	AttentionDropout      float64  `json:"attention_dropout"`       // 注意力机制的dropout率
	BOSTokenID            int64    `json:"bos_token_id"`            // 开始标记的ID
	EOSTokenID            int64    `json:"eos_token_id"`            // 结束标记的ID
	HiddenAct             string   `json:"hidden_act"`              // 隐藏层激活函数（如"silu"）
	HiddenSize            int64    `json:"hidden_size"`             // 隐藏层大小
	InitializerRange      float64  `json:"initializer_range"`       // 初始化范围
	IntermediateSize      int64    `json:"intermediate_size"`       // 中间层大小
	MaxPositionEmbeddings int64    `json:"max_position_embeddings"` // 最大位置嵌入长度
	MaxWindowLayers       int64    `json:"max_window_layers"`       // 最大窗口层数
	ModelType             string   `json:"model_type"`              // 模型类型（如"qwen2"）
	NumAttentionHeads     int64    `json:"num_attention_heads"`     // 注意力头数量
	NumHiddenLayers       int64    `json:"num_hidden_layers"`       // 隐藏层数量
	NumKeyValueHeads      int64    `json:"num_key_value_heads"`     // 键值注意力头数量
	RMSNormEps            float64  `json:"rms_norm_eps"`            // RMS归一化的epsilon值
	RopeTheta             float64  `json:"rope_theta"`              // RoPE旋转位置编码的theta参数
	SlidingWindow         int64    `json:"sliding_window"`          // 滑动窗口大小
	TieWordEmbeddings     bool     `json:"tie_word_embeddings"`     // 是否绑定词嵌入
	TorchDtype            string   `json:"torch_dtype"`             // PyTorch数据类型（如"bfloat16"）
	TransformersVersion   string   `json:"transformers_version"`    // Transformers库版本
	UseCache              bool     `json:"use_cache"`               // 是否使用缓存
	UseSlidingWindow      bool     `json:"use_sliding_window"`      // 是否使用滑动窗口
	VocabSize             int64    `json:"vocab_size"`              // 词汇表大小
}

type InferEngineAndArgs struct {
	InferEngineType string    `json:"infer_engine_type" validate:"omitempty,oneof=vLLM SGLang vLLM-Ascend MindIE custom"`
	Args            []string  `json:"args"`
	ImageUUID       uuid.UUID `json:"image_uuid,omitempty" validate:"required_if=InferEngineType custom,excluded_unless=InferEngineType custom"`
	Image           *Image    `json:"-"`
}

type ModelEdges struct {
	Labels []*Label
}

type ModelUsecase struct {
	repo          ModelRepo
	inferenceRepo InferenceRepo
	image         *ImageUsecase
	log           *log.Helper
	handleError   *cerrors.HandleError
}

type CreateModelParams struct {
	Name                   string `validate:"required"`
	AliasName              string `validate:"required"`
	Description            string
	Manufacturer           string `validate:"required"`
	ReleaseTime            time.Time
	ContextLength          int64  `validate:"required"`
	MaxOutputTokens        int64  `validate:"required"`
	Path                   string `validate:"required,filepath"`
	Type                   string `validate:"required,oneof=public tenant"`
	WorkspaceName          string `validate:"required_if=Type tenant"`
	ProjectName            string `validate:"required_if=Type tenant"`
	Level                  int32
	LabelIDs               []int64
	Envs                   []*KeyValue
	InferEngineAndArgsList []InferEngineAndArgs `validate:"dive"`
	Port                   int32                `validate:"required,port"`
	DeployedChangeEnabled  bool
	Parameters             int64
	DataType               string
	Configuration          *ModelConfiguration
}

type UpdateModelParams struct {
	UUID                   string `validate:"required,uuid"`
	AliasName              string
	Description            string
	Manufacturer           string
	ReleaseTime            time.Time
	ContextLength          int64
	MaxOutputTokens        int64
	Path                   string
	Type                   string
	Level                  int32
	LabelIDs               []int64
	Envs                   []*KeyValue
	InferEngineAndArgsList []InferEngineAndArgs
	Port                   int32 `validate:"required,port"`
	DeployedChangeEnabled  bool
	Parameters             int64
	DataType               string
	Configuration          *ModelConfiguration
}

type GetModelByNameParams struct {
	Name string `validate:"required"`
}

type ListModelParams struct {
	Name             string
	Type             string
	WorkspaceName    string
	ProjectName      string
	CategoryLabelIDs [][]int64
	UUIDs            []uuid.UUID
	IsEnabled        *wrapperspb.BoolValue
}

type DeployedModelFilters struct {
	Name            *wrapperspb.StringValue
	Creator         *wrapperspb.StringValue
	WorkspaceName   *wrapperspb.StringValue
	Namespace       *wrapperspb.StringValue
	IsDeleted       *wrapperspb.BoolValue
	Status          *wrapperspb.StringValue
	WithMonitorings *wrapperspb.BoolValue
}

type ManufacturerWithModels struct {
	Manufacturer string
	ModelNames   []string
}

type ModelRepo interface {
	Create(ctx context.Context, model *Model) error
	Update(ctx context.Context, model *Model) error
	Delete(ctx context.Context, uuid uuid.UUID) error
	Get(ctx context.Context, uuid uuid.UUID) (*Model, error)
	GetByName(ctx context.Context, name string) (*Model, error)
	Exist(ctx context.Context, name string) (bool, error)
	Total(ctx context.Context, params *ListModelParams) (int, error)
	List(ctx context.Context, params *ListModelParams, page *kit.PageRequest) ([]*Model, error)
	SetIsEnabled(ctx context.Context, uuid uuid.UUID, isEnabled bool) error
	GetManufacturerWithModels(ctx context.Context) ([]*Model, error)
}

func NewModelUsecase(
	repo ModelRepo,
	inferenceRepo InferenceRepo,
	image *ImageUsecase,
	logger log.Logger,
) *ModelUsecase {
	return &ModelUsecase{
		repo:          repo,
		inferenceRepo: inferenceRepo,
		image:         image,
		log:           kit.LogHelper(logger),
		handleError:   cerrors.NewHandleError(logger),
	}
}

func (u *ModelUsecase) GenerateUUID(model *Model) uuid.UUID {
	return kit.GeneratorUUID(model.Name, model.WorkspaceName, model.ProjectName)
}

func (u *ModelUsecase) Create(ctx context.Context, params *CreateModelParams) error {
	if err := kit.Validate(params); err != nil {
		return u.handleError.ErrInvalidInput(ctx, err)
	}
	if err := u.checkImageUUID(ctx, params.InferEngineAndArgsList); err != nil {
		return u.handleError.ErrInvalidInput(ctx, err)
	}
	model := &Model{}
	if err := copier.Copy(model, params); err != nil {
		return u.handleError.ErrInvalidInput(ctx, err)
	}
	model.UUID = u.GenerateUUID(model)
	if err := u.repo.Create(ctx, model); err != nil {
		return u.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (u *ModelUsecase) Update(ctx context.Context, params *UpdateModelParams) error {
	if err := kit.Validate(params); err != nil {
		return u.handleError.ErrInvalidInput(ctx, err)
	}
	if err := u.checkImageUUID(ctx, params.InferEngineAndArgsList); err != nil {
		return u.handleError.ErrInvalidInput(ctx, err)
	}
	model := &Model{}
	if err := copier.Copy(model, params); err != nil {
		return u.handleError.ErrInvalidInput(ctx, err)
	}
	model.UUID = uuid.MustParse(params.UUID)
	if err := u.repo.Update(ctx, model); err != nil {
		return u.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (u *ModelUsecase) checkImageUUID(ctx context.Context, inferEngineAndArgsList []InferEngineAndArgs) error {
	var err error
	for _, item := range inferEngineAndArgsList {
		if item.ImageUUID != uuid.Nil {
			_, err = u.image.Detail(ctx, item.ImageUUID)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (u *ModelUsecase) Delete(ctx context.Context, uuid uuid.UUID) error {
	if err := u.repo.Delete(ctx, uuid); err != nil {
		return u.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (u *ModelUsecase) fillImage(ctx context.Context, model *Model) error {
	for i, inferEngineAndArgs := range model.InferEngineAndArgsList {
		if inferEngineAndArgs.ImageUUID == uuid.Nil {
			continue
		}
		image, err := u.image.Detail(ctx, inferEngineAndArgs.ImageUUID)
		if err != nil {
			return err
		}
		model.InferEngineAndArgsList[i].Image = image
	}
	return nil
}

func (u *ModelUsecase) Get(ctx context.Context, uuid uuid.UUID) (*Model, error) {
	model, err := u.repo.Get(ctx, uuid)
	if err != nil {
		return nil, u.handleError.ErrNotFound(ctx, err)
	}
	if err = u.fillImage(ctx, model); err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	if err = u.putExperienceable(ctx, model); err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	return model, nil
}

func (u *ModelUsecase) GetByName(ctx context.Context, params *GetModelByNameParams) (*Model, error) {
	if err := kit.Validate(params); err != nil {
		return nil, u.handleError.ErrInvalidInput(ctx, err)
	}
	model, err := u.repo.GetByName(ctx, params.Name)
	if err != nil {
		return nil, u.handleError.ErrNotFound(ctx, err)
	}
	if err = u.fillImage(ctx, model); err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	if err = u.putExperienceable(ctx, model); err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	return model, nil
}

func (u *ModelUsecase) List(ctx context.Context, params *ListModelParams, page *kit.PageRequest) ([]*Model, error) {
	if err := kit.Validate(params); err != nil {
		return nil, u.handleError.ErrInvalidInput(ctx, err)
	}
	models, err := u.repo.List(ctx, params, page)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	if err = u.putExperienceable(ctx, models...); err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	return models, nil
}

func (u *ModelUsecase) Total(ctx context.Context, params *ListModelParams) (int, error) {
	if err := kit.Validate(params); err != nil {
		return 0, u.handleError.ErrInvalidInput(ctx, err)
	}
	total, err := u.repo.Total(ctx, params)
	if err != nil {
		return 0, u.handleError.ErrInternal(ctx, err)
	}
	return total, nil
}

func (u *ModelUsecase) ListDeployedModels(ctx context.Context, filters *DeployedModelFilters, page *kit.PageRequest) ([]*Inference, error) {
	if err := kit.Validate(filters); err != nil {
		return nil, u.handleError.ErrInvalidInput(ctx, err)
	}
	inferences, err := u.inferenceRepo.List(ctx, &ListInferenceParams{
		IsDeleted:       filters.IsDeleted.GetValue(),
		Name:            filters.Name,
		Creator:         filters.Creator,
		WorkspaceName:   filters.WorkspaceName,
		Namespace:       filters.Namespace,
		Status:          filters.Status,
		WithMonitorings: filters.WithMonitorings,
	}, page)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	return inferences, nil
}

func (u *ModelUsecase) TotalCountDeployedModels(ctx context.Context, filters *DeployedModelFilters) (int, error) {
	if err := kit.Validate(filters); err != nil {
		return 0, u.handleError.ErrInvalidInput(ctx, err)
	}
	total, err := u.inferenceRepo.Total(ctx, &ListInferenceParams{
		IsDeleted:       filters.IsDeleted.GetValue(),
		Name:            filters.Name,
		Creator:         filters.Creator,
		WorkspaceName:   filters.WorkspaceName,
		Namespace:       filters.Namespace,
		Status:          filters.Status,
		WithMonitorings: filters.WithMonitorings,
	})
	if err != nil {
		return 0, u.handleError.ErrInternal(ctx, err)
	}
	return total, nil
}

func (u *ModelUsecase) Enabled(ctx context.Context, uuid uuid.UUID) error {
	if err := u.repo.SetIsEnabled(ctx, uuid, true); err != nil {
		return u.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (u *ModelUsecase) Disabled(ctx context.Context, uuid uuid.UUID) error {
	if err := u.repo.SetIsEnabled(ctx, uuid, false); err != nil {
		return u.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (u *ModelUsecase) putExperienceable(ctx context.Context, models ...*Model) error {
	modelUUIDs, err := u.getAllExperienceableModels(ctx)
	if err != nil {
		return err
	}
	for _, model := range models {
		model.IsExperienceable = slices.Contains(modelUUIDs, model.UUID)
	}
	return nil
}

func (u *ModelUsecase) getAllExperienceableModels(ctx context.Context) ([]uuid.UUID, error) {
	inferences, err := u.getAllPublicInference(ctx)
	if err != nil {
		return nil, err
	}
	modelUUIDs := make([]uuid.UUID, 0)
	for _, inference := range inferences {
		modelUUIDs = append(modelUUIDs, inference.ModelUUID)
	}
	return modelUUIDs, nil
}

func (u *ModelUsecase) getAllPublicInference(ctx context.Context) ([]*Inference, error) {
	inferences, err := u.inferenceRepo.List(ctx, &ListInferenceParams{
		WorkspaceName: &wrappers.StringValue{Value: PublicNamespace},
		Namespace:     &wrappers.StringValue{Value: PublicNamespace},
		Status:        &wrappers.StringValue{Value: string(v1.PodRunning)},
	}, nil)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	return inferences, nil
}

func (u *ModelUsecase) GetManufacturerWithModels(ctx context.Context) ([]*ManufacturerWithModels, error) {
	list, err := u.repo.GetManufacturerWithModels(ctx)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	listMap := make(map[string][]string)
	for _, model := range list {
		listMap[model.Manufacturer] = append(listMap[model.Manufacturer], model.Name)
	}

	res := make([]*ManufacturerWithModels, len(listMap))
	i := 0
	for manufacturer, modelNames := range listMap {
		if res[i] == nil {
			res[i] = &ManufacturerWithModels{}
		}
		res[i].Manufacturer = manufacturer
		res[i].ModelNames = modelNames
		i++
	}
	return res, nil
}
