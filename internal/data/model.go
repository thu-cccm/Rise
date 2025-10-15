package data

import (
	"context"
	"errors"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/label"
	"nova/internal/data/ent/model"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type modelRepo struct {
	data *Data
	log  *log.Helper
}

// NewModelRepo 初始化Repo
func NewModelRepo(data *Data, logger log.Logger) biz.ModelRepo {
	return &modelRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *modelRepo) Create(ctx context.Context, bizModel *biz.Model) error {
	return r.data.db.Model.Create().
		SetUUID(bizModel.UUID).
		SetName(bizModel.Name).
		SetAliasName(bizModel.AliasName).
		SetDescription(bizModel.Description).
		SetManufacturer(bizModel.Manufacturer).
		SetReleaseTime(bizModel.ReleaseTime).
		SetContextLength(bizModel.ContextLength).
		SetMaxOutputTokens(bizModel.MaxOutputTokens).
		SetPath(bizModel.Path).
		SetType(bizModel.Type).
		SetWorkspaceName(bizModel.WorkspaceName).
		SetProjectName(bizModel.ProjectName).
		SetLevel(bizModel.Level).
		SetEnvs(bizModel.Envs).
		SetInferEngineAndArgsList(bizModel.InferEngineAndArgsList).
		SetPort(bizModel.Port).
		SetDeployedChangeEnabled(bizModel.DeployedChangeEnabled).
		SetParameters(bizModel.Parameters).
		SetDataType(bizModel.DataType).
		SetConfiguration(*bizModel.Configuration).
		AddLabelIDs(bizModel.LabelIDs...).
		Exec(ctx)
}

func (r *modelRepo) Update(ctx context.Context, bizModel *biz.Model) error {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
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

	update := r.data.db.Model.Update().
		Where(model.UUID(bizModel.UUID)).
		SetAliasName(bizModel.AliasName).
		SetDescription(bizModel.Description).
		SetManufacturer(bizModel.Manufacturer).
		SetReleaseTime(bizModel.ReleaseTime).
		SetContextLength(bizModel.ContextLength).
		SetMaxOutputTokens(bizModel.MaxOutputTokens).
		SetPath(bizModel.Path).
		SetType(bizModel.Type).
		SetLevel(bizModel.Level).
		SetEnvs(bizModel.Envs).
		SetInferEngineAndArgsList(bizModel.InferEngineAndArgsList).
		SetPort(bizModel.Port).
		SetDeployedChangeEnabled(bizModel.DeployedChangeEnabled).
		SetParameters(bizModel.Parameters).
		SetDataType(bizModel.DataType).
		SetConfiguration(*bizModel.Configuration).
		ClearLabels()

	if err = update.Exec(ctx); err != nil {
		return err
	}
	if err = update.ClearLabels().Exec(ctx); err != nil {
		return err
	}
	if len(bizModel.LabelIDs) > 0 {
		if err = update.AddLabelIDs(bizModel.LabelIDs...).Exec(ctx); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *modelRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Model.Update().
		Where(model.UUID(uuid)).
		SetIsDeleted(true).
		Exec(ctx)
}

func (r *modelRepo) Get(ctx context.Context, uuid uuid.UUID) (*biz.Model, error) {
	model, err := r.data.db.Model.Query().
		Where(model.UUID(uuid)).
		WithLabels().
		First(ctx)
	if err != nil {
		return nil, err
	}
	result := &biz.Model{}
	if err := copier.Copy(result, model); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *modelRepo) GetByName(ctx context.Context, name string) (*biz.Model, error) {
	model, err := r.data.db.Model.Query().
		Where(model.Name(name)).
		WithLabels().
		First(ctx)
	if err != nil {
		return nil, err
	}
	result := &biz.Model{}
	if err := copier.Copy(result, model); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *modelRepo) Exist(ctx context.Context, name string) (bool, error) {
	exist, err := r.data.db.Model.Query().Where(model.Name(name)).Exist(ctx)
	if err != nil {
		return false, err
	}
	return exist, nil
}

func (r *modelRepo) List(ctx context.Context, params *biz.ListModelParams, page *kit.PageRequest) ([]*biz.Model, error) {
	models, err := r.buildQuery(params, page).WithLabels().All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*biz.Model, 0)
	if err := copier.Copy(&result, models); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *modelRepo) buildQuery(p *biz.ListModelParams, page *kit.PageRequest) *ent.ModelQuery {
	query := r.data.db.Model.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, model.Columns)
	return query
}

func (r *modelRepo) applyFilters(query *ent.ModelQuery, p *biz.ListModelParams) *ent.ModelQuery {
	query = query.Where(model.IsDeleted(false))
	if p.CategoryLabelIDs != nil {
		for _, labelIDs := range p.CategoryLabelIDs {
			query.Where(model.HasLabelsWith(label.IDIn(labelIDs...)))
		}
	}
	if p.Name != "" {
		query.Where(model.Or(model.NameContainsFold(p.Name), model.AliasNameContainsFold(p.Name)))
	}
	if p.Type != "" {
		query.Where(model.Type(p.Type))
	}
	if p.WorkspaceName != "" {
		query.Where(model.WorkspaceName(p.WorkspaceName))
	}
	if p.ProjectName != "" {
		query.Where(model.ProjectName(p.ProjectName))
	}
	if p.IsEnabled != nil {
		query.Where(model.IsEnabled(p.IsEnabled.GetValue()))
	}
	if len(p.UUIDs) > 0 {
		query.Where(model.UUIDIn(p.UUIDs...))
	}
	return query
}

func (r *modelRepo) Total(ctx context.Context, params *biz.ListModelParams) (int, error) {
	query := r.data.db.Model.Query()
	query = r.applyFilters(query, params)
	return query.Count(ctx)
}

func (r *modelRepo) SetIsEnabled(ctx context.Context, uuid uuid.UUID, isEnabled bool) error {
	return r.data.db.Model.Update().
		Where(model.UUID(uuid)).
		SetIsEnabled(isEnabled).
		Exec(ctx)
}

func (r *modelRepo) GetManufacturerWithModels(ctx context.Context) ([]*biz.Model, error) {
	var res []*biz.Model
	err := r.data.db.Model.Query().
		Select(model.FieldManufacturer, model.FieldName).
		Where(model.IsEnabledEQ(true)).
		GroupBy(model.FieldManufacturer, model.FieldName).
		Scan(ctx, &res)
	if err != nil {
		return nil, err
	}
	return res, nil
}
