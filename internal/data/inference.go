package data

import (
	"context"
	"fmt"

	"nova/internal/biz"
	"nova/internal/constant"
	"nova/internal/data/ent"
	"nova/internal/data/ent/event"
	"nova/internal/data/ent/inference"
	"nova/internal/data/ent/inferenceversion"
	"nova/internal/data/ent/statuscondition"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
)

const (
	version0 int64 = 0
)

type inferenceRepo struct {
	data *Data
	log  *log.Helper
}

// NewInferenceRepo 初始化Repo
func NewInferenceRepo(data *Data, logger log.Logger) biz.InferenceRepo {
	return &inferenceRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *inferenceRepo) Create(ctx context.Context, bizInference *biz.Inference) error {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}

	inferenceID, err := tx.Inference.
		Create().
		SetUUID(bizInference.UUID).
		SetTaskName(bizInference.TaskName).
		SetName(bizInference.Name).
		SetCreator(bizInference.Creator).
		SetWorkspaceName(bizInference.WorkspaceName).
		SetNamespace(bizInference.Namespace).
		SetStatus(bizInference.Status).
		SetIsDeleted(bizInference.IsDeleted).
		OnConflictColumns(inference.FieldUUID).
		UpdateNewValues().
		ID(ctx)
	if err != nil {
		return fmt.Errorf("tx: %w, rollback: %w", err, tx.Rollback())
	}

	inferenceVersion, err := tx.InferenceVersion.
		Create().
		SetUUID(kit.GeneratorUUID()).
		SetVersion(version0).
		SetInferenceID(inferenceID).
		SetValues(bizInference.Values).
		SetFlavorID(bizInference.FlavorID).
		SetFlavorUUID(bizInference.FlavorUUID).
		SetImageID(bizInference.ImageID).
		SetImageUUID(bizInference.ImageUUID).
		SetModelID(bizInference.ModelID).
		SetModelUUID(bizInference.ModelUUID).
		SetAuthScope(bizInference.AuthScope).
		SetAuthWorkspaceUsers(bizInference.AuthWorkspaceUsers).
		AddDataStorageIDs(bizInference.StorageIDs...).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("tx: %w, rollback: %w", err, tx.Rollback())
	}

	err = tx.Inference.UpdateOneID(inferenceID).SetCurrentInferenceVersion(inferenceVersion).Exec(ctx)
	if err != nil {
		return fmt.Errorf("tx: %w, rollback: %w", err, tx.Rollback())
	}

	return tx.Commit()
}

func (r *inferenceRepo) Update(ctx context.Context, bizInference *biz.Inference) error {
	tx, err := r.data.db.Tx(ctx) // 开启事务
	if err != nil {
		return err
	}

	err = tx.Inference.
		Update().
		Where(inference.UUID(bizInference.UUID)).
		SetTaskName(bizInference.TaskName).
		SetName(bizInference.Name).
		SetCreator(bizInference.Creator).
		SetWorkspaceName(bizInference.WorkspaceName).
		SetNamespace(bizInference.Namespace).
		SetStatus(bizInference.Status).
		SetIsDeleted(bizInference.IsDeleted).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("tx: %w, rollback: %w", err, tx.Rollback())
	}

	upd := tx.InferenceVersion.UpdateOneID(bizInference.CurrentInferenceVersionID).
		SetValues(bizInference.Values).
		SetFlavorID(bizInference.FlavorID).
		SetFlavorUUID(bizInference.FlavorUUID).
		SetImageID(bizInference.ImageID).
		SetImageUUID(bizInference.ImageUUID).
		SetModelID(bizInference.ModelID).
		SetModelUUID(bizInference.ModelUUID).
		SetAuthScope(bizInference.AuthScope).
		SetAuthWorkspaceUsers(bizInference.AuthWorkspaceUsers)
	if err := upd.Exec(ctx); err != nil {
		return fmt.Errorf("tx: %w, rollback: %w", err, tx.Rollback())
	}

	if err := upd.ClearDataStorages().Exec(ctx); err != nil {
		return fmt.Errorf("tx: %w, rollback: %w", err, tx.Rollback())
	}
	if len(bizInference.StorageIDs) > 0 {
		if err := upd.AddDataStorageIDs(bizInference.StorageIDs...).Exec(ctx); err != nil {
			return fmt.Errorf("tx: %w, rollback: %w", err, tx.Rollback())
		}
	}

	return tx.Commit()
}

