package data

import (
	"context"
	"fmt"
	"strings"
	"time"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/image"
	"nova/internal/data/ent/inference"
	"nova/internal/data/ent/inferenceversion"
	"nova/internal/data/ent/instance"
	"nova/internal/data/ent/label"
	"nova/internal/data/ent/repository"
	"nova/internal/data/ent/trainingjob"
	"nova/internal/kit"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type repositoryRepo struct {
	data *Data
	log  *log.Helper
}

// NewRepositoryRepo 初始化Repo
func NewRepositoryRepo(data *Data, logger log.Logger) biz.RepositoryRepo {
	return &repositoryRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *repositoryRepo) Create(ctx context.Context, bizRepository *biz.Repository) error {
	return r.data.db.Repository.
		Create().
		SetUUID(bizRepository.UUID).
		SetName(bizRepository.Name).
		SetAliasName(bizRepository.AliasName).
		SetDescription(bizRepository.Description).
		SetCategory(bizRepository.Category).
		SetRegistryID(bizRepository.RegistryID).
		SetSecretID(bizRepository.SecretID).
		SetType(bizRepository.Type).
		SetCreator(bizRepository.Creator).
		SetWorkspaceName(bizRepository.WorkspaceName).
		SetNamespace(bizRepository.Namespace).
		SetIsDeleted(bizRepository.IsDeleted).
		SetIsSynced(bizRepository.IsSynced).
		OnConflictColumns(repository.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *repositoryRepo) Update(ctx context.Context, bizRepository *biz.Repository) error {
	return r.data.db.Repository.
		Update().
		Where(repository.UUID(bizRepository.UUID)).
		SetUUID(bizRepository.UUID).
		SetName(bizRepository.Name).
		SetAliasName(bizRepository.AliasName).
		SetDescription(bizRepository.Description).
		SetCategory(bizRepository.Category).
		SetRegistryID(bizRepository.RegistryID).
		SetSecretID(bizRepository.SecretID).
		SetType(bizRepository.Type).
		SetCreator(bizRepository.Creator).
		SetWorkspaceName(bizRepository.WorkspaceName).
		SetNamespace(bizRepository.Namespace).
		SetIsDeleted(bizRepository.IsDeleted).
		SetIsSynced(bizRepository.IsSynced).
		Exec(ctx)
}

func (r *repositoryRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.Repository.Query().Where(repository.UUID(uuid), repository.IsDeleted(false)).Exist(ctx)
}

func (r *repositoryRepo) Deletable(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.Repository.
		Query().
		Where(repository.UUID(uuid), repository.IsDeleted(false)).
		QueryImages().
		Where(image.IsDeleted(false)).
		Exist(ctx)
}

func (r *repositoryRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.Repository, error) {
	res, err := r.data.db.Repository.Query().Where(repository.UUID(uuid)).
		WithImages(func(iq *ent.ImageQuery) {
			iq.Where(image.IsDeleted(false))
		}).
		WithRegistry().
		WithSecret().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Repository), res)
}

func (r *repositoryRepo) DetailWithImageEdges(ctx context.Context, uuid uuid.UUID) (*biz.Repository, error) {
	res, err := r.data.db.Repository.Query().Where(repository.UUID(uuid)).
		WithImages(func(iq *ent.ImageQuery) {
			iq.Order(image.BySize(sql.OrderDesc()))
			iq.Where(image.IsDeleted(false))
			iq.WithInstances(func(iq *ent.InstanceQuery) { iq.Where(instance.IsDeleted(false)) })
			iq.WithTrainingJobs(func(tjq *ent.TrainingJobQuery) { tjq.Where(trainingjob.IsDeleted(false)) })
			iq.WithLabels()
			// 在查询 Images 时直接关联 InferenceVersions
			iq.WithInferenceVersions(func(ivq *ent.InferenceVersionQuery) {
				ivq.Where(inferenceversion.IsDeleted(false)).
					Where(inferenceversion.HasCurrentInferenceWith(inference.IsDeleted(false))).
					WithInference(func(iq *ent.InferenceQuery) {
						iq.Where(inference.IsDeleted(false))
					})
			})
		}).
		WithRegistry().
		WithSecret().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Repository), res)
}

func (r *repositoryRepo) Total(ctx context.Context, params *biz.ListRepositoryParams) (int, error) {
	query := r.data.db.Repository.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *repositoryRepo) List(ctx context.Context, params *biz.ListRepositoryParams, page *kit.PageRequest) ([]*biz.Repository, error) {
	list, err := r.buildQuery(params, page).
		WithRegistry().
		WithImages(func(iq *ent.ImageQuery) {
			iq.Where(image.IsDeleted(false))
			if params.IsEnabled != nil {
				iq.Where(image.IsEnabled(params.IsEnabled.GetValue()))
			}
			if params.Arch != nil {
				iq.Where(
					func(s *sql.Selector) {
						s.Where(sql.Or(
							sql.ExprP("arch like '%"+params.Arch.GetValue()+"%'"),
							sql.ExprP("arch = ''"),
						))
					},
				)
			}
			if params.TrainEnabled != nil {
				iq.Where(image.TrainEnabled(params.TrainEnabled.GetValue()))
			}
			if len(params.LabelUUIDs) > 0 {
				labelUUIDs := kit.MapFunc(params.LabelUUIDs, func(s string) uuid.UUID {
					return uuid.MustParse(s)
				})
				for _, labelUUID := range labelUUIDs {
					iq.Where(image.HasLabelsWith(label.UUID(labelUUID)))
				}
			}
			iq.WithLabels()
		}).
		WithSecret().
		All(ctx)
	if err != nil {
		return nil, err
	}

	repositorys := make([]*biz.Repository, len(list))
	if err := copier.Copy(&repositorys, list); err != nil {
		return nil, err
	}

	return repositorys, nil
}

