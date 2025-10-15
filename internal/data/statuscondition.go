package data

import (
	"context"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/statuscondition"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/jinzhu/copier"
)

type statusConditionRepo struct {
	data *Data
	log  *log.Helper
}

func NewStatusConditionRepo(data *Data, logger log.Logger) biz.StatusConditionRepo {
	return &statusConditionRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *statusConditionRepo) Create(ctx context.Context, bizStatusCondition *biz.StatusCondition) (*biz.StatusCondition, error) {
	detail, err := r.data.db.StatusCondition.
		Create().
		SetOwnerUUID(bizStatusCondition.OwnerUUID).
		SetOwnerType(bizStatusCondition.OwnerType).
		SetStatus(bizStatusCondition.Status).
		SetStatusText(bizStatusCondition.StatusText).
		SetMessage(bizStatusCondition.Message).
		SetLastTransitionTime(bizStatusCondition.LastTransitionTime).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return kit.AutoCopy(new(biz.StatusCondition), detail)
}

func (r *statusConditionRepo) List(ctx context.Context, params *biz.ListStatusConditionParams, page *kit.PageRequest) ([]*biz.StatusCondition, error) {
	var conditions []*biz.StatusCondition

	// Build the query with filters and pagination
	query := r.buildQuery(params, page)

	list, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	if err := copier.Copy(&conditions, list); err != nil {
		return conditions, err
	}

	return conditions, nil
}

func (r *statusConditionRepo) Total(ctx context.Context, params *biz.ListStatusConditionParams) (int, error) {
	// Start with the base query
	query := r.data.db.StatusCondition.Query()

	// Apply the same filters as used in the List method
	query = r.applyFilters(query, params)

	// Count the results with the applied filters
	return query.Count(ctx)
}

func (r *statusConditionRepo) applyFilters(query *ent.StatusConditionQuery, params *biz.ListStatusConditionParams) *ent.StatusConditionQuery {
	if params.OwnerType != nil {
		query = query.Where(statuscondition.OwnerTypeEQ(params.OwnerType.GetValue()))
	}
	if params.OwnerUUID != nil {
		query = query.Where(statuscondition.OwnerUUIDEQ(params.OwnerUUID.GetValue()))
	}
	// Add more filters as needed based on the fields available in biz.ListStatusConditionParams
	return query
}

func (r *statusConditionRepo) buildQuery(params *biz.ListStatusConditionParams, page *kit.PageRequest) *ent.StatusConditionQuery {
	query := r.data.db.StatusCondition.Query()

	// Apply filters
	query = r.applyFilters(query, params)

	// Apply pagination if page is not nil

	applyPagination(query, page, statuscondition.Columns)

	return query
}
