package data

import (
	"context"
	"errors"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/datastorage"
	"nova/internal/data/ent/secret"
	"nova/internal/data/ent/sftpuser"
	"nova/internal/kit"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
)

type sftpUserRepo struct {
	data *Data
	log  *log.Helper
}

func NewSftpUserRepo(data *Data, logger log.Logger) biz.SftpUserRepo {
	return &sftpUserRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *sftpUserRepo) Create(ctx context.Context, bizSftpUser *biz.SftpUser) error {
	return r.data.db.SftpUser.
		Create().
		SetUUID(bizSftpUser.UUID).
		SetUsername(bizSftpUser.Username).
		SetPassword(bizSftpUser.Password).
		SetIsDeleted(bizSftpUser.IsDeleted).
		AddDataStorageIDs(bizSftpUser.DataStorageIDs...).
		AddSecretIDs(bizSftpUser.SecretIDs...).
		OnConflictColumns(sftpuser.FieldUUID).
		UpdateNewValues().
		Exec(ctx)
}

func (r *sftpUserRepo) Update(ctx context.Context, bizSftpUser *biz.SftpUser) error {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	upd := tx.SftpUser.
		Update().
		Where(sftpuser.UUID(bizSftpUser.UUID)).
		SetUsername(bizSftpUser.Username).
		SetPassword(bizSftpUser.Password).
		SetIsDeleted(bizSftpUser.IsDeleted)
	if err = upd.Exec(ctx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	if err = upd.ClearDataStorages().ClearSecrets().Exec(ctx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	if err = upd.AddDataStorageIDs(bizSftpUser.DataStorageIDs...).AddSecretIDs(bizSftpUser.SecretIDs...).Exec(ctx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

func (r *sftpUserRepo) Detail(ctx context.Context, uuid uuid.UUID) (*biz.SftpUser, error) {
	sftp, err := r.data.db.SftpUser.
		Query().
		Where(sftpuser.UUID(uuid)).
		WithDataStorages(func(dsq *ent.DataStorageQuery) {
			dsq.Where(datastorage.IsDeleted(false))
		}).
		WithSecrets(func(sq *ent.SecretQuery) {
			sq.Where(secret.IsDeleted(false))
		}).
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return kit.AutoCopy(new(biz.SftpUser), sftp)
}

func (r *sftpUserRepo) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.data.db.SftpUser.
		Query().
		Where(sftpuser.UUID(uuid), sftpuser.IsDeleted(false)).
		Exist(ctx)
}
