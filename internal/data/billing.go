package data

import (
	"context"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/billing"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type billingRepo struct {
	data *Data
	log  *log.Helper
}

func NewBillingRepo(data *Data, logger log.Logger) biz.BillingRepo {
	return &billingRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *billingRepo) Create(ctx context.Context, bizBilling *biz.Billing) error {
	return r.data.db.Billing.
		Create().
		SetUUID(bizBilling.UUID).
		SetLevel(bizBilling.Level).
		SetResource(bizBilling.Resource).
		SetName(bizBilling.Name).
		SetWorkspaceName(bizBilling.WorkspaceName).
		SetDescription(bizBilling.Description).
		SetData(bizBilling.Data).
		SetCost(bizBilling.Cost).
		SetPeriod(bizBilling.Period).
		SetIsDeleted(bizBilling.IsDeleted).
		OnConflictColumns(billing.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *billingRepo) Update(ctx context.Context, bizBilling *biz.Billing) error {
	return r.data.db.Billing.
		Update().
		Where(billing.UUID(bizBilling.UUID)).
		SetUUID(bizBilling.UUID).
		SetLevel(bizBilling.Level).
		SetResource(bizBilling.Resource).
		SetName(bizBilling.Name).
		SetWorkspaceName(bizBilling.WorkspaceName).
		SetDescription(bizBilling.Description).
		SetData(bizBilling.Data).
		SetCost(bizBilling.Cost).
		SetPeriod(bizBilling.Period).
		SetIsDeleted(bizBilling.IsDeleted).
		Exec(ctx)
}

func (r *billingRepo) BatchUpsert(ctx context.Context, bizBillings []*biz.Billing) error {
	builders := make([]*ent.BillingCreate, len(bizBillings))
	for i, bizBilling := range bizBillings {
		builders[i] = r.data.db.Billing.
			Create().
			SetUUID(bizBilling.UUID).
			SetLevel(bizBilling.Level).
			SetResource(bizBilling.Resource).
			SetName(bizBilling.Name).
			SetWorkspaceName(bizBilling.WorkspaceName).
			SetDescription(bizBilling.Description).
			SetData(bizBilling.Data).
			SetCost(bizBilling.Cost).
			SetPeriod(bizBilling.Period).
			SetIsDeleted(bizBilling.IsDeleted)
	}
	return r.data.db.Billing.CreateBulk(builders...).
		OnConflictColumns(billing.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *billingRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.Billing.Query().Where(billing.UUID(uuid)).Where(billing.IsDeleted(false)).Exist(ctx)
}

func (r *billingRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.Billing, error) {
	res, err := r.data.db.Billing.Query().Where(billing.UUID(uuid)).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Billing), res)
}

func (r *billingRepo) Total(ctx context.Context, params *biz.ListBillingParams) (int, error) {
	query := r.data.db.Billing.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *billingRepo) List(ctx context.Context, params *biz.ListBillingParams, page *kit.PageRequest) ([]*biz.Billing, error) {
	list, err := r.buildQuery(params, page).All(ctx)
	if err != nil {
		return nil, err
	}

	billings := make([]*biz.Billing, len(list))
	if err := copier.Copy(&billings, list); err != nil {
		return nil, err
	}

	return billings, nil
}

func (r *billingRepo) buildQuery(p *biz.ListBillingParams, page *kit.PageRequest) *ent.BillingQuery {
	query := r.data.db.Billing.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, billing.Columns)

	return query
}

func (r *billingRepo) applyFilters(query *ent.BillingQuery, p *biz.ListBillingParams) *ent.BillingQuery {
	query.Where(billing.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(billing.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(billing.UUIDIn(p.UUIDs...))
	}

	if p.Level != nil {
		query.Where(billing.Level(biz.BillingLevel(p.Level.GetValue())))
	}
	if p.Resource != nil {
		query.Where(billing.Resource(biz.BillingResource(p.Resource.GetValue())))
	}
	if p.ResourceList != nil {
		resourceList := kit.MapFunc(p.ResourceList, func(s *wrappers.StringValue) biz.BillingResource {
			return biz.BillingResource(s.GetValue())
		})
		query.Where(billing.ResourceIn(resourceList...))
	}
	if p.Name != nil {
		query.Where(billing.NameContains(p.Name.GetValue()))
	}
	if p.WorkspaceName != nil {
		query.Where(billing.WorkspaceName(p.WorkspaceName.GetValue()))
	}

	return query
}

func (r *billingRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Billing.Update().Where(billing.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
}

func (r *billingRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	_, err := r.data.db.Billing.Delete().Where(billing.UUID(uuid), billing.IsDeleted(true)).Exec(ctx)
	return err
}

func (r *billingRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.data.db.Billing.Update().Where(billing.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
}

func (r *billingRepo) GetAllBillingsByResource(ctx context.Context, resource biz.BillingResource) ([]*biz.Billing, error) {
	list, err := r.data.db.Billing.Query().Where(billing.Resource(resource)).Where(billing.IsDeleted(false)).All(ctx)
	if err != nil {
		return nil, err
	}

	billings := make([]*biz.Billing, len(list))
	if err := copier.Copy(&billings, list); err != nil {
		return nil, err
	}

	return billings, nil
}
