package data

import (
	"context"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/datastorage"
	"nova/internal/data/ent/storageengine"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type storageengineRepo struct {
	data *Data
	log  *log.Helper
}

func NewStorageengineRepo(data *Data, logger log.Logger) biz.StorageEngineRepo {
	return &storageengineRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *storageengineRepo) Create(ctx context.Context, bizStorageEngine *biz.StorageEngine) error {
	return r.data.db.StorageEngine.
		Create().
		SetUUID(bizStorageEngine.UUID).
		SetName(bizStorageEngine.Name).
		SetAliasName(bizStorageEngine.AliasName).
		SetScope(string(bizStorageEngine.Scope)).
		SetStorageType(string(bizStorageEngine.StorageType)).
		SetRemoteServer(bizStorageEngine.RemoteServer).
		SetStorageClassName(bizStorageEngine.StorageClassName).
		SetCreator(bizStorageEngine.Creator).
		SetWorkspaceName(bizStorageEngine.WorkspaceName).
		SetNamespace(bizStorageEngine.Namespace).
		SetIsDeleted(bizStorageEngine.IsDeleted).
		SetIsEnabled(bizStorageEngine.IsEnabled).
		OnConflictColumns(storageengine.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *storageengineRepo) Update(ctx context.Context, bizStorageEngine *biz.StorageEngine) error {
	return r.data.db.StorageEngine.
		Update().
		Where(storageengine.UUID(bizStorageEngine.UUID)).
		SetUUID(bizStorageEngine.UUID).
		SetName(bizStorageEngine.Name).
		SetAliasName(bizStorageEngine.AliasName).
		SetScope(string(bizStorageEngine.Scope)).
		SetStorageType(string(bizStorageEngine.StorageType)).
		SetRemoteServer(bizStorageEngine.RemoteServer).
		SetStorageClassName(bizStorageEngine.StorageClassName).
		SetCreator(bizStorageEngine.Creator).
		SetWorkspaceName(bizStorageEngine.WorkspaceName).
		SetNamespace(bizStorageEngine.Namespace).
		SetIsDeleted(bizStorageEngine.IsDeleted).
		SetIsEnabled(bizStorageEngine.IsEnabled).
		Exec(ctx)
}

func (r *storageengineRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.StorageEngine.Query().Where(storageengine.UUID(uuid), storageengine.IsDeleted(false)).Exist(ctx)
}

func (r *storageengineRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.StorageEngine, error) {
	res, err := r.data.db.StorageEngine.Query().Where(storageengine.UUID(uuid)).
		WithDataStorages(
			func(rq *ent.DataStorageQuery) {
				rq.Where(datastorage.IsDeleted(false))
			},
		).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.StorageEngine), res)
}

func (r *storageengineRepo) Total(ctx context.Context, params *biz.ListStorageEngineParams) (int, error) {
	query := r.data.db.StorageEngine.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *storageengineRepo) List(ctx context.Context, params *biz.ListStorageEngineParams, page *kit.PageRequest) ([]*biz.StorageEngine, error) {
	list, err := r.buildQuery(params, page).All(ctx)
	if err != nil {
		return nil, err
	}

	StorageEngines := make([]*biz.StorageEngine, len(list))
	if err := copier.Copy(&StorageEngines, list); err != nil {
		return nil, err
	}

	return StorageEngines, nil
}

func (r *storageengineRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.StorageEngine.Update().Where(storageengine.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
}

func (r *storageengineRepo) Recover(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.StorageEngine.Update().Where(storageengine.UUID(uuid)).SetIsDeleted(false).Exec(ctx)
}

func (r *storageengineRepo) buildQuery(p *biz.ListStorageEngineParams, page *kit.PageRequest) *ent.StorageEngineQuery {
	query := r.data.db.StorageEngine.Query().WithDataStorages(
		func(q *ent.DataStorageQuery) {
			q.Where(datastorage.IsDeleted(false))
		},
	)
	query = r.applyFilters(query, p)

	applyPagination(query, page, storageengine.Columns)

	return query
}

func (r *storageengineRepo) applyFilters(query *ent.StorageEngineQuery, p *biz.ListStorageEngineParams) *ent.StorageEngineQuery {
	query.Where(storageengine.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(storageengine.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(storageengine.UUIDIn(p.UUIDs...))
	}

	if p.Name != nil {
		query.Where(storageengine.NameContains(p.Name.GetValue()))
	}
	if p.WorkspaceName != nil {
		query.Where(storageengine.WorkspaceName(p.WorkspaceName.GetValue()))
	}
	if p.Namespace != nil {
		query.Where(storageengine.Namespace(p.Namespace.GetValue()))
	}
	if p.Scope != nil {
		query.Where(storageengine.Scope(p.Scope.GetValue()))
	}
	if p.StorageType != nil {
		query.Where(storageengine.StorageType(p.StorageType.GetValue()))
	}
	if p.IsEnabled != nil {
		query.Where(storageengine.IsEnabled(p.IsEnabled.GetValue()))
	}

	if len(p.NamespaceList) > 0 {
		query.Where(storageengine.NamespaceIn(p.NamespaceList...))
	}

	return query
}

func (r *storageengineRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	_, err := r.data.db.StorageEngine.Delete().Where(storageengine.UUID(uuid), storageengine.IsDeleted(true)).Exec(ctx)
	return err
}

func (r *storageengineRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.data.db.StorageEngine.Update().Where(storageengine.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
}

func (r *storageengineRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*biz.StorageEngine, error) {
	res, err := r.data.db.StorageEngine.Query().Where(storageengine.UUID(uuid)).
		WithDataStorages().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.StorageEngine), res)
}