func (r *inferenceRepo) Upgrade(ctx context.Context, bizInference *biz.Inference) error {
	tx, err := r.data.db.Tx(ctx) // 开启事务
	if err != nil {
		return err
	}

	inferenceVersion, err := tx.InferenceVersion.
		Create().
		SetUUID(kit.GeneratorUUID()).
		SetVersion(bizInference.Edges.CurrentInferenceVersion.Version + 1).
		SetInferenceID(bizInference.ID).
		SetValues(bizInference.Values).
		SetFlavorID(bizInference.FlavorID).
		SetFlavorUUID(bizInference.FlavorUUID).
		SetImageID(bizInference.ImageID).
		SetImageUUID(bizInference.ImageUUID).
		SetModelID(bizInference.ModelID).
		SetModelUUID(bizInference.ModelUUID).
		SetAuthScope(bizInference.AuthScope).
		SetAuthWorkspaceUsers(bizInference.AuthWorkspaceUsers).
		AddDataStorageIDs(bizInference.StorageIDs...).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("tx: %w, rollback: %w", err, tx.Rollback())
	}

	err = tx.Inference.
		Update().
		Where(inference.UUID(bizInference.UUID)).
		SetTaskName(bizInference.TaskName).
		SetName(bizInference.Name).
		SetCurrentInferenceVersion(inferenceVersion).
		SetCreator(bizInference.Creator).
		SetWorkspaceName(bizInference.WorkspaceName).
		SetNamespace(bizInference.Namespace).
		SetStatus(bizInference.Status).
		SetIsDeleted(bizInference.IsDeleted).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("tx: %w, rollback: %w", err, tx.Rollback())
	}

	return tx.Commit()
}

func (r *inferenceRepo) Rollback(ctx context.Context, bizInference *biz.Inference, version int64) error {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}

	err = tx.InferenceVersion.
		Update().
		Where(inferenceversion.InferenceID(bizInference.ID), inferenceversion.VersionGT(version)).
		SetIsDeleted(true).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("tx: %w, rollback: %w", err, tx.Rollback())
	}

	inferenceVersion, err := tx.InferenceVersion.
		Query().
		Where(inferenceversion.InferenceID(bizInference.ID), inferenceversion.Version(version)).
		Only(ctx)
	if err != nil {
		return fmt.Errorf("tx: %w, rollback: %w", err, tx.Rollback())
	}

	err = tx.Inference.
		Update().
		Where(inference.ID(bizInference.ID)).
		SetCurrentInferenceVersion(inferenceVersion).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("tx: %w, rollback: %w", err, tx.Rollback())
	}

	return tx.Commit()
}

func (r *inferenceRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.Inference, error) {
	opt := func(ivq *ent.InferenceVersionQuery) {
		ivq.WithDataStorages()
		ivq.WithFlavor()
		ivq.WithImage(func(iq *ent.ImageQuery) { iq.WithRepository().WithLabels() })
		ivq.WithModel()
		// ivq.Where(inferenceversion.IsDeleted(false))
	}
	res, err := r.data.db.Inference.Query().
		Where(inference.UUID(uuid)).
		WithInferenceVersions(opt).
		WithCurrentInferenceVersion(opt).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return r.toBiz(res)
}

func (r *inferenceRepo) Total(ctx context.Context, params *biz.ListInferenceParams) (int, error) {
	query := r.data.db.Inference.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *inferenceRepo) List(ctx context.Context, params *biz.ListInferenceParams, page *kit.PageRequest) ([]*biz.Inference, error) {
	list, err := r.buildQuery(params, page).
		WithCurrentInferenceVersion(func(ivq *ent.InferenceVersionQuery) {
			ivq.WithDataStorages()
			ivq.WithFlavor()
			ivq.WithImage()
			ivq.WithModel()
		}).
		All(ctx)
	if err != nil {
		return nil, err
	}

	infs := make([]*biz.Inference, len(list))
	for i, entInference := range list {
		infs[i], err = r.toBiz(entInference)
		if err != nil {
			return nil, err
		}
	}

	return infs, nil
}

func (r *inferenceRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.Inference.Query().Where(inference.UUID(uuid)).Exist(ctx)
}

func (r *inferenceRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}

	rollback := func(tx *ent.Tx, err error) error {
		if rerr := tx.Rollback(); rerr != nil {
			return fmt.Errorf("rollback error: %v, original error: %w", rerr, err)
		}
		return err
	}

	inf, err := tx.Inference.Query().Where(inference.UUID(uuid)).Only(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to get inference: %w", err))
	}

	err = tx.InferenceVersion.Update().Where(inferenceversion.InferenceID(inf.ID)).SetIsDeleted(true).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to update inference versions: %w", err))
	}

	err = tx.Inference.Update().Where(inference.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to update inference: %w", err))
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *inferenceRepo) DeleteVersion(ctx context.Context, inferenceID, version int64) error {
	return r.data.db.InferenceVersion.Update().Where(inferenceversion.InferenceID(inferenceID), inferenceversion.Version(version)).SetIsDeleted(true).Exec(ctx)
}

