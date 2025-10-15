package data

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/trainingjob"
	"nova/internal/data/ent/volcanoqueue"
	"nova/internal/data/ent/volcanoqueueworkspace"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	"volcano.sh/apis/pkg/apis/scheduling/v1beta1"
)

type volcanoQueueRepo struct {
	data *Data
	log  *log.Helper
}

// NewVolcanoQueueRepo 初始化Repo
func NewVolcanoQueueRepo(data *Data, logger log.Logger) biz.VolcanoQueueRepo {
	return &volcanoQueueRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *volcanoQueueRepo) Create(
	ctx context.Context,
	bizVolcanoQueue *biz.VolcanoQueue,
	workspaceNames []string,
) error {
	tx, err := r.data.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
			return
		}
	}()

	var id int64
	id, err = tx.VolcanoQueue.
		Create().
		SetUUID(bizVolcanoQueue.UUID).
		SetName(bizVolcanoQueue.Name).
		SetAliasName(bizVolcanoQueue.AliasName).
		SetReclaimable(bizVolcanoQueue.Reclaimable).
		SetWeight(bizVolcanoQueue.Weight).
		SetStatus(bizVolcanoQueue.Status).
		SetCreator(bizVolcanoQueue.Creator).
		SetIsDeleted(bizVolcanoQueue.IsDeleted).
		OnConflictColumns(volcanoqueue.FieldUUID).
		UpdateNewValues().
		ID(ctx)
	if err != nil {
		return err
	}
	for _, workspaceName := range workspaceNames {
		err = tx.VolcanoQueueWorkspace.
			Create().
			SetUUID(kit.GeneratorUUID(fmt.Sprint(id), workspaceName)).
			SetVolcanoQueueID(id).
			SetWorkspaceName(workspaceName).
			OnConflictColumns(volcanoqueueworkspace.FieldUUID).
			UpdateNewValues().
			Exec(ctx)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *volcanoQueueRepo) Update(
	ctx context.Context,
	bizVolcanoQueue *biz.VolcanoQueue,
	workspaceNames []string,
) error {
	tx, err := r.data.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
			return
		}
	}()

	err = tx.VolcanoQueue.
		Update().
		Where(volcanoqueue.UUID(bizVolcanoQueue.UUID)).
		SetName(bizVolcanoQueue.Name).
		SetAliasName(bizVolcanoQueue.AliasName).
		SetReclaimable(bizVolcanoQueue.Reclaimable).
		SetWeight(bizVolcanoQueue.Weight).
		SetStatus(bizVolcanoQueue.Status).
		SetCreator(bizVolcanoQueue.Creator).
		SetIsDeleted(bizVolcanoQueue.IsDeleted).
		Exec(ctx)
	if err != nil {
		return err
	}

	id := bizVolcanoQueue.ID
	for _, workspaceName := range workspaceNames {
		err = tx.VolcanoQueueWorkspace.
			Create().
			SetUUID(kit.GeneratorUUID(fmt.Sprint(id), workspaceName)).
			SetVolcanoQueueID(id).
			SetWorkspaceName(workspaceName).
			OnConflictColumns(volcanoqueueworkspace.FieldUUID).
			UpdateNewValues().
			Exec(ctx)
		if err != nil {
			return err
		}
	}
	_, err = tx.VolcanoQueueWorkspace.Delete().
		Where(volcanoqueueworkspace.VolcanoQueueID(id)).
		Where(volcanoqueueworkspace.WorkspaceNameNotIn(workspaceNames...)).
		Exec(ctx)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *volcanoQueueRepo) SyncStatus(ctx context.Context, queues *v1beta1.QueueList) error {
	builders := make([]*ent.VolcanoQueueCreate, len(queues.Items))
	for i, queue := range queues.Items {
		uuid := kit.GeneratorUUID(queue.Name)
		builders[i] = r.data.db.VolcanoQueue.
			Create().
			SetUUID(uuid).
			SetName(queue.Name).
			SetAliasName(queue.Name).
			SetReclaimable(*queue.Spec.Reclaimable).
			SetWeight(queue.Spec.Weight).
			SetStatus(queue.Status).
			SetCreator("admin").
			SetSyncedAt(time.Now())
	}

	return r.data.db.VolcanoQueue.
		CreateBulk(builders...).
		OnConflictColumns(volcanoqueue.FieldUUID).
		UpdateStatus().
		UpdateSyncedAt().
		Exec(ctx)
}

