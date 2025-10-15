package data

import (
	"context"
	"errors"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/modelbilling"
	"nova/internal/kit"
)

type modelBillingRepo struct {
	data *Data
	log  *log.Helper
}

// NewModelRepo 初始化Repo
func NewModelBillingRepo(data *Data, logger log.Logger) biz.ModelBillingRepo {
	return &modelBillingRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *modelBillingRepo) UpsertBatch(ctx context.Context, bizModelBillings []biz.ModelBilling) error {
	builders := make([]*ent.ModelBillingCreate, len(bizModelBillings))
	for i, bizModelBilling := range bizModelBillings {
		builders[i] = r.data.db.ModelBilling.
			Create().
			SetUUID(bizModelBilling.UUID).
			SetLogID(bizModelBilling.LogId).
			SetUsername(bizModelBilling.Username).
			SetLogType(bizModelBilling.LogType).
			SetContent(bizModelBilling.Content).
			SetTokenName(bizModelBilling.TokenName).
			SetModelName(bizModelBilling.ModelName).
			SetQuota(bizModelBilling.Quota).
			SetPromptTokens(bizModelBilling.PromptTokens).
			SetCompletionTokens(bizModelBilling.CompletionTokens).
			SetTotalTokens(bizModelBilling.TotalTokens).
			SetAmount(bizModelBilling.Amount).
			SetChannel(bizModelBilling.Channel).
			SetRequestID(bizModelBilling.RequestId).
			SetElapsedTime(bizModelBilling.ElapsedTime).
			SetIsStream(bizModelBilling.IsStream).
			SetSystemPromptReset(bizModelBilling.SystemPromptReset).
			SetLogCreatedAt(bizModelBilling.LogCreatedAt).
			SetLogDay(bizModelBilling.LogDay).
			SetLogMonth(bizModelBilling.LogMonth)
	}
	return r.data.db.ModelBilling.CreateBulk(builders...).
		OnConflictColumns(modelbilling.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *modelBillingRepo) Get(ctx context.Context, uuid uuid.UUID) (*biz.ModelBilling, error) {
	modelBilling, err := r.data.db.ModelBilling.Query().
		Where(modelbilling.UUID(uuid)).
		First(ctx)
	if err != nil {
		return nil, err
	}
	result := &biz.ModelBilling{}
	if err := copier.Copy(result, modelBilling); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *modelBillingRepo) List(ctx context.Context, params *biz.ListModelBillingSearchParams, page *kit.PageRequest) ([]*biz.ModelBilling, error) {
	models, err := r.buildQuery(params, page).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*biz.ModelBilling, 0)
	if err := copier.Copy(&result, models); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *modelBillingRepo) buildQuery(p *biz.ListModelBillingSearchParams, page *kit.PageRequest) *ent.ModelBillingQuery {
	query := r.data.db.ModelBilling.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, modelbilling.Columns)
	return query
}

func (r *modelBillingRepo) applyFilters(query *ent.ModelBillingQuery, p *biz.ListModelBillingSearchParams) *ent.ModelBillingQuery {
	if p.Times != nil {
		times := make([]time.Time, 0, len(p.Times))
		for _, s := range p.Times {
			if t, err := time.Parse(time.DateTime, s.GetValue()); err == nil {
				times = append(times, t)
			}
		}
		if len(times) > 0 {
			query = query.Where(modelbilling.LogCreatedAtGTE(times[0]), modelbilling.LogCreatedAtLTE(times[len(times)-1]))
		}
	}
	if p.ModelName != nil {
		query = query.Where(modelbilling.ModelNameContains(p.ModelName.GetValue()))
	}
	if p.Username != nil {
		query = query.Where(modelbilling.UsernameContains(p.Username.GetValue()))
	}
	if p.TokenName != nil {
		query = query.Where(modelbilling.TokenNameContains(p.TokenName.GetValue()))
	}
	return query
}

func (r *modelBillingRepo) Total(ctx context.Context, params *biz.ListModelBillingSearchParams) (int, error) {
	query := r.data.db.ModelBilling.Query()
	query = r.applyFilters(query, params)
	return query.Count(ctx)
}

func (r *modelBillingRepo) TopN(ctx context.Context, params *biz.AggregateModelBillingBaseParams, topN int64) ([]*biz.ModelBilling, error) {
	return r.sqlToRecords(ctx, func(selector *sql.Selector) {
		columns, groupBy := r.levelColumnsAndGroupBy(params.Level)

		selector.Select(r.amountColumns()...).AppendSelect(columns...).GroupBy(groupBy)
		r.applyAggregateBaseFilters(selector, params)

		selector.OrderBy(sql.Desc(r.resourceOrderBy(params.Resource)))
		if topN > 0 {
			selector.Limit(int(topN))
		}
	})
}

