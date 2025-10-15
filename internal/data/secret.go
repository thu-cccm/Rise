package data

import (
	"context"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/instance"
	"nova/internal/data/ent/repository"
	"nova/internal/data/ent/secret"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type secretRepo struct {
	data *Data
	log  *log.Helper
}

// NewSecretRepo 初始化Repo
func NewSecretRepo(data *Data, logger log.Logger) biz.SecretRepo {
	return &secretRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *secretRepo) Create(ctx context.Context, bizSecret *biz.Secret) error {
	return r.data.db.Secret.
		Create().
		SetUUID(bizSecret.UUID).
		SetName(bizSecret.Name).
		SetDescription(bizSecret.Description).
		SetScope(string(bizSecret.Scope)).
		SetType(string(bizSecret.Type)).
		SetData(bizSecret.Data).
		SetCreator(bizSecret.Creator).
		SetWorkspaceName(bizSecret.WorkspaceName).
		SetNamespace(bizSecret.Namespace).
		SetIsEnabled(bizSecret.IsEnabled).
		SetIsDeleted(bizSecret.IsDeleted).
		OnConflictColumns(secret.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *secretRepo) Update(ctx context.Context, bizSecret *biz.Secret) error {
	return r.data.db.Secret.
		Update().
		Where(secret.UUID(bizSecret.UUID)).
		SetName(bizSecret.Name).
		SetDescription(bizSecret.Description).
		SetScope(string(bizSecret.Scope)).
		SetType(string(bizSecret.Type)).
		SetData(bizSecret.Data).
		SetCreator(bizSecret.Creator).
		SetWorkspaceName(bizSecret.WorkspaceName).
		SetNamespace(bizSecret.Namespace).
		SetIsEnabled(bizSecret.IsEnabled).
		SetIsDeleted(bizSecret.IsDeleted).
		Exec(ctx)
}

func (r *secretRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.Secret, error) {
	res, err := r.data.db.Secret.
		Query().
		Where(secret.UUID(uuid)).
		WithInstances(func(iq *ent.InstanceQuery) {
			iq.Where(instance.IsDeleted(false))
		}).
		WithRepositories(func(rq *ent.RepositoryQuery) {
			rq.Where(repository.IsDeleted(false))
		}).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Secret), res)
}

func (r *secretRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.Secret.Query().Where(secret.UUID(uuid), secret.IsDeleted(false)).Exist(ctx)
}

func (r *secretRepo) Total(ctx context.Context, params *biz.ListSecretParams) (int, error) {
	query := r.data.db.Secret.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *secretRepo) List(ctx context.Context, params *biz.ListSecretParams, page *kit.PageRequest) ([]*biz.Secret, error) {
	list, err := r.buildQuery(params, page).
		WithInstances(func(iq *ent.InstanceQuery) {
			iq.Where(instance.IsDeleted(false))
		}).
		WithRepositories(func(rq *ent.RepositoryQuery) {
			rq.Where(repository.IsDeleted(false))
		}).
		All(ctx)
	if err != nil {
		return nil, err
	}

	secrets := make([]*biz.Secret, len(list))
	if err := copier.Copy(&secrets, list); err != nil {
		return nil, err
	}

	return secrets, nil
}

func (r *secretRepo) buildQuery(params *biz.ListSecretParams, page *kit.PageRequest) *ent.SecretQuery {
	query := r.data.db.Secret.Query()
	query = r.applyFilters(query, params)

	applyPagination(query, page, secret.Columns)

	return query
}

func (r *secretRepo) applyFilters(query *ent.SecretQuery, p *biz.ListSecretParams) *ent.SecretQuery {
	query.Where(secret.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(secret.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(secret.UUIDIn(p.UUIDs...))
	}

	if p.IsEnabled != nil {
		query = query.Where(secret.IsEnabled(p.IsEnabled.GetValue()))
	}
	if p.Name != nil {
		query = query.Where(secret.NameContains(p.Name.GetValue()))
	}
	if p.Scope != nil {
		query = query.Where(secret.Scope(p.Scope.GetValue()))
	}
	if p.Type != nil {
		query = query.Where(secret.Type(p.Type.GetValue()))
	}
	if p.Creator != nil {
		query = query.Where(secret.Creator(p.Creator.GetValue()))
	}
	if p.WorkspaceName != nil {
		query = query.Where(secret.WorkspaceName(p.WorkspaceName.GetValue()))
	}
	if p.Namespace != nil {
		query = query.Where(secret.Namespace(p.Namespace.GetValue()))
	}

	if len(p.NamespaceList) > 0 {
		query = query.Where(secret.NamespaceIn(p.NamespaceList...))
	}

	return query
}

func (r *secretRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Secret.Update().Where(secret.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
}

func (r *secretRepo) Recover(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Secret.Update().Where(secret.UUID(uuid)).SetIsDeleted(false).Exec(ctx)
}

func (r *secretRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	_, err := r.data.db.Secret.Delete().Where(secret.UUID(uuid), secret.IsDeleted(true)).Exec(ctx)
	return err
}

func (r *secretRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.data.db.Secret.Update().Where(secret.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
}

func (r *secretRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*biz.Secret, error) {
	res, err := r.data.db.Secret.Query().Where(secret.UUID(uuid)).
		WithInstances().
		WithRepositories().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Secret), res)
}
