package data

import (
	"context"
	"errors"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/volcanoconfigmap"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type volcanoConfigmapRepo struct {
	data *Data
	log  *log.Helper
}

func NewVolcanoConfigmapRepo(data *Data, logger log.Logger) biz.VolcanoConfigmapRepo {
	return &volcanoConfigmapRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *volcanoConfigmapRepo) Create(ctx context.Context, bizVolcanoConfigmap *biz.VolcanoConfigmap) error {
	return r.data.db.VolcanoConfigmap.Create().
		SetUUID(bizVolcanoConfigmap.UUID).
		SetName(bizVolcanoConfigmap.Name).
		SetNamespace(bizVolcanoConfigmap.Namespace).
		SetConfigKey(bizVolcanoConfigmap.ConfigKey).
		SetActions(bizVolcanoConfigmap.Actions).
		SetTiers(bizVolcanoConfigmap.Tiers).
		SetVersion(bizVolcanoConfigmap.Version).
		SetTemplateID(bizVolcanoConfigmap.TemplateID).
		SetIsEnabled(bizVolcanoConfigmap.IsEnabled).
		SetIsDeleted(bizVolcanoConfigmap.IsDeleted).
		OnConflictColumns(volcanoconfigmap.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *volcanoConfigmapRepo) Update(ctx context.Context, bizVolcanoConfigmap *biz.VolcanoConfigmap) error {
	return r.data.db.VolcanoConfigmap.Update().
		Where(volcanoconfigmap.UUID(bizVolcanoConfigmap.UUID)).
		SetName(bizVolcanoConfigmap.Name).
		SetNamespace(bizVolcanoConfigmap.Namespace).
		SetConfigKey(bizVolcanoConfigmap.ConfigKey).
		SetActions(bizVolcanoConfigmap.Actions).
		SetTiers(bizVolcanoConfigmap.Tiers).
		SetVersion(bizVolcanoConfigmap.Version).
		SetTemplateID(bizVolcanoConfigmap.TemplateID).
		SetIsEnabled(bizVolcanoConfigmap.IsEnabled).
		SetIsDeleted(bizVolcanoConfigmap.IsDeleted).
		Exec(ctx)
}

func (r *volcanoConfigmapRepo) Enabled(ctx context.Context, uuid uuid.UUID) (err error) {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			rollbackErr := tx.Rollback()
			if rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}
		}
	}()
	err = tx.VolcanoConfigmap.Update().
		Where(volcanoconfigmap.IsEnabled(true)).
		SetIsEnabled(false).
		Exec(ctx)
	if err != nil {
		return
	}
	err = tx.VolcanoConfigmap.Update().
		Where(volcanoconfigmap.UUID(uuid)).
		SetIsEnabled(true).
		Exec(ctx)
	if err != nil {
		return
	}

	return tx.Commit()
}

func (r *volcanoConfigmapRepo) Disabled(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.VolcanoConfigmap.Update().Where(volcanoconfigmap.UUID(uuid)).SetIsEnabled(false).Exec(ctx)
}

func (r *volcanoConfigmapRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.VolcanoConfigmap.Update().Where(volcanoconfigmap.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
}

func (r *volcanoConfigmapRepo) Recover(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.VolcanoConfigmap.Update().Where(volcanoconfigmap.UUID(uuid)).SetIsDeleted(false).Exec(ctx)
}

func (r *volcanoConfigmapRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	_, err := r.data.db.VolcanoConfigmap.Delete().Where(volcanoconfigmap.UUID(uuid), volcanoconfigmap.IsDeleted(true)).Exec(ctx)
	return err
}

func (r *volcanoConfigmapRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.data.db.VolcanoConfigmap.Update().Where(volcanoconfigmap.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
}

func (r *volcanoConfigmapRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.VolcanoConfigmap, error) {
	e, err := r.data.db.VolcanoConfigmap.Query().
		Where(volcanoconfigmap.UUID(uuid)).
		WithTemplate().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.VolcanoConfigmap), e)
}

func (r *volcanoConfigmapRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.VolcanoConfigmap.Query().
		Where(volcanoconfigmap.UUID(uuid)).
		Exist(ctx)
}

func (r *volcanoConfigmapRepo) Total(ctx context.Context, params *biz.ListVolcanoConfigmapParams) (int, error) {
	query := r.data.db.VolcanoConfigmap.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *volcanoConfigmapRepo) List(
	ctx context.Context,
	params *biz.ListVolcanoConfigmapParams,
	page *kit.PageRequest,
) ([]*biz.VolcanoConfigmap, error) {
	list, err := r.buildQuery(params, page).
		WithTemplate().
		All(ctx)
	if err != nil {
		return nil, err
	}

	volcanoConfigmaps := make([]*biz.VolcanoConfigmap, len(list))
	if err := copier.Copy(&volcanoConfigmaps, list); err != nil {
		return nil, err
	}

	return volcanoConfigmaps, nil
}

func (r *volcanoConfigmapRepo) buildQuery(
	p *biz.ListVolcanoConfigmapParams,
	page *kit.PageRequest,
) *ent.VolcanoConfigmapQuery {
	query := r.data.db.VolcanoConfigmap.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, volcanoconfigmap.Columns)

	return query
}

func (r *volcanoConfigmapRepo) applyFilters(
	query *ent.VolcanoConfigmapQuery,
	p *biz.ListVolcanoConfigmapParams,
) *ent.VolcanoConfigmapQuery {
	query.Where(volcanoconfigmap.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(volcanoconfigmap.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(volcanoconfigmap.UUIDIn(p.UUIDs...))
	}

	if p.Name != nil {
		query.Where(volcanoconfigmap.NameContains(p.Name.GetValue()))
	}
	if p.Namespace != nil {
		query.Where(volcanoconfigmap.Namespace(p.Namespace.GetValue()))
	}
	if p.Version != nil {
		query.Where(volcanoconfigmap.Version(p.Version.GetValue()))
	}
	if p.IsTemplate != nil {
		if p.IsTemplate.GetValue() {
			query.Where(volcanoconfigmap.TemplateID(0))
		} else {
			query.Where(volcanoconfigmap.TemplateIDNEQ(0))
		}
	}
	if p.IsEnabled != nil {
		query.Where(volcanoconfigmap.IsEnabled(p.IsEnabled.GetValue()))
	}

	return query
}
