package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"

	"nova/internal/biz/one_api"
	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"
	v1 "nova/protos/auc/v1"
)

type ModelBilling struct {
	ID                int64     `json:"id"`
	UUID              uuid.UUID `json:"uuid"`
	LogId             int64     `json:"log_id"`
	Username          string    `json:"username"`
	LogType           int64     `json:"log_type"`
	Content           string    `json:"content"`
	TokenName         string    `json:"token_name"`
	ModelName         string    `json:"model_name"`
	Quota             int64     `json:"quota"`
	PromptTokens      int64     `json:"prompt_tokens"`
	CompletionTokens  int64     `json:"completion_tokens"`
	TotalTokens       int64     `json:"total_tokens"`
	Amount            int64     `json:"amount"`
	Channel           int64     `json:"channel"`
	RequestId         string    `json:"request_id"`
	ElapsedTime       int64     `json:"elapsed_time"`
	IsStream          bool      `json:"is_stream"`
	SystemPromptReset bool      `json:"system_prompt_reset"`
	LogCreatedAt      time.Time `json:"log_created_at"`
	LogDay            string    `json:"log_day"`
	LogMonth          string    `json:"log_month"`
	CallTimes         int64     `json:"call_times"`
	TotalWorkspaces   int64     `json:"total_workspaces"`
	TotalUsers        int64     `json:"total_users"`
	Edges             ModeBillingEdges
}

type ModeBillingEdges struct{}

type ListModelBillingSearchParams struct {
	Times     []*wrappers.StringValue
	ModelName *wrappers.StringValue
	Username  *wrappers.StringValue
	TokenName *wrappers.StringValue
}

type QueryTotalTokensParams struct {
	StartTime  string   `json:"startTime"`
	EndTime    string   `json:"endTime"`
	ModelNames []string `json:"modelNames"`
	Usernames  []string `json:"userNames"`
	TokenNames []string `json:"tokenNames"`
}

type QueryTotalTokensResp struct {
	LogDay      string `json:"log_day"`
	ModelName   string `json:"model_name"`
	Username    string `json:"username"`
	TokenName   string `json:"token_name"`
	TotalTokens string `json:"total_tokens"`
}

type ModelBillingMaps struct {
	WorkspaceMap map[string]map[string][]Billing
	SystemMap    map[string][]Billing
	BaseCost     []Billing
}

const (
	CallTimes       string = "call_times"
	TotalWorkspaces string = "total_workspaces"
	TotalUsers      string = "total_users"
)

type ModelBillingLevel string

const (
	ModelBillingLevelSystem          ModelBillingLevel = "system"
	ModelBillingLevelSystemWorkspace ModelBillingLevel = "system_workspace"
	ModelBillingLevelModel           ModelBillingLevel = "model"
	ModelBillingLevelWorkspaceUser   ModelBillingLevel = "workspace_user"
	ModelBillingLevelWorkspaceModel  ModelBillingLevel = "workspace_model"
	ModelBillingLevelUser            ModelBillingLevel = "user"
)

type ModelBillingTimelineUnit string

const (
	ModelBillingTimelineUnitDate  ModelBillingTimelineUnit = "date"
	ModelBillingTimelineUnitMonth ModelBillingTimelineUnit = "month"
)

type ModelBillingResource string

const (
	ModelBillingResourceCallTimes        ModelBillingResource = "call_times"
	ModelBillingResourceAmount           ModelBillingResource = "amount"
	ModelBillingResourceTotalTokens      ModelBillingResource = "total_tokens"
	ModelBillingResourcePromptTokens     ModelBillingResource = "prompt_tokens"
	ModelBillingResourceCompletionTokens ModelBillingResource = "completion_tokens"
)

type AggregateModelBillingBaseParams struct {
	CreatedAtBegin time.Time
	CreatedAtEnd   time.Time
	Resource       ModelBillingResource `validate:"omitempty,oneof=call_times amount total_tokens"`
	Level          ModelBillingLevel    `validate:"omitempty,oneof=system system_workspace model workspace_user workspace_model user"`
	Manufacturer   string               `validate:"required_if=Level model"`
	ModelName      string               `validate:"required_if=Level model"`
	Workspace      string               `validate:"required_if=Level workspace_user,required_if=Level workspace_model"`
	Username       string
	ApiKey         string
}

