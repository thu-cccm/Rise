package data

import (
	"context"
	"fmt"

	"nova/internal/biz"
	"nova/internal/constant"
	"nova/internal/data/ent"
	"nova/internal/data/ent/datastorage"
	"nova/internal/data/ent/event"
	"nova/internal/data/ent/instance"
	"nova/internal/data/ent/statuscondition"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type instanceRepo struct {
	data *Data
	log  *log.Helper
}

// NewInstanceRepo 初始化Repo
func NewInstanceRepo(data *Data, logger log.Logger) biz.InstanceRepo {
	return &instanceRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *instanceRepo) Create(ctx context.Context, bizInstance *biz.Instance) error {
	return r.data.db.Instance.
		Create().
		SetUUID(bizInstance.UUID).
		SetTaskName(bizInstance.TaskName).
		SetName(bizInstance.Name).
		SetStatus(bizInstance.Status).
		SetEventStatus(bizInstance.EventStatus).
		SetFlavorID(bizInstance.FlavorID).
		SetFlavorUUID(bizInstance.FlavorUUID).
		SetImageID(bizInstance.ImageID).
		SetImageUUID(bizInstance.ImageUUID).
		SetCreator(bizInstance.Creator).
		SetWorkspaceName(bizInstance.WorkspaceName).
		SetNamespace(bizInstance.Namespace).
		SetTags(bizInstance.Tags).
		SetValues(bizInstance.Values).
		SetIsSynced(bizInstance.IsSynced).
		SetIsDeleted(bizInstance.IsDeleted).
		AddDataStorageIDs(bizInstance.StorageIDs...).
		AddSecretIDs(bizInstance.SecretIDs...).
		OnConflictColumns(instance.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *instanceRepo) Update(ctx context.Context, bizInstance *biz.Instance) error {
	tx, err := r.data.db.Tx(ctx) // 开启事务
	if err != nil {
		return err
	}
	update := tx.Instance.
		Update().
		Where(instance.UUID(bizInstance.UUID)).
		SetUUID(bizInstance.UUID).
		SetTaskName(bizInstance.TaskName).
		SetName(bizInstance.Name).
		SetStatus(bizInstance.Status).
		SetEventStatus(bizInstance.EventStatus).
		SetFlavorID(bizInstance.FlavorID).
		SetFlavorUUID(bizInstance.FlavorUUID).
		SetImageID(bizInstance.ImageID).
		SetImageUUID(bizInstance.ImageUUID).
		SetCreator(bizInstance.Creator).
		SetWorkspaceName(bizInstance.WorkspaceName).
		SetNamespace(bizInstance.Namespace).
		SetTags(bizInstance.Tags).
		SetValues(bizInstance.Values).
		SetIsSynced(bizInstance.IsSynced).
		SetIsDeleted(bizInstance.IsDeleted)

	if err := update.Exec(ctx); err != nil {
		return fmt.Errorf(err.Error(), tx.Rollback())
	}

	if len(bizInstance.StorageIDs) > 0 {
		if err := update.ClearDataStorages().Exec(ctx); err != nil {
			return fmt.Errorf(err.Error(), tx.Rollback())
		}
		if err := update.AddDataStorageIDs(bizInstance.StorageIDs...).Exec(ctx); err != nil {
			return fmt.Errorf(err.Error(), tx.Rollback())
		}
	}

	return tx.Commit()
}

func (r *instanceRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.Instance, error) {
	res, err := r.data.db.Instance.Query().
		Where(instance.UUID(uuid)).
		WithFlavor().
		WithImage(func(iq *ent.ImageQuery) {
			iq.WithRepository()
		}).
		WithDataStorages().
		WithSecrets().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Instance), res)
}

func (r *instanceRepo) FindByName(ctx context.Context, namespace, name string) (*biz.Instance, error) {
	res, err := r.data.db.Instance.Query().
		Where(instance.Namespace(namespace), instance.Name(name)).
		WithFlavor().
		WithImage().
		WithDataStorages(func(q *ent.DataStorageQuery) {
			q.Where(datastorage.IsDeleted(false))
		}).
		WithSecrets().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Instance), res)
}

func (r *instanceRepo) Total(ctx context.Context, params *biz.ListInstanceParams) (int, error) {
	query := r.data.db.Instance.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *instanceRepo) List(ctx context.Context, params *biz.ListInstanceParams, page *kit.PageRequest) ([]*biz.Instance, error) {
	list, err := r.buildQuery(params, page).
		WithFlavor().
		WithImage().
		WithDataStorages().
		WithSecrets().
		All(ctx)
	if err != nil {
		return nil, err
	}

	imgs := make([]*biz.Instance, len(list))
	if err := copier.Copy(&imgs, list); err != nil {
		return nil, err
	}

	return imgs, nil
}

func (r *instanceRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.Instance.Query().Where(instance.UUID(uuid)).Exist(ctx)
}

