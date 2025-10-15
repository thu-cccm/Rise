package data

import (
	"context"

	"nova/internal/biz"
	"nova/internal/data/ent/setting"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
)

type settingRepo struct {
	data *Data
	log  *log.Helper
}

func NewSettingRepo(data *Data, logger log.Logger) biz.SettingRepo {
	return &settingRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *settingRepo) Create(ctx context.Context, bizSetting *biz.Setting) (*biz.Setting, error) {
	err := r.data.db.Setting.
		Create().
		SetUUID(bizSetting.UUID).
		SetOwnerType(bizSetting.OwnerType).
		SetOwnerName(bizSetting.OwnerName).
		SetKey(bizSetting.Key).
		SetValue(bizSetting.Value).
		SetIsDeleted(bizSetting.IsDeleted).
		OnConflictColumns(setting.FieldOwnerType, setting.FieldOwnerName, setting.FieldKey).
		UpdateNewValues().
		Exec(ctx)
	if err != nil {
		return nil, err
	}
	return r.DetailByUUID(ctx, bizSetting.UUID)
}

func (r *settingRepo) Update(ctx context.Context, bizSetting *biz.Setting) error {
	return r.data.db.Setting.
		Update().
		Where(setting.UUID(bizSetting.UUID)).
		SetValue(bizSetting.Value).
		SetIsDeleted(bizSetting.IsDeleted).
		Exec(ctx)
}

func (r *settingRepo) DetailByOwnerKey(ctx context.Context, owner biz.Owner, key string) (*biz.Setting, error) {
	res, err := r.data.db.Setting.Query().Where(
		setting.OwnerType(owner.OwnerType),
		setting.OwnerName(owner.OwnerName),
		setting.Key(key),
	).Only(ctx)
	if err != nil {
		return nil, err
	}
	return kit.AutoCopy(new(biz.Setting), res)
}

func (r *settingRepo) DetailByUUID(ctx context.Context, uuid uuid.UUID) (*biz.Setting, error) {
	res, err := r.data.db.Setting.Query().Where(
		setting.UUID(uuid),
	).Only(ctx)
	if err != nil {
		return nil, err
	}
	return kit.AutoCopy(new(biz.Setting), res)
}

func (r *settingRepo) List(ctx context.Context, owner biz.Owner) ([]*biz.Setting, error) {
	res, err := r.data.db.Setting.Query().Where(
		setting.OwnerType(owner.OwnerType),
		setting.OwnerName(owner.OwnerName),
		setting.IsDeleted(false),
	).All(ctx)
	if err != nil {
		return nil, err
	}

	configs := make([]*biz.Setting, 0, len(res))
	for _, item := range res {
		config, err := kit.AutoCopy(new(biz.Setting), item)
		if err != nil {
			return nil, err
		}
		configs = append(configs, config)
	}
	return configs, nil
}

func (r *settingRepo) Delete(ctx context.Context, uuid uuid.UUID) error {
	return r.data.db.Setting.Update().Where(
		setting.UUID(uuid),
	).SetIsDeleted(true).Exec(ctx)
}