func (r *inferenceRepo) Recover(ctx context.Context, uuid uuid.UUID) error {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}

	rollback := func(tx *ent.Tx, err error) error {
		if rerr := tx.Rollback(); rerr != nil {
			return fmt.Errorf("rollback error: %v, original error: %w", rerr, err)
		}
		return err
	}

	inf, err := tx.Inference.Query().Where(inference.UUID(uuid)).Only(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to get inference: %w", err))
	}

	err = tx.InferenceVersion.Update().Where(inferenceversion.InferenceID(inf.ID)).SetIsDeleted(false).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to update inference versions: %w", err))
	}

	err = tx.Inference.Update().Where(inference.UUID(uuid)).SetIsDeleted(false).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to update inference: %w", err))
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *inferenceRepo) buildQuery(p *biz.ListInferenceParams, page *kit.PageRequest) *ent.InferenceQuery {
	query := r.data.db.Inference.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, inference.Columns)

	return query
}

func (r *inferenceRepo) applyFilters(query *ent.InferenceQuery, p *biz.ListInferenceParams) *ent.InferenceQuery {
	query.Where(inference.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(inference.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(inference.UUIDIn(p.UUIDs...))
	}

	if p.Name != nil {
		query.Where(inference.Or(inference.NameContains(p.Name.GetValue()), inference.TaskNameContains(p.Name.GetValue())))
	}
	if p.WorkspaceName != nil {
		query.Where(inference.WorkspaceName(p.WorkspaceName.GetValue()))
	}
	if p.Namespace != nil {
		query.Where(inference.Namespace(p.Namespace.GetValue()))
	}
	if p.Creator != nil {
		query.Where(inference.CreatorContains(p.Creator.GetValue()))
	}
	if p.Status != nil {
		query.Where(inference.Status(constant.PodStatus(p.Status.GetValue())))
	}

	if len(p.NamespaceList) > 0 {
		query.Where(inference.NamespaceIn(p.NamespaceList...))
	}

	return query
}

func (r *inferenceRepo) toBiz(e *ent.Inference) (*biz.Inference, error) {
	var err error
	biz := new(biz.Inference)
	if e.Edges.CurrentInferenceVersion != nil {
		biz, err = kit.AutoCopy(biz, e.Edges.CurrentInferenceVersion)
		if err != nil {
			return nil, err
		}
		biz.StorageIDs = kit.MapFunc(e.Edges.CurrentInferenceVersion.Edges.DataStorages, func(ds *ent.DataStorage) int64 {
			return ds.ID
		})
	}
	return kit.AutoCopy(biz, e)
}

// Cleanup implements biz.InferenceRepo.
func (r *inferenceRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	// Start a transaction
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}

	// Rollback in case of error
	rollback := func(tx *ent.Tx, err error) error {
		if rerr := tx.Rollback(); rerr != nil {
			return fmt.Errorf("rollback error: %v, original error: %w", rerr, err)
		}
		return err
	}

	// Get the inference by UUID
	inf, err := tx.Inference.Query().Where(inference.UUID(uuid), inference.IsDeleted(true)).Only(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to get inference: %w", err))
	}

	// Delete related inference version relationships
	_, err = tx.InferenceVersion.Delete().Where(inferenceversion.InferenceID(inf.ID)).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete inference version relationships: %w", err))
	}

	// Delete related data storage relationships
	err = tx.InferenceVersion.Update().Where(inferenceversion.InferenceID(inf.ID)).
		ClearDataStorages().
		Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete inference storage relationships: %w", err))
	}

	// Delete related events (assuming there is an Event schema related to Inference)
	_, err = tx.Event.Delete().Where(event.OwnerUUID(uuid.String())).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete status conditions: %w", err))
	}

	// Delete related status conditions (assuming there is a StatusCondition schema related to Inference)
	_, err = tx.StatusCondition.Delete().Where(statuscondition.OwnerUUID(uuid.String())).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete status conditions: %w", err))
	}

	// Delete the inference itself
	err = tx.Inference.DeleteOne(inf).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete inference: %w", err))
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *inferenceRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}

	rollback := func(tx *ent.Tx, err error) error {
		if rerr := tx.Rollback(); rerr != nil {
			return fmt.Errorf("rollback error: %v, original error: %w", rerr, err)
		}
		return err
	}

	infs, err := tx.Inference.Query().Where(inference.UUIDIn(uuids...)).All(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to get inferences: %w", err))
	}

	var inferenceIDs []int64
	for _, inf := range infs {
		inferenceIDs = append(inferenceIDs, inf.ID)
	}

	if len(inferenceIDs) > 0 {
		err = tx.InferenceVersion.Update().Where(inferenceversion.InferenceIDIn(inferenceIDs...)).SetIsDeleted(false).Exec(ctx)
		if err != nil {
			return rollback(tx, fmt.Errorf("failed to update inference versions: %w", err))
		}
	}

	err = tx.Inference.Update().Where(inference.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to update inferences: %w", err))
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *inferenceRepo) DetailByName(ctx context.Context, name string) (*biz.Inference, error) {
	opt := func(ivq *ent.InferenceVersionQuery) {
		ivq.WithDataStorages()
		ivq.WithFlavor()
		ivq.WithImage(func(iq *ent.ImageQuery) { iq.WithRepository() })
		ivq.WithModel()
		ivq.Where(inferenceversion.IsDeleted(false))
	}
	res, err := r.data.db.Inference.Query().
		Where(inference.Name(name)).
		WithInferenceVersions(opt).
		WithCurrentInferenceVersion(opt).
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return r.toBiz(res)
}

