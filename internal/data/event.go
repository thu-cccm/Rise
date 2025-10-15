package data

import (
	"context"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/event"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/jinzhu/copier"
)

type eventRepo struct {
	data *Data
	log  *log.Helper
}

func NewEventRepo(data *Data, logger log.Logger) biz.EventRepo {
	return &eventRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *eventRepo) Upsert(ctx context.Context, bizEvent *biz.Event) error {
	return r.data.db.Event.
		Create().
		SetUUID(bizEvent.UUID).
		SetOwnerUUID(bizEvent.OwnerUUID).
		SetOwnerType(bizEvent.OwnerType).
		SetObjectKind(bizEvent.ObjectKind).
		SetObjectName(bizEvent.ObjectName).
		SetCount(bizEvent.Count).
		SetFirstTimestamp(bizEvent.FirstTimestamp).
		SetLastTimestamp(bizEvent.LastTimestamp).
		SetType(bizEvent.Type).
		SetReason(bizEvent.Reason).
		SetMessage(bizEvent.Message).
		SetSourceComponent(bizEvent.SourceComponent).
		OnConflictColumns(event.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *eventRepo) applyFilters(query *ent.EventQuery, p *biz.ListEventParams) *ent.EventQuery {
	if p.OwnerType != nil {
		query.Where(event.OwnerType(p.OwnerType.GetValue()))
	}
	if p.OwnerUUID != nil {
		query.Where(event.OwnerUUID(p.OwnerUUID.GetValue()))
	}
	if p.ObjectKind != nil {
		query.Where(event.ObjectKind(p.ObjectKind.GetValue()))
	}
	if p.ObjectName != nil {
		query.Where(event.ObjectName(p.ObjectName.GetValue()))
	}
	if p.Reason != nil {
		query.Where(event.Reason(p.Reason.GetValue()))
	}
	return query
}

func (r *eventRepo) buildQuery(p *biz.ListEventParams, page *kit.PageRequest) *ent.EventQuery {
	query := r.data.db.Event.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, event.Columns)

	return query
}

func (r *eventRepo) List(ctx context.Context, params *biz.ListEventParams, page *kit.PageRequest) ([]*biz.Event, error) {
	list, err := r.buildQuery(params, page).All(ctx)
	if err != nil {
		return nil, err
	}

	events := make([]*biz.Event, len(list))
	if err := copier.Copy(&events, list); err != nil {
		return nil, err
	}

	return events, nil
}

func (r *eventRepo) Total(ctx context.Context, params *biz.ListEventParams) (int, error) {
	query := r.data.db.Event.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *eventRepo) ListObjectKinds(ctx context.Context, params *biz.ListObjectKindsParams) ([]*biz.ObjectKind, error) {
	query := r.data.db.Event.Query()
	query = r.applyFilters(query, &biz.ListEventParams{
		OwnerType: params.OwnerType,
		OwnerUUID: params.OwnerUUID,
	})
	result := make([]*biz.ObjectKind, 0)
	if err := query.Unique(true).Select(event.FieldObjectKind).Scan(ctx, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *eventRepo) ListObjectNames(ctx context.Context, params *biz.ListObjectNamesParams) ([]string, error) {
	query := r.data.db.Event.Query()
	return r.applyFilters(query, &biz.ListEventParams{
		OwnerType:  params.OwnerType,
		OwnerUUID:  params.OwnerUUID,
		ObjectKind: params.ObjectKind,
	}).Unique(true).Select(event.FieldObjectName).Strings(ctx)
}

func (r *eventRepo) ListReasons(ctx context.Context, params *biz.ListReasonsParams) ([]string, error) {
	query := r.data.db.Event.Query()
	query = r.applyFilters(query, &biz.ListEventParams{
		OwnerType:  params.OwnerType,
		OwnerUUID:  params.OwnerUUID,
		ObjectKind: params.ObjectKind,
		ObjectName: params.ObjectName,
	})
	return query.Unique(true).Select(event.FieldReason).Strings(ctx)
}
