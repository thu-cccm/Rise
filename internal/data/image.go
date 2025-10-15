package data

import (
	"context"
	"errors"
	"fmt"
	"time"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/image"
	"nova/internal/data/ent/instance"
	"nova/internal/data/ent/trainingjob"
	"nova/internal/kit"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type imageRepo struct {
	data *Data
	log  *log.Helper
}

// NewImageRepo 初始化Repo
func NewImageRepo(data *Data, logger log.Logger) biz.ImageRepo {
	return &imageRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *imageRepo) Create(ctx context.Context, bizImage *biz.Image) (img *biz.Image, err error) {
	err = r.data.db.Image.
		Create().
		SetUUID(bizImage.UUID).
		SetName(bizImage.Name).
		SetCategory(bizImage.Category).
		SetRegistryID(bizImage.RegistryID).
		SetRepositoryID(bizImage.RepositoryID).
		SetType(bizImage.Type).
		SetArch(bizImage.Arch).
		SetTrainEnabled(bizImage.TrainEnabled).
		SetSize(bizImage.Size).
		SetArtifact(bizImage.Artifact).
		SetWorkspaceName(bizImage.WorkspaceName).
		SetNamespace(bizImage.Namespace).
		SetCreator(bizImage.Creator).
		SetDetail(bizImage.Detail).
		SetIsEnabled(bizImage.IsEnabled).
		SetIsDeleted(bizImage.IsDeleted).
		SetIsSynced(bizImage.IsSynced).
		AddLabelIDs(bizImage.LabelIDs...).
		OnConflictColumns(image.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
	if err != nil {
		return
	}
	return r.Detail(ctx, bizImage.UUID)
}

func (r *imageRepo) Update(ctx context.Context, bizImage *biz.Image) (err error) {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return
	}
	defer func() {
		if err != nil {
			rollbackErr := tx.Rollback()
			if rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}
			return
		}
	}()

	update := tx.Image.
		Update().
		Where(image.UUID(bizImage.UUID)).
		SetUUID(bizImage.UUID).
		SetName(bizImage.Name).
		SetCategory(bizImage.Category).
		SetRegistryID(bizImage.RegistryID).
		SetRepositoryID(bizImage.RepositoryID).
		SetType(bizImage.Type).
		SetArch(bizImage.Arch).
		SetTrainEnabled(bizImage.TrainEnabled).
		SetSize(bizImage.Size).
		SetArtifact(bizImage.Artifact).
		SetWorkspaceName(bizImage.WorkspaceName).
		SetNamespace(bizImage.Namespace).
		SetCreator(bizImage.Creator).
		SetDetail(bizImage.Detail).
		SetIsEnabled(bizImage.IsEnabled).
		SetIsDeleted(bizImage.IsDeleted).
		SetIsSynced(bizImage.IsSynced)
	if err = update.Exec(ctx); err != nil {
		return
	}
	if err = update.ClearLabels().Exec(ctx); err != nil {
		return
	}
	if len(bizImage.LabelIDs) > 0 {
		if err = update.AddLabelIDs(bizImage.LabelIDs...).Exec(ctx); err != nil {
			return
		}
	}
	return tx.Commit()
}

func (r *imageRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.Image.Query().Where(image.UUID(uuid), image.IsDeleted(false)).Exist(ctx)
}

func (r *imageRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.Image, error) {
	res, err := r.data.db.Image.Query().Where(image.UUID(uuid)).
		WithRegistry().
		WithRepository(func(rq *ent.RepositoryQuery) {
			rq.WithSecret()
		}).
		WithInstances(func(iq *ent.InstanceQuery) {
			iq.Where(instance.IsDeleted(false))
		}).
		WithTrainingJobs(func(tjq *ent.TrainingJobQuery) {
			tjq.Where(trainingjob.IsDeleted(false))
		}).
		WithLabels().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Image), res)
}

