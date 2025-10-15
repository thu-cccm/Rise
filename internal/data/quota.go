package data

import (
	"context"

	"nova/internal/biz"
	"nova/internal/data/ent/quota"
	"nova/internal/data/ent/quotaoccupyrecord"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type quotaRepo struct {
	data *Data
	log  *log.Helper
}

func NewQuotaRepo(data *Data, logger log.Logger) biz.QuotaRepo {
	return &quotaRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *quotaRepo) Create(ctx context.Context, bizQuota *biz.Quota) error {
	return r.data.db.Quota.
		Create().
		SetUUID(bizQuota.UUID).
		SetOwnerType(bizQuota.OwnerType).
		SetOwnerName(bizQuota.OwnerName).
		SetParentID(bizQuota.ParentID).
		SetVcpus(bizQuota.Vcpus).
		SetRAM(bizQuota.RAM).
		SetUsedVcpus(bizQuota.UsedVcpus).
		SetUsedRAM(bizQuota.UsedRAM).
		SetGpu(bizQuota.Gpu).
		SetIsDeleted(bizQuota.IsDeleted).
		OnConflictColumns(quota.FieldOwnerName, quota.FieldOwnerType).
		UpdateNewValues().
		Exec(ctx)
}

func (r *quotaRepo) Detail(ctx context.Context, owner biz.Owner) (*biz.Quota, error) {
	res, err := r.data.db.Quota.Query().Where(
		quota.OwnerType(owner.OwnerType),
		quota.OwnerName(owner.OwnerName),
	).WithParent().Only(ctx)
	if err != nil {
		return nil, err
	}
	return kit.AutoCopy(new(biz.Quota), res)
}

func (r *quotaRepo) DetailByUUID(ctx context.Context, uuid uuid.UUID) (*biz.Quota, error) {
	res, err := r.data.db.Quota.Query().Where(
		quota.UUID(uuid),
	).WithParent().Only(ctx)
	if err != nil {
		return nil, err
	}
	return kit.AutoCopy(new(biz.Quota), res)
}

func (r *quotaRepo) Delete(ctx context.Context, owner biz.Owner) error {
	return r.data.db.Quota.Update().Where(
		quota.OwnerType(owner.OwnerType),
		quota.OwnerName(owner.OwnerName),
	).SetIsDeleted(true).Exec(ctx)
}

func (r *quotaRepo) Update(ctx context.Context, bizQuota *biz.Quota) error {
	return r.data.db.Quota.
		Update().
		Where(quota.UUID(bizQuota.UUID)).
		SetVcpus(bizQuota.Vcpus).
		SetRAM(bizQuota.RAM).
		SetUsedVcpus(bizQuota.UsedVcpus).
		SetUsedRAM(bizQuota.UsedRAM).
		SetGpu(bizQuota.Gpu).
		SetIsDeleted(bizQuota.IsDeleted).
		Exec(ctx)
}

func (r *quotaRepo) GetRecordByObject(ctx context.Context, objectType string, objectUUID uuid.UUID) (*biz.QuotaOccupyRecord, error) {
	res, err := r.data.db.QuotaOccupyRecord.Query().Where(quotaoccupyrecord.ObjectType(objectType), quotaoccupyrecord.ObjectUUID(objectUUID)).Only(ctx)
	if err != nil {
		return nil, err
	}
	quotaOccupyRecord := new(biz.QuotaOccupyRecord)
	if err := copier.Copy(quotaOccupyRecord, res); err != nil {
		return nil, err
	}
	return quotaOccupyRecord, nil
}

func (r *quotaRepo) UpsertRecord(ctx context.Context, quotaRecord *biz.QuotaOccupyRecord) error {
	return r.data.db.QuotaOccupyRecord.Create().
		SetUUID(quotaRecord.UUID).
		SetObjectType(quotaRecord.ObjectType).
		SetObjectUUID(quotaRecord.ObjectUUID).
		SetBasis(quotaRecord.Basis).
		SetProjectName(quotaRecord.ProjectName).
		SetQuotaID(quotaRecord.QuotaID).
		SetStatus(quotaRecord.Status).
		SetReasons(quotaRecord.Reasons).
		OnConflictColumns(quotaoccupyrecord.FieldObjectType, quotaoccupyrecord.FieldObjectUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *quotaRepo) ListByTypeAndNames(ctx context.Context, owner biz.OwnerTypeAndNames) ([]*biz.Quota, error) {
	res, err := r.data.db.Quota.Query().Where(
		quota.OwnerType(owner.OwnerType),
		quota.OwnerNameIn(owner.OwnerNames...),
	).All(ctx)
	if err != nil {
		return nil, err
	}
	quotas := make([]*biz.Quota, 0, len(res))
	for _, item := range res {
		quota, err := kit.AutoCopy(new(biz.Quota), item)
		if err != nil {
			return nil, err
		}
		quotas = append(quotas, quota)
	}
	return quotas, nil
}
