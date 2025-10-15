package data

import (
	"context"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/datastorage"
	"nova/internal/data/ent/inference"
	"nova/internal/data/ent/inferenceversion"
	"nova/internal/data/ent/instance"
	"nova/internal/data/ent/trainingjob"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type datastorageRepo struct {
	data *Data
	log  *log.Helper
}

// NewDataStorageRepo 初始化Repo
func NewDataStorageRepo(data *Data, logger log.Logger) biz.DataStorageRepo {
	return &datastorageRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *datastorageRepo) Create(ctx context.Context, bizDataStorage *biz.DataStorage) error {
	return r.data.db.DataStorage.
		Create().
		SetUUID(bizDataStorage.UUID).
		SetName(bizDataStorage.Name).
		SetAliasName(bizDataStorage.AliasName).
		SetPath(bizDataStorage.Path).
		SetScope(string(bizDataStorage.Scope)).
		SetMode(string(bizDataStorage.Mode)).
		SetStorageType(string(bizDataStorage.StorageType)).
		SetStorageEngineID(bizDataStorage.StorageEngineID).
		SetCreator(bizDataStorage.Creator).
		SetWorkspaceName(bizDataStorage.WorkspaceName).
		SetNamespace(bizDataStorage.Namespace).
		SetIsDeleted(bizDataStorage.IsDeleted).
		SetIsEnabled(bizDataStorage.IsEnabled).
		SetIsSystem(bizDataStorage.IsSystem).
		SetStorageClassName(bizDataStorage.StorageClassName).
		SetAccessModes(bizDataStorage.AccessModes).
		SetReadOnly(bizDataStorage.ReadOnly).
		SetRemotePath(bizDataStorage.RemotePath).
		SetSize(bizDataStorage.Size).
		SetMatchLabels(bizDataStorage.MatchLabels).
		OnConflictColumns(datastorage.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *datastorageRepo) Update(ctx context.Context, bizDataStorage *biz.DataStorage) error {
	return r.data.db.DataStorage.
		Update().
		Where(datastorage.UUID(bizDataStorage.UUID)).
		SetUUID(bizDataStorage.UUID).
		SetName(bizDataStorage.Name).
		SetAliasName(bizDataStorage.AliasName).
		SetPath(bizDataStorage.Path).
		SetScope(string(bizDataStorage.Scope)).
		SetMode(string(bizDataStorage.Mode)).
		SetStorageType(string(bizDataStorage.StorageType)).
		SetStorageEngineID(bizDataStorage.StorageEngineID).
		SetCreator(bizDataStorage.Creator).
		SetWorkspaceName(bizDataStorage.WorkspaceName).
		SetNamespace(bizDataStorage.Namespace).
		SetIsDeleted(bizDataStorage.IsDeleted).
		SetIsEnabled(bizDataStorage.IsEnabled).
		SetIsSystem(bizDataStorage.IsSystem).
		SetStorageClassName(bizDataStorage.StorageClassName).
		SetAccessModes(bizDataStorage.AccessModes).
		SetReadOnly(bizDataStorage.ReadOnly).
		SetRemotePath(bizDataStorage.RemotePath).
		SetSize(bizDataStorage.Size).
		SetMatchLabels(bizDataStorage.MatchLabels).
		Exec(ctx)
}

func (r *datastorageRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.DataStorage.Query().Where(datastorage.UUID(uuid), datastorage.IsDeleted(false)).Exist(ctx)
}

func (r *datastorageRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.DataStorage, error) {
	res, err := r.data.db.DataStorage.Query().Where(datastorage.UUID(uuid)).
		WithInstances(
			func(q *ent.InstanceQuery) {
				q.Where(instance.IsDeleted(false))
			},
		).
		WithTrainingJobs(
			func(tjq *ent.TrainingJobQuery) {
				tjq.Where(trainingjob.IsDeleted(false))
			},
		).
		WithInferenceVersions(func(ivq *ent.InferenceVersionQuery) {
			ivq.Where(inferenceversion.IsDeleted(false)).
				Where(inferenceversion.HasCurrentInferenceWith(inference.IsDeleted(false))).
				WithInference(func(iq *ent.InferenceQuery) {
					iq.Where(inference.IsDeleted(false))
				})
		}).
		WithStorageEngine().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.DataStorage), res)
}

func (r *datastorageRepo) DetailByName(ctx context.Context, name string) (*biz.DataStorage, error) {
	res, err := r.data.db.DataStorage.Query().Where(datastorage.Name(name)).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.DataStorage), res)
}

func (r *datastorageRepo) DetailByNameWithStorageEngine(ctx context.Context, name string) (*biz.DataStorage, error) {
	res, err := r.data.db.DataStorage.Query().Where(datastorage.Name(name)).
		WithStorageEngine().
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return kit.AutoCopy(new(biz.DataStorage), res)
}

