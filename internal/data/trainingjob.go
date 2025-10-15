package data

import (
	"context"
	"fmt"

	"nova/internal/biz"
	"nova/internal/constant"
	"nova/internal/data/ent"
	"nova/internal/data/ent/event"
	"nova/internal/data/ent/statuscondition"
	"nova/internal/data/ent/trainingjob"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type trainingJobRepo struct {
	data *Data
	log  *log.Helper
}

func NewTrainingJobRepo(data *Data, logger log.Logger) biz.TrainingJobRepo {
	return &trainingJobRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *trainingJobRepo) Create(ctx context.Context, bizTrainingJob *biz.TrainingJob) error {
	return r.data.db.TrainingJob.Create().
		SetUUID(bizTrainingJob.UUID).
		SetTaskName(bizTrainingJob.TaskName).
		SetName(bizTrainingJob.Name).
		SetFramework(bizTrainingJob.Framework).
		SetStatus(bizTrainingJob.Status).
		SetFlavorID(bizTrainingJob.FlavorID).
		SetImageID(bizTrainingJob.ImageID).
		SetCreator(bizTrainingJob.Creator).
		SetWorkspaceName(bizTrainingJob.WorkspaceName).
		SetNamespace(bizTrainingJob.Namespace).
		SetTags(bizTrainingJob.Tags).
		SetQueueID(bizTrainingJob.QueueID).
		SetQueueName(bizTrainingJob.QueueName).
		SetPriorityClassName(bizTrainingJob.PriorityClassName).
		SetValues(bizTrainingJob.Values).
		SetIsSynced(bizTrainingJob.IsSynced).
		AddDataStorageIDs(bizTrainingJob.StorageIDs...).
		OnConflictColumns(trainingjob.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *trainingJobRepo) Update(ctx context.Context, bizTrainingJob *biz.TrainingJob) error {
	tx, err := r.data.db.Tx(ctx) // 开启事务
	if err != nil {
		return err
	}
	update := tx.TrainingJob.Update().
		Where(trainingjob.UUID(bizTrainingJob.UUID)).
		SetTaskName(bizTrainingJob.TaskName).
		SetName(bizTrainingJob.Name).
		SetFramework(bizTrainingJob.Framework).
		SetStatus(bizTrainingJob.Status).
		SetFlavorID(bizTrainingJob.FlavorID).
		SetImageID(bizTrainingJob.ImageID).
		SetWorkspaceName(bizTrainingJob.WorkspaceName).
		SetNamespace(bizTrainingJob.Namespace).
		SetTags(bizTrainingJob.Tags).
		SetQueueID(bizTrainingJob.QueueID).
		SetQueueName(bizTrainingJob.QueueName).
		SetPriorityClassName(bizTrainingJob.PriorityClassName).
		SetValues(bizTrainingJob.Values).
		SetIsSynced(bizTrainingJob.IsSynced)

	if !bizTrainingJob.FirstRunningAt.IsZero() {
		update = update.SetFirstRunningAt(bizTrainingJob.FirstRunningAt)
	}
	if !bizTrainingJob.FinishedAt.IsZero() {
		update = update.SetFinishedAt(bizTrainingJob.FinishedAt)
	}

	if err := update.Exec(ctx); err != nil {
		return fmt.Errorf(err.Error(), tx.Rollback())
	}

	if len(bizTrainingJob.StorageIDs) > 0 {
		if err := update.ClearDataStorages().Exec(ctx); err != nil {
			return fmt.Errorf(err.Error(), tx.Rollback())
		}
		if err := update.AddDataStorageIDs(bizTrainingJob.StorageIDs...).Exec(ctx); err != nil {
			return fmt.Errorf(err.Error(), tx.Rollback())
		}
	}

	return tx.Commit()
}

func (r *trainingJobRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.TrainingJob, error) {
	res, err := r.data.db.TrainingJob.Query().
		Where(trainingjob.UUID(uuid)).
		WithFlavor().
		WithImage(func(iq *ent.ImageQuery) {
			iq.WithRepository()
		}).
		WithDataStorages().
		WithQueue().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.TrainingJob), res)
}

func (r *trainingJobRepo) FindByName(ctx context.Context, namespace, name string) (*biz.TrainingJob, error) {
	res, err := r.data.db.TrainingJob.Query().
		Where(trainingjob.Name(name), trainingjob.Namespace(namespace)).
		WithFlavor().
		WithImage(func(iq *ent.ImageQuery) {
			iq.WithRepository()
		}).
		WithDataStorages().
		WithQueue().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.TrainingJob), res)
}

func (r *trainingJobRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.TrainingJob.Query().Where(trainingjob.UUID(uuid)).Exist(ctx)
}

func (r *trainingJobRepo) Total(ctx context.Context, params *biz.ListTrainingJobParams) (int, error) {
	query := r.data.db.TrainingJob.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *trainingJobRepo) List(ctx context.Context, params *biz.ListTrainingJobParams, page *kit.PageRequest) ([]*biz.TrainingJob, error) {
	list, err := r.buildQuery(params, page).
		WithFlavor().
		WithImage().
		WithDataStorages().
		WithQueue().All(ctx)
	if err != nil {
		return nil, err
	}

	trainingJobs := make([]*biz.TrainingJob, len(list))
	if err := copier.Copy(&trainingJobs, list); err != nil {
		return nil, err
	}

	return trainingJobs, nil
}

