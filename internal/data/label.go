package data

import (
	"context"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/label"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type labelRepo struct {
	data *Data
	log  *log.Helper
}

// NewLabelRepo 初始化Repo
func NewLabelRepo(data *Data, logger log.Logger) biz.LabelRepo {
	return &labelRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *labelRepo) Create(ctx context.Context, bizLabel *biz.Label) error {
	return r.data.db.Label.Create().
		SetUUID(bizLabel.UUID).
		SetName(bizLabel.Name).
		SetCategory(bizLabel.Category).
		SetIsEnabled(bizLabel.IsEnabled).
		OnConflictColumns(label.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *labelRepo) Update(ctx context.Context, bizLabel *biz.Label) error {
	return r.data.db.Label.Update().
		Where(label.UUID(bizLabel.UUID)).
		SetUUID(bizLabel.UUID).
		SetName(bizLabel.Name).
		SetCategory(bizLabel.Category).
		SetIsEnabled(bizLabel.IsEnabled).
		Exec(ctx)
}

func (r *labelRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.Label.Query().Where(label.UUID(uuid)).Exist(ctx)
}

func (r *labelRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.Label, error) {
	res, err := r.data.db.Label.Query().Where(label.UUID(uuid)).Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Label), res)
}

func (r *labelRepo) Total(ctx context.Context, params *biz.ListLabelParams) (int, error) {
	query := r.data.db.Label.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *labelRepo) List(ctx context.Context, params *biz.ListLabelParams, page *kit.PageRequest) ([]*biz.Label, error) {
	list, err := r.buildQuery(params, page).All(ctx)
	if err != nil {
		return nil, err
	}

	labels := make([]*biz.Label, len(list))
	if err := copier.Copy(&labels, list); err != nil {
		return nil, err
	}

	return labels, nil
}

func (r *labelRepo) buildQuery(params *biz.ListLabelParams, page *kit.PageRequest) *ent.LabelQuery {
	query := r.data.db.Label.Query()
	query = r.applyFilters(query, params)

	applyPagination(query, page, label.Columns)

	return query
}

func (r *labelRepo) applyFilters(query *ent.LabelQuery, params *biz.ListLabelParams) *ent.LabelQuery {
	if params.Name != nil {
		query.Where(label.NameContains(params.Name.GetValue()))
	}
	if params.Category != nil {
		query.Where(label.CategoryContains(params.Category.GetValue()))
	}
	if params.IsEnabled != nil {
		query.Where(label.IsEnabled(params.IsEnabled.GetValue()))
	}
	if len(params.UUIDs) > 0 {
		uuids := kit.MapFunc(params.UUIDs, func(s *wrappers.StringValue) uuid.UUID {
			return uuid.MustParse(s.GetValue())
		})
		query.Where(label.UUIDIn(uuids...))
	}
	if params.HasImages {
		query.Where(label.HasImages())
	}

	return query
}