func (r *datastorageRepo) Total(ctx context.Context, params *biz.ListDataStorageParams) (int, error) {
	query := r.data.db.DataStorage.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *datastorageRepo) List(ctx context.Context, params *biz.ListDataStorageParams, page *kit.PageRequest) ([]*biz.DataStorage, error) {
	list, err := r.buildQuery(params, page).All(ctx)
	if err != nil {
		return nil, err
	}

	datastorages := make([]*biz.DataStorage, len(list))
	if err := copier.Copy(&datastorages, list); err != nil {
		return nil, err
	}

	return datastorages, nil
}

func (r *datastorageRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.DataStorage.Update().Where(datastorage.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
}

func (r *datastorageRepo) Recover(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.DataStorage.Update().Where(datastorage.UUID(uuid)).SetIsDeleted(false).Exec(ctx)
}

func (r *datastorageRepo) UpsertBatch(ctx context.Context, dataStorages []*biz.DataStorage) error {
	builders := make([]*ent.DataStorageCreate, len(dataStorages))
	for i, bizDataStorage := range dataStorages {
		builders[i] = r.data.db.DataStorage.
			Create().
			SetUUID(bizDataStorage.UUID).
			SetName(bizDataStorage.Name).
			SetAliasName(bizDataStorage.AliasName).
			SetPath(bizDataStorage.Path).
			SetScope(string(bizDataStorage.Scope)).
			SetMode(string(bizDataStorage.Mode)).
			SetStorageType(string(bizDataStorage.StorageType)).
			SetStorageEngineID(bizDataStorage.StorageEngineID).
			SetCreator(bizDataStorage.Creator).
			SetWorkspaceName(bizDataStorage.WorkspaceName).
			SetNamespace(bizDataStorage.Namespace).
			SetIsDeleted(false).
			SetIsEnabled(bizDataStorage.IsEnabled).
			SetStorageClassName(bizDataStorage.StorageClassName).
			SetAccessModes(bizDataStorage.AccessModes).
			SetReadOnly(bizDataStorage.ReadOnly).
			SetRemotePath(bizDataStorage.RemotePath).
			SetSize(bizDataStorage.Size).
			SetMatchLabels(bizDataStorage.MatchLabels)
	}
	return r.data.db.DataStorage.CreateBulk(builders...).
		OnConflictColumns(datastorage.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *datastorageRepo) buildQuery(p *biz.ListDataStorageParams, page *kit.PageRequest) *ent.DataStorageQuery {
	query := r.data.db.DataStorage.Query().
		WithInstances(func(q *ent.InstanceQuery) {
			q.Where(instance.IsDeleted(false))
		}).
		WithTrainingJobs(
			func(tjq *ent.TrainingJobQuery) {
				tjq.Where(trainingjob.IsDeleted(false))
			},
		).
		WithStorageEngine().
		WithInferenceVersions(func(ivq *ent.InferenceVersionQuery) {
			ivq.Where(inferenceversion.IsDeleted(false)).
				Where(inferenceversion.HasCurrentInferenceWith(inference.IsDeleted(false))).
				WithInference(func(iq *ent.InferenceQuery) {
					iq.Where(inference.IsDeleted(false))
				})
		})
	query = r.applyFilters(query, p)

	applyPagination(query, page, datastorage.Columns)

	return query
}

func (r *datastorageRepo) applyFilters(query *ent.DataStorageQuery, p *biz.ListDataStorageParams) *ent.DataStorageQuery {
	query.Where(datastorage.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(datastorage.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(datastorage.UUIDIn(p.UUIDs...))
	}

	if p.Name != nil {
		query.Where(datastorage.NameContains(p.Name.GetValue()))
	}
	if p.WorkspaceName != nil {
		query.Where(datastorage.WorkspaceName(p.WorkspaceName.GetValue()))
	}
	if p.Namespace != nil {
		query.Where(datastorage.Namespace(p.Namespace.GetValue()))
	}
	if p.Scope != nil {
		query.Where(datastorage.Scope(p.Scope.GetValue()))
	}
	if p.StorageType != nil {
		query.Where(datastorage.StorageType(p.StorageType.GetValue()))
	}
	if p.IsEnabled != nil {
		query.Where(datastorage.IsEnabled(p.IsEnabled.GetValue()))
	}

	if len(p.NamespaceList) > 0 {
		query.Where(datastorage.NamespaceIn(p.NamespaceList...))
	}
	if p.IsSystem != nil {
		query.Where(datastorage.IsSystem(p.IsSystem.GetValue()))
	}

	return query
}

func (r *datastorageRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	_, err := r.data.db.DataStorage.Delete().Where(datastorage.UUID(uuid), datastorage.IsDeleted(true)).Exec(ctx)
	return err
}

func (r *datastorageRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.data.db.DataStorage.Update().Where(datastorage.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
}

func (r *datastorageRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*biz.DataStorage, error) {
	res, err := r.data.db.DataStorage.Query().Where(datastorage.UUID(uuid)).
		WithInstances().
		WithTrainingJobs().
		WithStorageEngine().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.DataStorage), res)
}