const modelNamePrefix = "gen-studio-"

type ModelBillingRepo interface {
	UpsertBatch(ctx context.Context, bizModelBillings []ModelBilling) error
	Get(ctx context.Context, uuid uuid.UUID) (*ModelBilling, error)
	Total(ctx context.Context, params *ListModelBillingSearchParams) (int, error)
	List(ctx context.Context, params *ListModelBillingSearchParams, page *kit.PageRequest) ([]*ModelBilling, error)
	TopN(ctx context.Context, params *AggregateModelBillingBaseParams, topN int64) ([]*ModelBilling, error)
	TopNAmount(ctx context.Context, params *AggregateModelBillingBaseParams, topN int64) ([]*ModelBilling, error)
	TimelineAggregate(ctx context.Context, model *TimelineAggregateModel) ([]*ModelBilling, error)
	AggregateList(ctx context.Context, params *AggregateModelBillingBaseParams, page *kit.PageRequest) ([]*ModelBilling, error)
	AggregateTotal(ctx context.Context, params *AggregateModelBillingBaseParams) (int, error)
	ModelOverview(ctx context.Context, params *AggregateModelBillingBaseParams) (*ModelBilling, error)
	AggregateAmountTotal(ctx context.Context, params *AggregateModelBillingBaseParams) (int64, error)
}

type ModelBillingUsecase struct {
	repo        ModelBillingRepo
	billing     BillingRepo
	model       ModelRepo
	rpc         rpc.IRpcClient
	log         *log.Helper
	handleError *cerrors.HandleError
}

