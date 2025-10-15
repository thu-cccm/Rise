package data

import (
	"context"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/image"
	"nova/internal/data/ent/registry"
	"nova/internal/data/ent/repository"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type registryRepo struct {
	data *Data
	log  *log.Helper
}

// NewRegistryRepo 初始化Repo
func NewRegistryRepo(data *Data, logger log.Logger) biz.RegistryRepo {
	return &registryRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *registryRepo) Create(ctx context.Context, bizRegistry *biz.Registry) error {
	return r.data.db.Registry.
		Create().
		SetUUID(bizRegistry.UUID).
		SetName(bizRegistry.Name).
		SetDomain(bizRegistry.Domain).
		SetType(string(bizRegistry.Type)).
		SetInsecureSkipVerify(bizRegistry.InsecureSkipVerify).
		SetIsDeleted(bizRegistry.IsDeleted).
		SetIsEnabled(bizRegistry.IsEnabled).
		OnConflictColumns(registry.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *registryRepo) Update(ctx context.Context, bizRegistry *biz.Registry) error {
	return r.data.db.Registry.
		Update().
		Where(registry.UUID(bizRegistry.UUID)).
		SetName(bizRegistry.Name).
		SetDomain(bizRegistry.Domain).
		SetType(string(bizRegistry.Type)).
		SetInsecureSkipVerify(bizRegistry.InsecureSkipVerify).
		SetIsDeleted(bizRegistry.IsDeleted).
		SetIsEnabled(bizRegistry.IsEnabled).
		Exec(ctx)
}

func (r *registryRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.Registry, error) {
	res, err := r.data.db.Registry.Query().
		Where(registry.UUID(uuid)).
		WithRepositories(func(rq *ent.RepositoryQuery) {
			rq.Where(repository.IsDeleted(false))
		}).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Registry), res)
}

func (r *registryRepo) Total(ctx context.Context, params *biz.ListRegistryParams) (int, error) {
	query := r.data.db.Registry.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *registryRepo) List(ctx context.Context, params *biz.ListRegistryParams, page *kit.PageRequest) ([]*biz.Registry, error) {
	list, err := r.buildQuery(params, page).
		WithImages(func(iq *ent.ImageQuery) {
			iq.Where(image.IsDeleted(false), image.IsEnabled(true))
		}).
		WithRepositories(func(rq *ent.RepositoryQuery) {
			rq.Where(repository.IsDeleted(false))
		}).
		All(ctx)
	if err != nil {
		return nil, err
	}

	registries := make([]*biz.Registry, len(list))
	if err := copier.Copy(&registries, list); err != nil {
		return nil, err
	}

	return registries, nil
}

func (r *registryRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.Registry.Query().Where(registry.UUID(uuid), registry.IsDeleted(false)).Exist(ctx)
}

func (r *registryRepo) Deletable(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.Registry.
		Query().
		Where(registry.UUID(uuid), registry.IsDeleted(false)).
		QueryRepositories().
		Where(repository.IsDeleted(false)).
		Exist(ctx)
}

func (r *registryRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Registry.Update().Where(registry.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
}

func (r *registryRepo) Recover(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Registry.Update().Where(registry.UUID(uuid)).SetIsDeleted(false).Exec(ctx)
}

func (r *registryRepo) buildQuery(p *biz.ListRegistryParams, page *kit.PageRequest) *ent.RegistryQuery {
	query := r.data.db.Registry.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, registry.Columns)

	return query
}

func (r *registryRepo) applyFilters(query *ent.RegistryQuery, p *biz.ListRegistryParams) *ent.RegistryQuery {
	query.Where(registry.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(registry.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(registry.UUIDIn(p.UUIDs...))
	}

	if p.Name != nil {
		query.Where(registry.NameContains(p.Name.GetValue()))
	}
	if p.IsEnabled != nil {
		query.Where(registry.IsEnabled(p.IsEnabled.GetValue()))
	}

	return query
}

func (r *registryRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	_, err := r.data.db.Registry.Delete().Where(registry.UUID(uuid), registry.IsDeleted(true)).Exec(ctx)
	return err
}

func (r *registryRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.data.db.Registry.Update().Where(registry.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
}

func (r *registryRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*biz.Registry, error) {
	res, err := r.data.db.Registry.Query().Where(registry.UUID(uuid)).
		WithImages().
		WithRepositories().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Registry), res)
}