func (r *inferenceRepo) FindByName(ctx context.Context, namespace, name string) (*biz.Inference, error) {
	opt := func(ivq *ent.InferenceVersionQuery) {
		ivq.WithDataStorages()
		ivq.WithFlavor()
		ivq.WithImage(func(iq *ent.ImageQuery) { iq.WithRepository() })
		ivq.WithModel()
		ivq.Where(inferenceversion.IsDeleted(false))
	}
	res, err := r.data.db.Inference.Query().
		Where(inference.Name(name), inference.Namespace(namespace)).
		WithInferenceVersions(opt).
		WithCurrentInferenceVersion(opt).
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return r.toBiz(res)
}

func (r *inferenceRepo) ExistByNamespaceAndModel(ctx context.Context, namespace string, modelUUID uuid.UUID) (bool, error) {
	return r.data.db.Inference.Query().
		Where(inference.Namespace(namespace)).
		Where(inference.IsDeleted(false)).
		QueryInferenceVersions().
		Where(inferenceversion.ModelUUID(modelUUID)).
		Where(inferenceversion.IsDeleted(false)).
		Exist(ctx)
}

func (r *inferenceRepo) ExistByNamespaceAndTaskName(ctx context.Context, namespace, taskName string) (bool, error) {
	return r.data.db.Inference.Query().
		Where(inference.Namespace(namespace)).
		Where(inference.TaskName(taskName)).
		Where(inference.IsDeleted(false)).
		Exist(ctx)
}

func (r *inferenceRepo) GetStatusStatistics(ctx context.Context, params *biz.StatusCountParams) ([]*biz.StatusCount, error) {
	var results []*biz.StatusCount

	query := r.data.db.Inference.Query().
		Where(inference.IsDeleted(false))

	// 应用过滤条件
	if params.WorkspaceName != nil {
		query = query.Where(inference.WorkspaceName(params.WorkspaceName.GetValue()))
	}
	if params.Namespace != nil {
		query = query.Where(inference.Namespace(params.Namespace.GetValue()))
	}
	if params.Creator != nil {
		query = query.Where(inference.Creator(params.Creator.GetValue()))
	}

	// 按状态分组统计
	err := query.
		GroupBy(inference.FieldStatus).
		Aggregate(ent.Count()).
		Scan(ctx, &results)
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (r *inferenceRepo) BatchStatusStatistics(ctx context.Context, params *biz.BatchStatusStatisticsParams) ([]*biz.BatchStatusStatisticsRepo, error) {
	var results []*biz.BatchStatusStatisticsRepo

	query := r.data.db.Inference.Query().
		Where(inference.IsDeleted(false))

	// 应用过滤条件
	if len(params.WorkspaceNames) > 0 {
		query = query.Where(inference.WorkspaceNameIn(params.WorkspaceNames...))
	}
	if len(params.Namespaces) > 0 {
		query = query.Where(inference.NamespaceIn(params.Namespaces...))
	}

	// 按状态分组统计
	err := query.
		GroupBy(inference.FieldWorkspaceName, inference.FieldNamespace, inference.FieldStatus).
		Aggregate(ent.Count()).
		Scan(ctx, &results)
	if err != nil {
		return nil, err
	}

	return results, nil
}