func (r *trainingJobRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.TrainingJob.Update().Where(trainingjob.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
}

func (r *trainingJobRepo) Recover(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.TrainingJob.Update().Where(trainingjob.UUID(uuid)).SetIsDeleted(false).Exec(ctx)
}

func (r *trainingJobRepo) buildQuery(p *biz.ListTrainingJobParams, page *kit.PageRequest) *ent.TrainingJobQuery {
	query := r.data.db.TrainingJob.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, trainingjob.Columns)
	return query
}

func (r *trainingJobRepo) applyFilters(query *ent.TrainingJobQuery, p *biz.ListTrainingJobParams) *ent.TrainingJobQuery {
	query.Where(trainingjob.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(trainingjob.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(trainingjob.UUIDIn(p.UUIDs...))
	}

	if p.Name != nil {
		query.Where(trainingjob.Or(trainingjob.NameContains(p.Name.GetValue()), trainingjob.TaskNameContains(p.Name.GetValue())))
	}
	if p.WorkspaceName != nil {
		query.Where(trainingjob.WorkspaceName(p.WorkspaceName.GetValue()))
	}
	if p.Namespace != nil {
		query.Where(trainingjob.Namespace(p.Namespace.GetValue()))
	}
	if p.Framework != nil {
		query.Where(trainingjob.Framework(p.Framework.GetValue()))
	}
	if p.Status != nil {
		query.Where(trainingjob.Status(constant.TrainingJobStatus(p.Status.GetValue())))
	}
	if p.Queue != nil {
		query.Where(trainingjob.QueueName(p.Queue.GetValue()))
	}
	if p.PriorityClassName != nil {
		query.Where(trainingjob.PriorityClassName(p.PriorityClassName.GetValue()))
	}
	if p.Creator != nil {
		query.Where(trainingjob.CreatorContains(p.Creator.GetValue()))
	}

	if len(p.NamespaceList) > 0 {
		query.Where(trainingjob.NamespaceIn(p.NamespaceList...))
	}

	return query
}

func (r *trainingJobRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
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

	trainingJob, err := tx.TrainingJob.Query().Where(trainingjob.UUID(uuid), trainingjob.IsDeleted(true)).Only(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to get trainingjob: %w", err))
	}

	// Delete related data storage relationships and secrets
	err = tx.TrainingJob.Update().Where(trainingjob.UUID(uuid)).
		ClearDataStorages().
		Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete trainingjob storage relationships: %w", err))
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

	// Delete the trainingJob itself
	err = tx.TrainingJob.DeleteOne(trainingJob).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete trainingJob: %w", err))
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *trainingJobRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.data.db.TrainingJob.Update().Where(trainingjob.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
}

func (r *trainingJobRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*biz.TrainingJob, error) {
	res, err := r.data.db.TrainingJob.Query().Where(trainingjob.UUID(uuid)).
		WithDataStorages().
		WithFlavor().
		WithImage().
		WithQueue().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.TrainingJob), res)
}

func (r *trainingJobRepo) DetailByName(ctx context.Context, name string) (*biz.TrainingJob, error) {
	res, err := r.data.db.TrainingJob.Query().
		Where(trainingjob.Name(name)).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.TrainingJob), res)
}

// 在文件末尾添加方法
func (r *trainingJobRepo) GetStatusStatistics(ctx context.Context, params *biz.StatusCountParams) ([]*biz.StatusCount, error) {
	var results []*biz.StatusCount

	query := r.data.db.TrainingJob.Query().
		Where(trainingjob.IsDeleted(false))

	// 应用过滤条件
	if params.WorkspaceName != nil {
		query = query.Where(trainingjob.WorkspaceName(params.WorkspaceName.GetValue()))
	}
	if params.Namespace != nil {
		query = query.Where(trainingjob.Namespace(params.Namespace.GetValue()))
	}
	if params.Creator != nil {
		query = query.Where(trainingjob.Creator(params.Creator.GetValue()))
	}

	// 按状态分组统计
	err := query.
		GroupBy(trainingjob.FieldStatus).
		Aggregate(ent.Count()).
		Scan(ctx, &results)
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (r *trainingJobRepo) BatchStatusStatistics(ctx context.Context, params *biz.BatchStatusStatisticsParams) ([]*biz.BatchStatusStatisticsRepo, error) {
	var results []*biz.BatchStatusStatisticsRepo

	query := r.data.db.TrainingJob.Query().
		Where(trainingjob.IsDeleted(false))

	// 应用过滤条件
	if len(params.WorkspaceNames) > 0 {
		query = query.Where(trainingjob.WorkspaceNameIn(params.WorkspaceNames...))
	}
	if len(params.Namespaces) > 0 {
		query = query.Where(trainingjob.NamespaceIn(params.Namespaces...))
	}

	// 按状态分组统计
	err := query.
		GroupBy(trainingjob.FieldWorkspaceName, trainingjob.FieldNamespace, trainingjob.FieldStatus).
		Aggregate(ent.Count()).
		Scan(ctx, &results)
	if err != nil {
		return nil, err
	}

	return results, nil
}
