package data

import (
	"context"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/flavor"
	"nova/internal/data/ent/instance"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type flavorRepo struct {
	data *Data
	log  *log.Helper
}

// NewFlavorRepo 初始化Repo
func NewFlavorRepo(data *Data, logger log.Logger) biz.FlavorRepo {
	return &flavorRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *flavorRepo) Create(ctx context.Context, bizFlavor *biz.Flavor) error {
	return r.data.db.Flavor.
		Create().
		SetUUID(bizFlavor.UUID).
		SetName(bizFlavor.Name).
		SetDescription(bizFlavor.Description).
		SetVcpus(bizFlavor.Vcpus).
		SetRAM(bizFlavor.RAM).
		SetDisk(bizFlavor.Disk).
		SetType(bizFlavor.Type).
		SetArch(bizFlavor.Arch).
		SetCardManufacturer(bizFlavor.CardManufacturer).
		SetCardType(bizFlavor.CardType).
		SetGpuFlavorName(bizFlavor.GpuFlavorName).
		SetGpuFlavorInfo(bizFlavor.GpuFlavorInfo).
		SetIsEnabled(bizFlavor.IsEnabled).
		SetIsDeleted(bizFlavor.IsDeleted).
		OnConflictColumns(flavor.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *flavorRepo) Update(ctx context.Context, bizFlavor *biz.Flavor) error {
	return r.data.db.Flavor.
		Update().
		Where(flavor.UUID(bizFlavor.UUID)).
		SetName(bizFlavor.Name).
		SetDescription(bizFlavor.Description).
		SetVcpus(bizFlavor.Vcpus).
		SetRAM(bizFlavor.RAM).
		SetDisk(bizFlavor.Disk).
		SetType(bizFlavor.Type).
		SetArch(bizFlavor.Arch).
		SetCardManufacturer(bizFlavor.CardManufacturer).
		SetCardType(bizFlavor.CardType).
		SetGpuFlavorName(bizFlavor.GpuFlavorName).
		SetGpuFlavorInfo(bizFlavor.GpuFlavorInfo).
		SetIsEnabled(bizFlavor.IsEnabled).
		SetIsDeleted(bizFlavor.IsDeleted).
		Exec(ctx)
}

func (r *flavorRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.Flavor.Query().Where(flavor.UUID(uuid), flavor.IsDeleted(false)).Exist(ctx)
}

func (r *flavorRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.Flavor, error) {
	res, err := r.data.db.Flavor.Query().Where(flavor.UUID(uuid)).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Flavor), res)
}

func (r *flavorRepo) Total(ctx context.Context, params *biz.ListFlavorParams) (int, error) {
	query := r.data.db.Flavor.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *flavorRepo) List(ctx context.Context, params *biz.ListFlavorParams, page *kit.PageRequest) ([]*biz.Flavor, error) {
	list, err := r.buildQuery(params, page).
		WithInstances(func(iq *ent.InstanceQuery) {
			iq.Where(instance.IsDeleted(false))
		}).
		All(ctx)
	if err != nil {
		return nil, err
	}

	flavors := make([]*biz.Flavor, len(list))
	if err := copier.Copy(&flavors, list); err != nil {
		return nil, err
	}

	return flavors, nil
}

func (r *flavorRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Flavor.Update().Where(flavor.UUID(uuid)).SetIsDeleted(true).Exec(ctx)
}

func (r *flavorRepo) Recover(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Flavor.Update().Where(flavor.UUID(uuid)).SetIsDeleted(false).Exec(ctx)
}

func (r *flavorRepo) buildQuery(p *biz.ListFlavorParams, page *kit.PageRequest) *ent.FlavorQuery {
	query := r.data.db.Flavor.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, flavor.Columns)

	return query
}

func (r *flavorRepo) applyFilters(query *ent.FlavorQuery, p *biz.ListFlavorParams) *ent.FlavorQuery {
	query.Where(flavor.IsDeleted(p.IsDeleted))
	if p.UpdatedBefore != nil {
		query.Where(flavor.UpdatedAtLTE(*p.UpdatedBefore))
	}
	if len(p.UUIDs) > 0 {
		query.Where(flavor.UUIDIn(p.UUIDs...))
	}

	if p.Name != nil {
		query.Where(flavor.NameContains(p.Name.GetValue()))
	}
	if p.Type != nil {
		query.Where(flavor.Type(p.Type.GetValue()))
	}
	if p.IsEnabled != nil {
		query.Where(flavor.IsEnabled(p.IsEnabled.GetValue()))
	}
	if p.Arch != nil {
		query.Where(flavor.Arch(p.Arch.GetValue()))
	}

	if p.CardManufacturer != nil {
		query.Where(flavor.CardManufacturer(p.CardManufacturer.GetValue()))
	}

	if p.CardType != nil {
		query.Where(flavor.CardType(p.CardType.GetValue()))
	}

	if p.IsEnabled != nil {
		query.Where(flavor.IsEnabled(p.IsEnabled.GetValue()))
	}

	return query
}

func (r *flavorRepo) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	_, err := r.data.db.Flavor.Delete().Where(flavor.UUID(uuid), flavor.IsDeleted(true)).Exec(ctx)
	return err
}

func (r *flavorRepo) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.data.db.Flavor.Update().Where(flavor.UUIDIn(uuids...)).SetIsDeleted(false).Exec(ctx)
}

func (r *flavorRepo) DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*biz.Flavor, error) {
	res, err := r.data.db.Flavor.Query().Where(flavor.UUID(uuid)).
		WithInstances().
		WithTrainingJobs().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return kit.AutoCopy(new(biz.Flavor), res)
}