func (r *modelBillingRepo) sqlToRecords(ctx context.Context, sql func(s *sql.Selector)) ([]*biz.ModelBilling, error) {
	var res []*biz.ModelBilling
	err := r.data.db.ModelBilling.Query().
		Modify(sql).
		Scan(ctx, &res)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (r *modelBillingRepo) levelColumnsAndGroupBy(level biz.ModelBillingLevel) (columns []string, groupBy string) {
	switch level {
	case biz.ModelBillingLevelSystem:
		return []string{modelbilling.FieldModelName}, modelbilling.FieldModelName
	case biz.ModelBillingLevelSystemWorkspace:
		return []string{modelbilling.FieldTokenName}, modelbilling.FieldTokenName
	case biz.ModelBillingLevelModel:
		return []string{modelbilling.FieldTokenName}, modelbilling.FieldTokenName
	case biz.ModelBillingLevelWorkspaceUser:
		return []string{modelbilling.FieldUsername}, modelbilling.FieldUsername
	case biz.ModelBillingLevelWorkspaceModel:
		return []string{modelbilling.FieldModelName}, modelbilling.FieldModelName
	case biz.ModelBillingLevelUser:
		return []string{modelbilling.FieldModelName}, modelbilling.FieldModelName
	default:
		return nil, ""
	}
}

func (r *modelBillingRepo) amountColumns() (subQueryColumns []string) {
	return []string{
		sql.As(sql.Count(modelbilling.FieldID), biz.CallTimes),
		sql.As(sql.Sum(modelbilling.FieldAmount), modelbilling.FieldAmount),
		sql.As(sql.Sum(modelbilling.FieldTotalTokens), modelbilling.FieldTotalTokens),
		sql.As(sql.Sum(modelbilling.FieldPromptTokens), modelbilling.FieldPromptTokens),
		sql.As(sql.Sum(modelbilling.FieldCompletionTokens), modelbilling.FieldCompletionTokens),
		sql.As(sql.Count(sql.Distinct(modelbilling.FieldTokenName)), biz.TotalWorkspaces),
		sql.As(sql.Count(sql.Distinct(modelbilling.FieldUsername)), biz.TotalUsers),
	}
}

func (r *modelBillingRepo) applyAggregateBaseFilters(s *sql.Selector, p *biz.AggregateModelBillingBaseParams) {
	if !p.CreatedAtBegin.IsZero() {
		modelbilling.LogCreatedAtGTE(p.CreatedAtBegin)(s)
	}
	if !p.CreatedAtEnd.IsZero() {
		modelbilling.LogCreatedAtLTE(p.CreatedAtEnd)(s)
	}
	if p.ModelName != "" {
		modelbilling.ModelName(p.ModelName)(s)
	}
	if p.Workspace != "" {
		modelbilling.TokenName(p.Workspace)(s)
	}
}

func (r *modelBillingRepo) resourceOrderBy(resource biz.ModelBillingResource) string {
	switch resource {
	case biz.ModelBillingResourceCallTimes:
		return biz.CallTimes
	case biz.ModelBillingResourceAmount:
		return modelbilling.FieldAmount
	default:
		return ""
	}
}

func (r *modelBillingRepo) TopNAmount(ctx context.Context, params *biz.AggregateModelBillingBaseParams, topN int64) ([]*biz.ModelBilling, error) {
	return r.sqlToRecords(ctx, func(selector *sql.Selector) {
		columns, groupBy := r.levelColumnsAndGroupBy(params.Level)

		selector.Select(r.amountColumns()...).AppendSelect(columns...).GroupBy(groupBy)
		r.applyAggregateBaseFilters(selector, params)

		selector.OrderBy(sql.Desc(r.resourceOrderBy(params.Resource)))
		if topN > 0 {
			selector.Limit(int(topN))
		}
	})
}

func (r *modelBillingRepo) TimelineAggregate(ctx context.Context, model *biz.TimelineAggregateModel) ([]*biz.ModelBilling, error) {
	var sqlExpr func(s *sql.Selector)

	switch model.Level {
	case biz.ModelBillingLevelSystem:
		model.ModelNames = r.getTopModelsByAmount(ctx, model, 5)
	case biz.ModelBillingLevelSystemWorkspace:
		model.Workspaces = r.getTopWorkspacesByAmount(ctx, model, 5)
	case biz.ModelBillingLevelModel:
		model.Workspaces = r.getTopWorkspacesByAmount(ctx, model, 5)
	case biz.ModelBillingLevelWorkspaceModel:
		model.ModelNames = r.getTopModelsByAmount(ctx, model, 5)
	case biz.ModelBillingLevelUser:
	default:
		return nil, errors.New("unsupported timeline aggregate target")
	}

	sqlExpr = func(selector *sql.Selector) {
		columns, groupBy := r.levelColumnsAndGroupBy(model.Level)
		timelineUnitColumn := r.timelineUintColumn(model.TimelineUnit)
		selector.
			Select(r.amountColumns()...)
		if model.TimelineUnit == biz.ModelBillingTimelineUnitDate {
			selector.
				AppendSelect(columns...).
				AppendSelect(timelineUnitColumn).
				GroupBy(groupBy)
		} else {
			selector.AppendSelect(timelineUnitColumn)
		}
		selector.GroupBy(timelineUnitColumn)
		r.applyTimelineFilters(selector, model)
		selector.OrderBy(timelineUnitColumn)
	}
	allStats, err := r.sqlToRecords(ctx, sqlExpr)
	if err != nil {
		return nil, err
	}

	return allStats, nil
}

func (r *modelBillingRepo) getTopModelsByAmount(ctx context.Context, model *biz.TimelineAggregateModel, topn int) []string {
	params := &biz.AggregateModelBillingBaseParams{
		CreatedAtBegin: model.CreatedAtBegin,
		CreatedAtEnd:   model.CreatedAtEnd,
		Level:          model.Level,
		Resource:       biz.ModelBillingResourceAmount,
		Workspace:      model.Workspace,
		ModelName:      model.ModelName,
	}
	list, err := r.TopNAmount(ctx, params, 5)
	if err != nil {
		return nil
	}
	result := make([]string, 0, 5)
	for _, modelBilling := range list {
		result = append(result, modelBilling.ModelName)
	}
	return result
}

func (r *modelBillingRepo) getTopWorkspacesByAmount(ctx context.Context, model *biz.TimelineAggregateModel, topn int) []string {
	params := &biz.AggregateModelBillingBaseParams{
		CreatedAtBegin: model.CreatedAtBegin,
		CreatedAtEnd:   model.CreatedAtEnd,
		Level:          model.Level,
		Resource:       biz.ModelBillingResourceAmount,
		ModelName:      model.ModelName,
	}
	list, err := r.TopNAmount(ctx, params, 5)
	if err != nil {
		return nil
	}
	result := make([]string, 0, 5)
	for _, modelBilling := range list {
		result = append(result, modelBilling.TokenName)
	}
	return result
}

func (r *modelBillingRepo) timelineUintColumn(timelineUint biz.ModelBillingTimelineUnit) string {
	switch timelineUint {
	case biz.ModelBillingTimelineUnitDate:
		return modelbilling.FieldLogDay
	case biz.ModelBillingTimelineUnitMonth:
		return modelbilling.FieldLogMonth
	}

	return ""
}

func (r *modelBillingRepo) applyTimelineFilters(s *sql.Selector, p *biz.TimelineAggregateModel) {
	if !p.CreatedAtBegin.IsZero() {
		modelbilling.LogCreatedAtGTE(p.CreatedAtBegin)(s)
	}
	if !p.CreatedAtEnd.IsZero() {
		modelbilling.LogCreatedAtLTE(p.CreatedAtEnd)(s)
	}
	if p.ModelName != "" {
		modelbilling.ModelName(p.ModelName)(s)
	}
	if p.Workspace != "" {
		modelbilling.TokenName(p.Workspace)(s)
	}
	if p.Username != "" {
		modelbilling.Username(p.Username)(s)
	}
	if p.ApiKey != "" {
		modelbilling.TokenName(p.ApiKey)(s)
	}
	if p.ModelNames != nil {
		modelbilling.ModelNameIn(p.ModelNames...)(s)
	}
	if p.Workspaces != nil {
		modelbilling.TokenNameIn(p.Workspaces...)(s)
	}
}

func (r *modelBillingRepo) AggregateList(
	ctx context.Context,
	params *biz.AggregateModelBillingBaseParams,
	page *kit.PageRequest,
) ([]*biz.ModelBilling, error) {
	return r.sqlToRecords(ctx, func(selector *sql.Selector) {
		columns, groupBys := r.searchListLevelColumnsAndGroupBys(params.Level)
		columns = slices.Concat(columns, r.amountColumns())
		selector.
			Select(columns...).
			GroupBy(groupBys...)
		r.applySearchFilters(selector, params)
		selector.OrderBy(sql.Desc(modelbilling.FieldAmount))

		applyPaginationWithOptions(
			selector,
			page,
			paginationOption{
				NoUseDefaultOrder: true,
				ValidColumns:      columns,
			},
		)
	})
}

func (r *modelBillingRepo) AggregateTotal(
	ctx context.Context,
	params *biz.AggregateModelBillingBaseParams,
) (int, error) {
	return r.data.db.ModelBilling.Query().Modify(
		func(selector *sql.Selector) {
			subSelector := selector.Clone()
			columns, groupBys := r.searchListLevelColumnsAndGroupBys(params.Level)
			columns = slices.Concat(columns, r.amountColumns())
			subSelector.
				Select(columns...).
				GroupBy(groupBys...)
			r.applySearchFilters(subSelector, params)

			selector.From(subSelector)
		}).
		Aggregate(ent.Count()).
		Int(ctx)
}

func (r *modelBillingRepo) searchListLevelColumnsAndGroupBys(level biz.ModelBillingLevel) (columns []string, groupBy []string) {
	switch level {
	case biz.ModelBillingLevelSystem:
		return []string{modelbilling.FieldModelName}, []string{modelbilling.FieldModelName}
	case biz.ModelBillingLevelSystemWorkspace:
		return []string{modelbilling.FieldTokenName}, []string{modelbilling.FieldTokenName}
	case biz.ModelBillingLevelModel:
		return []string{modelbilling.FieldTokenName}, []string{modelbilling.FieldTokenName}
	case biz.ModelBillingLevelWorkspaceUser:
		return []string{modelbilling.FieldUsername, modelbilling.FieldModelName, modelbilling.FieldTokenName},
			[]string{modelbilling.FieldUsername, modelbilling.FieldModelName, modelbilling.FieldTokenName}
	case biz.ModelBillingLevelUser:
		return []string{modelbilling.FieldModelName}, []string{modelbilling.FieldModelName}
	default:
		return nil, nil
	}
}

func (r *modelBillingRepo) applySearchFilters(s *sql.Selector, p *biz.AggregateModelBillingBaseParams) {
	if !p.CreatedAtBegin.IsZero() {
		modelbilling.LogCreatedAtGTE(p.CreatedAtBegin)(s)
	}
	if !p.CreatedAtEnd.IsZero() {
		modelbilling.LogCreatedAtLTE(p.CreatedAtEnd)(s)
	}
	if p.ModelName != "" {
		modelbilling.ModelName(p.ModelName)(s)
	}
	if p.Workspace != "" {
		modelbilling.TokenName(p.Workspace)(s)
	}
	if p.Username != "" {
		modelbilling.Username(p.Username)(s)
	}
	if p.ApiKey != "" {
		modelbilling.TokenName(p.ApiKey)(s)
	}
}

func (r *modelBillingRepo) AggregateAmountTotal(
	ctx context.Context,
	params *biz.AggregateModelBillingBaseParams,
) (int64, error) {
	billing, err := r.sqlToRecord(ctx, func(selector *sql.Selector) {
		columns := r.amountTotalColumns()
		selector.Select(columns...)
		r.applySearchFilters(selector, params)
	})
	if err != nil {
		return 0, err
	}

	if billing == nil {
		return 0, nil
	}
	return billing.Amount, nil
}

func (r *modelBillingRepo) amountTotalColumns() (subQueryColumns []string) {
	return []string{
		sql.As(sql.Sum(modelbilling.FieldAmount), modelbilling.FieldAmount),
	}
}

func (r *modelBillingRepo) sqlToRecord(ctx context.Context, sql func(s *sql.Selector)) (*biz.ModelBilling, error) {
	amount := make([]*biz.ModelBilling, 0, 1)
	err := r.data.db.ModelBilling.Query().
		Modify(sql).
		Scan(ctx, &amount)
	if err != nil {
		return nil, err
	}
	return amount[0], nil
}

func (r *modelBillingRepo) ModelOverview(
	ctx context.Context,
	params *biz.AggregateModelBillingBaseParams,
) (*biz.ModelBilling, error) {
	return r.ModelOverviewSqlToRecords(ctx, func(selector *sql.Selector) {
		columns := r.amountColumns()
		selector.Select(columns...)
		r.applySearchFilters(selector, params)
		selector.OrderBy(sql.Desc(modelbilling.FieldAmount))
	})
}

func (r *modelBillingRepo) ModelOverviewSqlToRecords(ctx context.Context, sql func(s *sql.Selector)) (*biz.ModelBilling, error) {
	res := make([]*biz.ModelBilling, 0, 1)
	err := r.data.db.ModelBilling.Query().
		Modify(sql).Scan(ctx, &res)
	if err != nil {
		return nil, err
	}

	return res[0], nil
}