// Delete marks an instance as deleted by setting its IsDeleted flag to true.
// It takes a context and the UUID of the instance to delete.
// Returns an error if the update operation fails.
func (r *instanceRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Instance.Update().Where(instance.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
}

func (r *instanceRepo) Recover(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Instance.Update().Where(instance.UUID(uuid)).SetIsDeleted(false).Exec(ctx)
}

func (r *instanceRepo) buildQuery(p *biz.ListInstanceParams, page *kit.PageRequest) *ent.InstanceQuery {
	query := r.data.db.Instance.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, instance.Columns)
	return query
}

func (r *instanceRepo) applyFilters(query *ent.InstanceQuery, p *biz.ListInstanceParams) *ent.InstanceQuery {
	query.Where(instance.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(instance.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(instance.UUIDIn(p.UUIDs...))
	}

	if p.Name != nil {
		query.Where(instance.Or(instance.NameContains(p.Name.GetValue()), instance.TaskNameContains(p.Name.GetValue())))
	}
	if p.WorkspaceName != nil {
		query.Where(instance.WorkspaceName(p.WorkspaceName.GetValue()))
	}
	if p.Namespace != nil {
		query.Where(instance.Namespace(p.Namespace.GetValue()))
	}
	if p.Creator != nil {
		query.Where(instance.CreatorContains(p.Creator.GetValue()))
	}
	if p.FlavorUUID != nil {
		flavorUUID, err := uuid.Parse(p.FlavorUUID.GetValue())
		if err == nil {
			query.Where(instance.FlavorUUID(flavorUUID))
		}
	}
	if p.ImageUUID != nil {
		imageUUID, err := uuid.Parse(p.ImageUUID.GetValue())
		if err == nil {
			query.Where(instance.ImageUUID(imageUUID))
		}
	}
	if p.IsSynced != nil {
		query.Where(instance.IsSynced(p.IsSynced.GetValue()))
	}
	if p.Status != nil {
		query.Where(instance.Status(constant.PodStatus(p.Status.GetValue())))
	}

	if len(p.NamespaceList) > 0 {
		query.Where(instance.NamespaceIn(p.NamespaceList...))
	}

	return query
}

// Cleanup implements biz.InstanceRepo.
func (r *instanceRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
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

	// Get the instance by UUID
	inst, err := tx.Instance.Query().Where(instance.UUID(uuid), instance.IsDeleted(true)).Only(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to get instance: %w", err))
	}

	// Delete related data storage relationships and secrets
	err = tx.Instance.Update().Where(instance.UUID(uuid)).
		ClearDataStorages().
		ClearSecrets().
		Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete instance storage relationships: %w", err))
	}

	// Delete related events
	_, err = tx.Event.Delete().Where(event.OwnerUUID(uuid.String())).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete status conditions: %w", err))
	}

	// Delete related status conditions
	_, err = tx.StatusCondition.Delete().Where(statuscondition.OwnerUUID(uuid.String())).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete status conditions: %w", err))
	}

	// Delete the instance itself
	err = tx.Instance.DeleteOne(inst).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete instance: %w", err))
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *instanceRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.data.db.Instance.Update().Where(instance.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
}

func (r *instanceRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*biz.Instance, error) {
	res, err := r.data.db.Instance.Query().Where(instance.UUID(uuid)).
		WithDataStorages().
		WithFlavor().
		WithImage().
		WithSecrets().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Instance), res)
}

func (r *instanceRepo) DetailByName(ctx context.Context, name string) (*biz.Instance, error) {
	res, err := r.data.db.Instance.Query().
		Where(instance.Name(name)).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Instance), res)
}

func (r *instanceRepo) GetStatusStatistics(ctx context.Context, params *biz.StatusCountParams) ([]*biz.StatusCount, error) {
	var results []*biz.StatusCount

	query := r.data.db.Instance.Query().
		Where(instance.IsDeleted(false))

	// 应用过滤条件
	if params.WorkspaceName != nil {
		query = query.Where(instance.WorkspaceName(params.WorkspaceName.GetValue()))
	}
	if params.Namespace != nil {
		query = query.Where(instance.Namespace(params.Namespace.GetValue()))
	}
	if params.Creator != nil {
		query = query.Where(instance.Creator(params.Creator.GetValue()))
	}

	// 按状态分组统计
	err := query.
		GroupBy(instance.FieldStatus).
		Aggregate(ent.Count()).
		Scan(ctx, &results)
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (r *instanceRepo) BatchStatusStatistics(ctx context.Context, params *biz.BatchStatusStatisticsParams) ([]*biz.BatchStatusStatisticsRepo, error) {
	var results []*biz.BatchStatusStatisticsRepo

	query := r.data.db.Instance.Query().
		Where(instance.IsDeleted(false))

	// 应用过滤条件
	if len(params.WorkspaceNames) > 0 {
		query = query.Where(instance.WorkspaceNameIn(params.WorkspaceNames...))
	}
	if len(params.Namespaces) > 0 {
		query = query.Where(instance.NamespaceIn(params.Namespaces...))
	}

	// 按 WorkspaceName, Namespace, Status 分组统计
	err := query.
		GroupBy(instance.FieldWorkspaceName, instance.FieldNamespace, instance.FieldStatus).
		Aggregate(ent.Count()).
		Scan(ctx, &results)
	if err != nil {
		return nil, err
	}
	return results, nil
}