func NewModelBillingUsecase(repo ModelBillingRepo, billing BillingRepo, model ModelRepo, rpc rpc.IRpcClient, logger log.Logger) *ModelBillingUsecase {
	return &ModelBillingUsecase{
		repo:        repo,
		billing:     billing,
		model:       model,
		rpc:         rpc,
		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

func (u *ModelBillingUsecase) GenerateUUID(logID int64) uuid.UUID {
	return kit.GeneratorUUID(strconv.Itoa(int(logID)))
}

func (u *ModelBillingUsecase) UpsertBatch(ctx context.Context, modelBillings []ModelBilling) error {
	return u.repo.UpsertBatch(ctx, modelBillings)
}

func (u *ModelBillingUsecase) Get(ctx context.Context, uuid uuid.UUID) (*ModelBilling, error) {
	modelBilling, err := u.repo.Get(ctx, uuid)
	if err != nil {
		return nil, err
	}
	return modelBilling, nil
}

func (u *ModelBillingUsecase) List(ctx context.Context, params *ListModelBillingSearchParams, page *kit.PageRequest) ([]*ModelBilling, error) {
	modelBillings, err := u.repo.List(ctx, params, page)
	if err != nil {
		return nil, err
	}
	return modelBillings, nil
}

func (u *ModelBillingUsecase) Total(ctx context.Context, params *ListModelBillingSearchParams) (int, error) {
	return u.repo.Total(ctx, params)
}

func (u *ModelBillingUsecase) FetchLog(ctx context.Context, startAt, endAt time.Time, offset time.Duration) error {
	aucClient, err := u.rpc.ConfigMapService()
	if err != nil {
		return u.handleError.ErrInternal(ctx, err)
	}
	configMap, err := aucClient.GetConfigMap(ctx, &v1.GetConfigMapRequest{Key: one_api.OneApiConfig})
	if err != nil {
		return u.handleError.ErrInternal(ctx, err)
	}

	var config one_api.OneApiClient
	err = json.Unmarshal([]byte(configMap.Value), &config)
	if err != nil {
		return err
	}
	client := one_api.NewOneApiClient(config.BaseURL, config.Token)
	return u.recordModelBilling(ctx, client, startAt.Add(-offset), endAt.Add(-offset))
}

func (u *ModelBillingUsecase) recordModelBilling(ctx context.Context, client *one_api.OneApiClient, startAt, endAt time.Time) error {
	page := 0
	pageSize := 10
	var res []ModelBilling
	for {
		req := one_api.LogRequest{
			P:              page,
			Type:           2,
			StartTimestamp: startAt.Unix(),
			EndTimestamp:   endAt.Unix(),
		}
		logData, err := client.FetchLog(req)
		if err != nil {
			return fmt.Errorf("failed to fetch logs: %w", err)
		}
		res = append(res, u.logDataToModelBillings(ctx, logData)...)
		if len(logData) < pageSize {
			break
		}
		page++
	}
	return u.repo.UpsertBatch(ctx, res)
}

func (u *ModelBillingUsecase) logDataToModelBillings(ctx context.Context, data []one_api.LogData) []ModelBilling {
	res := make([]ModelBilling, 0)
	modelBillingMaps, err := u.getModelBillingMaps(ctx)
	if err != nil {
		return nil
	}
	re := regexp.MustCompile(`倍率：(\d+\.?\d*) × (\d+\.?\d*) × (\d+\.?\d*)`)
	for _, datum := range data {
		if len(datum.ModelName) < len(modelNamePrefix) || !strings.HasPrefix(datum.ModelName, modelNamePrefix) {
			continue
		}

		modelName := strings.TrimPrefix(datum.ModelName, modelNamePrefix)
		promptTokensCost, completionTokensCost := u.getTokenCost(modelBillingMaps, modelName, datum.TokenName)
		multiplier := 1.0
		matches := re.FindStringSubmatch(datum.Content)
		if len(matches) >= 3 {
			if m, err := strconv.ParseFloat(matches[2], 64); err == nil {
				multiplier = m
			}
		}

		amount := (datum.PromptTokens*promptTokensCost + datum.CompletionTokens*completionTokensCost*int64(multiplier*100)/100) / 1000
		res = append(res, ModelBilling{
			UUID:              u.GenerateUUID(datum.Id),
			LogId:             datum.Id,
			Username:          datum.Username,
			LogType:           datum.Type,
			Content:           datum.Content,
			TokenName:         datum.TokenName,
			ModelName:         datum.ModelName,
			Quota:             datum.Quota,
			PromptTokens:      datum.PromptTokens,
			CompletionTokens:  datum.CompletionTokens,
			TotalTokens:       datum.PromptTokens + datum.CompletionTokens,
			Amount:            amount,
			Channel:           datum.Channel,
			RequestId:         datum.RequestId,
			ElapsedTime:       datum.ElapsedTime,
			IsStream:          datum.IsStream,
			SystemPromptReset: datum.SystemPromptReset,
			LogCreatedAt:      time.Unix(datum.CreatedAt, 0),
			LogDay:            time.Unix(datum.CreatedAt, 0).Format(time.DateOnly),
			LogMonth:          time.Unix(datum.CreatedAt, 0).Format("2006-01"),
		})
	}
	return res
}

func (u *ModelBillingUsecase) getModelBillingMaps(ctx context.Context) (*ModelBillingMaps, error) {
	workspaceMap := make(map[string]map[string][]Billing)
	systemMap := make(map[string][]Billing)
	baseCost := make([]Billing, 0, 2)
	list, err := u.billing.GetAllBillingsByResource(ctx, BillingResourceModel)
	if err != nil {
		return nil, err
	}
	for _, billing := range list {
		if billing.Level == BillingLevelWorkspace {
			if workspaceMap[billing.Data.Model.Model] == nil {
				workspaceMap[billing.Data.Model.Model] = make(map[string][]Billing)
			}
			workspaceMap[billing.Data.Model.Model][billing.WorkspaceName] = append(workspaceMap[billing.Data.Model.Model][billing.WorkspaceName], *billing)
		}
		if billing.Level == BillingLevelSystem && billing.Data.Model.Manufacturer != "all" && billing.Data.Model.Model != "all" {
			systemMap[billing.Data.Model.Model] = append(systemMap[billing.Data.Model.Model], *billing)
		}
		if billing.Data.Model.Manufacturer == "all" && billing.Data.Model.Model == "all" {
			baseCost = append(baseCost, *billing)
		}
	}
	return &ModelBillingMaps{
		WorkspaceMap: workspaceMap,
		SystemMap:    systemMap,
		BaseCost:     baseCost,
	}, nil
}

func (u *ModelBillingUsecase) getTokenCost(modelBillingMaps *ModelBillingMaps, modelName, workspace string) (int64, int64) {
	if modelBillingWorkspaceMap, ok := modelBillingMaps.WorkspaceMap[modelName]; ok {
		if modelBillings, ok := modelBillingWorkspaceMap[workspace]; ok {
			return findCost(modelBillings)
		}
	}

	if modelBillings, ok := modelBillingMaps.SystemMap[modelName]; ok {
		return findCost(modelBillings)
	}

	return findCost(modelBillingMaps.BaseCost)
}

func findCost(modelBillings []Billing) (int64, int64) {
	var promptTokensCost int64
	var completionTokensCost int64
	for _, modelBilling := range modelBillings {
		if strings.Contains(modelBilling.Name, PromptToken) {
			promptTokensCost = modelBilling.Cost
		} else if strings.Contains(modelBilling.Name, CompletionToken) {
			completionTokensCost = modelBilling.Cost
		}
	}
	return promptTokensCost, completionTokensCost
}

func (u *ModelBillingUsecase) TopN(ctx context.Context, params *AggregateModelBillingBaseParams, topN int64) ([]TopNItem, error) {
	if err := kit.Validate(params); err != nil {
		return nil, u.handleError.ErrInvalidInput(ctx, err)
	}
	if topN == 0 {
		topN = 5
	}
	modelBillings, err := u.repo.TopN(ctx, params, topN)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	topNItems := make([]TopNItem, len(modelBillings))
	for i, modelBilling := range modelBillings {
		topNItems[i] = TopNItem{
			Name:  u.getNameByLevel(params.Level, modelBilling),
			Value: u.getAmountByResource(params.Resource, modelBilling),
		}
	}
	return topNItems, nil
}

func (u *ModelBillingUsecase) TopNAmount(ctx context.Context, params *AggregateModelBillingBaseParams, topN int64) ([]TopNItem, error) {
	if err := kit.Validate(params); err != nil {
		return nil, u.handleError.ErrInvalidInput(ctx, err)
	}
	if topN == 0 {
		topN = 5
	}
	modelBillings, err := u.repo.TopNAmount(ctx, params, topN)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	topNItems := make([]TopNItem, len(modelBillings))
	for i, modelBilling := range modelBillings {
		topNItems[i] = TopNItem{
			Name:  u.getNameByLevel(params.Level, modelBilling),
			Value: u.getAmountByResource(params.Resource, modelBilling),
		}
	}
	return topNItems, nil
}

func (u *ModelBillingUsecase) getNameByLevel(level ModelBillingLevel, modelBilling *ModelBilling) string {
	switch level {
	case ModelBillingLevelSystem:
		return modelBilling.ModelName
	case ModelBillingLevelSystemWorkspace:
		return modelBilling.TokenName
	case ModelBillingLevelModel:
		return modelBilling.TokenName
	case ModelBillingLevelWorkspaceUser:
		return modelBilling.Username
	case ModelBillingLevelWorkspaceModel:
		return modelBilling.ModelName
	case ModelBillingLevelUser:
		return modelBilling.ModelName
	default:
		return ""
	}
}

func (u *ModelBillingUsecase) getAmountByResource(resource ModelBillingResource, modelBilling *ModelBilling) int64 {
	switch resource {
	case ModelBillingResourceCallTimes:
		return modelBilling.CallTimes
	case ModelBillingResourceAmount:
		return modelBilling.Amount
	case ModelBillingResourceTotalTokens:
		return modelBilling.TotalTokens
	case ModelBillingResourcePromptTokens:
		return modelBilling.PromptTokens
	case ModelBillingResourceCompletionTokens:
		return modelBilling.CompletionTokens
	default:
		return 0
	}
}

type TimelineAggregateModel struct {
	CreatedAtBegin time.Time
	CreatedAtEnd   time.Time
	TimelineUnit   ModelBillingTimelineUnit `validate:"required,oneof=date month"`
	Level          ModelBillingLevel        `validate:"oneof=system system_workspace model workspace_user workspace_model user"`
	Resource       ModelBillingResource     `validate:"omitempty,oneof=call_times amount total_tokens prompt_tokens completion_tokens"`
	Manufacturer   string                   `validate:"required_if=Level model"`
	ModelName      string                   `validate:"required_if=Level model"`
	Workspace      string                   `validate:"required_if=Level workspace_user,required_if=Level workspace_model"`
	Username       string
	ApiKey         string
	ModelNames     []string
	Workspaces     []string
}

type TimelineAggregateModelItem struct {
	Name   string
	Time   string
	Amount int64
}

type TimelineAggregateModelResp struct {
	Name string
	List []TimelineAggregateModelItem
}

func (u *ModelBillingUsecase) TimelineAggregate(ctx context.Context, model *TimelineAggregateModel) ([]TimelineAggregateModelResp, error) {
	if err := kit.Validate(model); err != nil {
		return nil, u.handleError.ErrInvalidInput(ctx, err)
	}

	records, err := u.repo.TimelineAggregate(ctx, model)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	resourceList := u.getResourceList(model.Level, model.Resource)
	nameToaggregates := u.getTimelineAggregateRes(records, model, resourceList)

	timelineAggregates := make([]TimelineAggregateModelResp, 0)
	for name, aggregates := range nameToaggregates {
		timelineAggregates = append(timelineAggregates, TimelineAggregateModelResp{
			Name: name,
			List: aggregates,
		})
	}

	return timelineAggregates, nil
}

func (u *ModelBillingUsecase) getResourceList(level ModelBillingLevel, resource ModelBillingResource) []ModelBillingResource {
	switch level {
	case ModelBillingLevelUser:
		return []ModelBillingResource{resource}
	default:
		return []ModelBillingResource{ModelBillingResourceCallTimes, ModelBillingResourceAmount, ModelBillingResourceTotalTokens}
	}
}

func (u *ModelBillingUsecase) getTimelineAggregateRes(records []*ModelBilling, model *TimelineAggregateModel,
	resourceList []ModelBillingResource,
) map[string][]TimelineAggregateModelItem {
	nameToaggregates := make(map[string][]TimelineAggregateModelItem)
	for _, record := range records {
		for _, resource := range resourceList {
			if nameToaggregates[string(resource)] == nil {
				nameToaggregates[string(resource)] = make([]TimelineAggregateModelItem, 0)
			}
			nameToaggregates[string(resource)] = append(nameToaggregates[string(resource)], TimelineAggregateModelItem{
				Name:   u.getNameByLevel(model.Level, record),
				Time:   u.getTimeByTimelineUnit(model.TimelineUnit, record),
				Amount: u.getAmountByResource(resource, record),
			})
		}
	}
	return nameToaggregates
}

func (u *ModelBillingUsecase) getTimeByTimelineUnit(timelineUnit ModelBillingTimelineUnit, modelBilling *ModelBilling) string {
	switch timelineUnit {
	case ModelBillingTimelineUnitDate:
		return modelBilling.LogDay
	case ModelBillingTimelineUnitMonth:
		return modelBilling.LogMonth
	default:
		return modelBilling.LogCreatedAt.Format(time.RFC3339)
	}
}

func (u *ModelBillingUsecase) AggregateTotal(ctx context.Context, params *AggregateModelBillingBaseParams) (int, error) {
	if err := kit.Validate(params); err != nil {
		return 0, u.handleError.ErrInvalidInput(ctx, err)
	}
	return u.repo.AggregateTotal(ctx, params)
}

type ModelBillingResp struct {
	Username             string `json:"username"`
	TokenName            string `json:"token_name"`
	ApiKey               string `json:"apiKey"`
	Workspace            string `json:"workspace`
	ModelName            string `json:"model_name"`
	PromptTokens         int64  `json:"prompt_tokens"`
	CompletionTokens     int64  `json:"completion_tokens"`
	PromptTokenPrice     int64  `json:"promptTokenPrice"`
	CompletionTokenPrice int64  `json:"completionTokenPrice"`
	TotalTokens          int64  `json:"total_tokens"`
	Amount               int64  `json:"amount"`
	CallTimes            int64  `json:"call_times"`
	TotalWorkspaces      int64  `json:"total_workspaces"`
	TotalUsers           int64  `json:"total_users"`
	Manufacturer         string `json:"manufacturer"`
	TotalCallTimes       int64  `json:"total_call_times"`
	TotalAmount          int64  `json:"total_amount"`
	AmountProportion     float64
}

func (u *ModelBillingUsecase) AggregateList(
	ctx context.Context,
	params *AggregateModelBillingBaseParams,
	page *kit.PageRequest,
) ([]*ModelBillingResp, error) {
	if err := kit.Validate(params); err != nil {
		return nil, u.handleError.ErrInvalidInput(ctx, err)
	}

	list, err := u.repo.AggregateList(ctx, params, page)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	res := make([]*ModelBillingResp, len(list))
	copier.Copy(&res, list)

	manufacturerMaps, err := u.getManufacturerWithModels(ctx)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	modelBillingMaps, err := u.getModelBillingMaps(ctx)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	totalAmount, err := u.repo.AggregateAmountTotal(ctx, params)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	for _, m := range res {
		modelName := m.ModelName
		if params.Level == ModelBillingLevelModel {
			modelName = params.ModelName
		}
		modelName = strings.TrimPrefix(modelName, modelNamePrefix)

		workspace := m.TokenName
		if params.Level == ModelBillingLevelUser {
			workspace = params.Workspace
		}

		promptTokensPrice, completionTokensPrice := int64(0), int64(0)
		if params.Level == ModelBillingLevelModel || params.Level == ModelBillingLevelUser {
			promptTokensPrice, completionTokensPrice = u.getTokenCost(modelBillingMaps, modelName, workspace)
		}

		m.Manufacturer = manufacturerMaps[modelName]
		m.PromptTokenPrice = promptTokensPrice
		m.CompletionTokenPrice = completionTokensPrice
		m.Workspace = m.TokenName
		m.TotalCallTimes = m.CallTimes
		m.TotalAmount = m.Amount
		m.ApiKey = m.TokenName
		if totalAmount == 0 {
			m.AmountProportion = 0
			continue
		}

		rawPercentage := float64(m.TotalAmount) / float64(totalAmount) * 100
		m.AmountProportion = math.Ceil(rawPercentage*100) / 100
	}

	return res, nil
}

func (u *ModelBillingUsecase) getManufacturerWithModels(ctx context.Context) (map[string]string, error) {
	list, err := u.model.GetManufacturerWithModels(ctx)
	if err != nil {
		return nil, err
	}

	listMap := make(map[string]string)
	for _, model := range list {
		listMap[model.Name] = model.Manufacturer
	}

	return listMap, nil
}

func (u *ModelBillingUsecase) ModelOverview(
	ctx context.Context,
	params *AggregateModelBillingBaseParams,
) (*ModelBillingResp, error) {
	if err := kit.Validate(params); err != nil {
		return nil, u.handleError.ErrInvalidInput(ctx, err)
	}

	modelBilling, err := u.repo.ModelOverview(ctx, params)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	res := &ModelBillingResp{}
	copier.Copy(&res, modelBilling)

	modelBillingMaps, err := u.getModelBillingMaps(ctx)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	modelName := strings.TrimPrefix(params.ModelName, modelNamePrefix)
	promptTokensPrice, completionTokensPrice := u.getTokenCost(modelBillingMaps, modelName, "")
	res.PromptTokenPrice = promptTokensPrice
	res.CompletionTokenPrice = completionTokensPrice
	res.TotalCallTimes = res.CallTimes
	res.TotalAmount = res.Amount
	res.Manufacturer = params.Manufacturer
	res.ModelName = params.ModelName
	res.ApiKey = res.TokenName
	return res, nil
}