func (r *imageRepo) Total(ctx context.Context, params *biz.ListImageParams) (int, error) {
	query := r.data.db.Image.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *imageRepo) List(ctx context.Context, params *biz.ListImageParams, page *kit.PageRequest) ([]*biz.Image, error) {
	list, err := r.buildQuery(params, page).All(ctx)
	if err != nil {
		return nil, err
	}

	imgs := make([]*biz.Image, len(list))
	if err := copier.Copy(&imgs, list); err != nil {
		return nil, err
	}

	return imgs, nil
}

func (r *imageRepo) ChangeName(ctx context.Context, uuid uuid.UUID, name string) error {
	return r.data.db.Image.Update().Where(image.UUID(uuid)).SetName(name).Exec(ctx)
}

func (r *imageRepo) ChangeArch(ctx context.Context, uuid uuid.UUID, arch []string) error {
	return r.data.db.Image.Update().Where(image.UUID(uuid)).SetArch(arch).Exec(ctx)
}

func (r *imageRepo) ChangeImage(ctx context.Context, uuid uuid.UUID, arch []string, isEnabled bool) error {
	return r.data.db.Image.Update().
		Where(image.UUID(uuid)).
		SetArch(arch).
		SetIsEnabled(isEnabled).
		Exec(ctx)
}

func (r *imageRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Image.Update().Where(image.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
}

func (r *imageRepo) Recover(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Image.Update().Where(image.UUID(uuid)).SetIsDeleted(false).Exec(ctx)
}

func (r *imageRepo) UpdateDetail(ctx context.Context, uuid uuid.UUID, info biz.ImageInfo) error {
	upd := r.data.db.Image.Update().
		Where(image.UUID(uuid)).
		SetIsSynced(true).
		SetDetail(info.Detail).
		SetSyncedAt(time.Now()).
		SetIsDeleted(false)
	if len(info.Arch) > 0 {
		upd.SetArch(info.Arch)
	}
	if info.Size != 0 {
		upd.SetSize(info.Size)
	}
	return upd.Exec(ctx)
}

func (r *imageRepo) buildQuery(p *biz.ListImageParams, page *kit.PageRequest) *ent.ImageQuery {
	query := r.data.db.Image.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, image.Columns)

	return query
}

func (r *imageRepo) applyFilters(query *ent.ImageQuery, p *biz.ListImageParams) *ent.ImageQuery {
	query.Where(image.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(image.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(image.UUIDIn(p.UUIDs...))
	}

	if p.Name != nil {
		query.Where(image.NameContains(p.Name.GetValue()))
	}
	if p.Namespace != nil {
		query.Where(image.Namespace(p.Namespace.GetValue()))
	}
	if p.WorkspaceName != nil {
		query.Where(image.WorkspaceName(p.WorkspaceName.GetValue()))
	}
	if p.Creator != nil {
		query.Where(image.Creator(p.Creator.GetValue()))
	}
	if p.Type != nil {
		query.Where(image.Type(p.Type.GetValue()))
	} else {
		query.Where(image.Type(biz.PublicImage))
	}
	if p.IsEnabled != nil {
		query.Where(image.IsEnabled(p.IsEnabled.GetValue()))
	}
	if p.Arch != nil {
		query.Where(
			func(s *sql.Selector) {
				s.Where(sql.Or(
					sql.ExprP("arch like '%"+p.Arch.GetValue()+"%'"),
					sql.ExprP("arch = ''"),
				))
			},
		)
	}
	if p.TrainEnabled != nil {
		query.Where(image.TrainEnabled(p.TrainEnabled.GetValue()))
	}

	return query
}

func (r *imageRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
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

	img, err := tx.Image.Query().Where(image.UUID(uuid), image.IsDeleted(true)).Only(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to get image: %w", err))
	}

	// Delete relationships
	err = tx.Image.Update().Where(image.UUID(uuid)).
		ClearLabels().
		Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete image relationships: %w", err))
	}

	// Delete itself
	err = tx.Image.DeleteOne(img).Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("failed to delete image: %w", err))
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *imageRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.data.db.Image.Update().Where(image.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
}

func (r *imageRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*biz.Image, error) {
	res, err := r.data.db.Image.Query().Where(image.UUID(uuid)).
		WithInstances().
		WithLabels().
		WithRegistry().
		WithRepository().
		WithTrainingJobs().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Image), res)
}