func (r *volcanoQueueRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.VolcanoQueue.Query().Where(volcanoqueue.UUID(uuid), volcanoqueue.IsDeleted(false)).Exist(ctx)
}

func (r *volcanoQueueRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.VolcanoQueue, error) {
	res, err := r.data.db.VolcanoQueue.Query().Where(volcanoqueue.UUID(uuid)).
		WithVolcanoQueueWorkspaces().
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return kit.AutoCopy(new(biz.VolcanoQueue), res)
}

func (r *volcanoQueueRepo) DetailByName(ctx context.Context, name string) (*biz.VolcanoQueue, error) {
	res, err := r.data.db.VolcanoQueue.Query().Where(volcanoqueue.Name(name)).
		WithVolcanoQueueWorkspaces().
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return kit.AutoCopy(new(biz.VolcanoQueue), res)
}

func (r *volcanoQueueRepo) List(
	ctx context.Context,
	params *biz.ListVolcanoQueueParams,
	page *kit.PageRequest,
) ([]*biz.VolcanoQueue, error) {
	list, err := r.buildQuery(params, page).
		WithVolcanoQueueWorkspaces().
		WithTrainingJobs(func(tjq *ent.TrainingJobQuery) {
			tjq.Where(trainingjob.IsDeleted(false))
		}).All(ctx)
	if err != nil {
		return nil, err
	}

	volcanoQueues := make([]*biz.VolcanoQueue, len(list))
	if err := copier.Copy(&volcanoQueues, list); err != nil {
		return nil, err
	}

	return volcanoQueues, nil
}

func (r *volcanoQueueRepo) Total(ctx context.Context, params *biz.ListVolcanoQueueParams) (int, error) {
	return r.buildQuery(params, nil).Count(ctx)
}

func (r *volcanoQueueRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.VolcanoQueue.Update().Where(volcanoqueue.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
}

func (r *volcanoQueueRepo) Recover(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.VolcanoQueue.Update().Where(volcanoqueue.UUID(uuid)).SetIsDeleted(false).Exec(ctx)
}

func (r *volcanoQueueRepo) buildQuery(p *biz.ListVolcanoQueueParams, page *kit.PageRequest) *ent.VolcanoQueueQuery {
	query := r.data.db.VolcanoQueue.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, volcanoqueue.Columns)

	return query
}

func (r *volcanoQueueRepo) applyFilters(query *ent.VolcanoQueueQuery, p *biz.ListVolcanoQueueParams) *ent.VolcanoQueueQuery {
	query.Where(volcanoqueue.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(volcanoqueue.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(volcanoqueue.UUIDIn(p.UUIDs...))
	}

	if p.WorkspaceName != nil {
		query = query.WithVolcanoQueueWorkspaces(func(vqwq *ent.VolcanoQueueWorkspaceQuery) {
			vqwq.Where(volcanoqueueworkspace.WorkspaceName(p.WorkspaceName.Value))
		}).Where(
			volcanoqueue.HasVolcanoQueueWorkspacesWith(
				volcanoqueueworkspace.WorkspaceName(p.WorkspaceName.Value),
			),
		)
	}
	if p.Name != nil {
		query = query.Where(volcanoqueue.NameContains(p.Name.Value))
	}

	return query
}

func (r *volcanoQueueRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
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

	volcanoQueue, err := tx.VolcanoQueue.Query().Where(volcanoqueue.UUID(uuid), volcanoqueue.IsDeleted(true)).Only(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to get volcanoqueue: %w", err))
	}

	// Delete all related training jobs
	err = tx.VolcanoQueue.Update().
		Where(volcanoqueue.UUID(uuid)).
		ClearVolcanoQueueWorkspaces().
		Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to clear volcanoqueue workspaces: %w", err))
	}

	// Delete itself
	err = tx.VolcanoQueue.DeleteOne(volcanoQueue).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete storage: %w", err))
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *volcanoQueueRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.data.db.VolcanoQueue.Update().Where(volcanoqueue.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
}

func (r *volcanoQueueRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*biz.VolcanoQueue, error) {
	res, err := r.data.db.VolcanoQueue.Query().Where(volcanoqueue.UUID(uuid)).
		WithTrainingJobs().
		WithVolcanoQueueWorkspaces().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.VolcanoQueue), res)
}