func (r *repositoryRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Repository.Update().Where(repository.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
}

func (r *repositoryRepo) Recover(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Repository.Update().Where(repository.UUID(uuid)).SetIsDeleted(false).Exec(ctx)
}

func (r *repositoryRepo) UnSyncedAllImages(ctx context.Context, id int64) error {
	return r.data.db.Image.Update().Where(image.RepositoryID(id), image.IsDeleted(false)).SetIsSynced(false).Exec(ctx)
}

func (r *repositoryRepo) DeleteUnSyncedImages(ctx context.Context, id int64) error {
	return r.data.db.Image.Update().Where(image.RepositoryID(id), image.IsDeleted(false), image.IsSynced(false)).SetIsDeleted(true).Exec(ctx)
}

func (r *repositoryRepo) UpsertImagesDetail(ctx context.Context, repo *biz.Repository, infos []biz.ImageInfo) (err error) {
	tx, err := r.data.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
			return
		}
	}()
	err = tx.Repository.
		Update().
		Where(repository.UUID(repo.UUID)).
		SetIsSynced(true).
		SetSyncedAt(time.Now()).
		Exec(ctx)
	if err != nil {
		return err
	}

	for _, info := range infos {
		artifact := info.Artifact
		tag := artifact[strings.LastIndex(artifact, ":")+1:]
		name := repo.Name + ":" + tag
		uuid := kit.GeneratorUUID(artifact, fmt.Sprint(repo.ID))
		err := tx.Image.Create().
			SetName(name).
			SetUUID(uuid).
			SetCategory(repo.Category).
			SetRegistryID(repo.RegistryID).
			SetRepositoryID(repo.ID).
			SetArtifact(artifact).
			SetType(repo.Type).
			SetSize(info.Size).
			SetDetail(info.Detail).
			SetArch(info.Arch).
			SetCreator(repo.Creator).
			SetWorkspaceName(repo.WorkspaceName).
			SetNamespace(repo.Namespace).
			SetIsSynced(true).
			SetSyncedAt(time.Now()).
			SetIsDeleted(false).
			SetIsEnabled(true).
			OnConflictColumns(image.FieldUUID).
			UpdateNewValues().
			Update(func(fu *ent.ImageUpsert) {
				fu.SetIgnore(image.FieldIsEnabled)
				if len(info.Arch) == 0 {
					fu.SetIgnore(image.FieldArch)
				}
				fu.SetIgnore(image.FieldTrainEnabled)
			}).
			Exec(ctx)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *repositoryRepo) buildQuery(p *biz.ListRepositoryParams, page *kit.PageRequest) *ent.RepositoryQuery {
	query := r.data.db.Repository.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, repository.Columns)

	return query
}

func (r *repositoryRepo) applyFilters(query *ent.RepositoryQuery, p *biz.ListRepositoryParams) *ent.RepositoryQuery {
	query.Where(repository.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(repository.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(repository.UUIDIn(p.UUIDs...))
	}

	if p.Name != nil {
		query.Where(repository.Or(repository.NameContains(p.Name.GetValue()), repository.AliasNameContains(p.Name.GetValue())))
	}
	if p.WorkspaceName != nil {
		query.Where(repository.WorkspaceName(p.WorkspaceName.GetValue()))
	}
	if p.Namespace != nil {
		query.Where(repository.Namespace(p.Namespace.GetValue()))
	}
	if p.Type != nil {
		query.Where(repository.Type(p.Type.GetValue()))
	}
	if p.Creator != nil {
		query.Where(repository.Creator(p.Creator.GetValue()))
	}
	if p.IsSynced != nil {
		query.Where(repository.IsSynced(p.IsSynced.GetValue()))
	}
	if p.Category != nil {
		query.Where(repository.Category(p.Category.GetValue()))
	}

	if len(p.NamespaceList) > 0 {
		query.Where(repository.NamespaceIn(p.NamespaceList...))
	}

	return query
}

func (r *repositoryRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	_, err := r.data.db.Repository.Delete().Where(repository.UUID(uuid), repository.IsDeleted(true)).Exec(ctx)
	return err
}

func (r *repositoryRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.data.db.Repository.Update().Where(repository.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
}

func (r *repositoryRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*biz.Repository, error) {
	res, err := r.data.db.Repository.Query().Where(repository.UUID(uuid)).
		WithImages().
		WithRegistry().
		WithSecret().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Repository), res)
}
