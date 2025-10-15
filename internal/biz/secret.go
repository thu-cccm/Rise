package biz

import (
	"context"
	"errors"
	"fmt"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/kit/middleware/auth"
	"nova/internal/kit/resperms"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
)

type SecretType string

const (
	SecretTypeSSH     SecretType = "ssh"
	SecretTypeAccount SecretType = "account"
	SecretTypeSWR     SecretType = "swr"
	SecretTypeTLS     SecretType = "tls"

	SecretTenant   SecretType = "tenant"
	SecretPersonal SecretType = "personal"
)

type Secret struct {
	ID          int64
	UUID        uuid.UUID
	Name        string `validate:"required,alias_name"`
	Description string
	Scope       string `validate:"required,oneof=public tenant personal"`
	//nolint:lll
	Type          SecretType `validate:"required,oneof=ssh account swr tls,map_required=ssh Data.SSH account Data.Account swr Data.SWR tls Data.TLS"`
	Data          SecretData `validate:"required"`
	Creator       string     `validate:"required"`
	WorkspaceName string     `validate:"required_if=Scope tenant"`
	Namespace     string     `validate:"required_if=Scope tenant"`
	IsEnabled     bool
	IsDeleted     bool
	CreatedAt     time.Time
	Edges         SecretEdges
}

type SecretData struct {
	SSH     *SecretDataSSH
	Account *SecretDataAccount
	SWR     *SecretDataSWR
	TLS     *SecretDataTLS
}

type SecretDataSSH struct {
	PublicKey string `validate:"required"`
}
type SecretDataAccount struct {
	Username string `validate:"required"`
	Password string `validate:"required"`
}

type SecretDataSWR struct {
	AccessKey string `validate:"required"`
	SecretKey string `validate:"required"`
	RegionID  string `validate:"required"`
}

type SecretDataJFrog struct {
	ApiKey string `validate:"required"`
}

type SecretDataTLS struct {
	// TODO
}

type SecretEdges struct {
	Instances    []*Instance
	Repositories []*Repository
}

type ListSecretParams struct {
	/* RecycleParams Required */
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
	/* RecycleParams Required */

	Name          *wrappers.StringValue
	Scope         *wrappers.StringValue `validate:"omitempty,oneof=public tenant personal"`
	Type          *wrappers.StringValue `validate:"omitempty,oneof=ssh account swr tls"`
	Creator       *wrappers.StringValue
	WorkspaceName *wrappers.StringValue
	Namespace     *wrappers.StringValue
	IsEnabled     *wrappers.BoolValue

	NamespaceList []string
}

type ChangeSecretVO struct {
	UUID        uuid.UUID `validate:"required"`
	Description string
	Data        SecretData
	IsEnabled   bool
}

type ExistSecretParams struct {
	Name          string `validate:"required,alias_name"`
	WorkspaceName string `validate:"required_if=Scope tenant"`
	Namespace     string `validate:"required_if=Scope tenant"`
}

type SecretRepo interface {
	Create(ctx context.Context, Secret *Secret) error
	Detail(ctx context.Context, uuid uuid.UUID) (*Secret, error)
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	List(ctx context.Context, param *ListSecretParams, page *kit.PageRequest) ([]*Secret, error)
	Total(ctx context.Context, param *ListSecretParams) (int, error)
	Update(ctx context.Context, Secret *Secret) error
	Delete(ctx context.Context, uuid uuid.UUID) error
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*Secret, error)
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
}

type SecretUsecase struct {
	repo        SecretRepo
	handleError *cerrors.HandleError
	log         *log.Helper
}

func NewSecretUsecase(
	logger log.Logger,
	repo SecretRepo,
) *SecretUsecase {
	return &SecretUsecase{
		repo:        repo,
		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *SecretUsecase) GenerateUUID(name, workspaceName, namespace string) uuid.UUID {
	return kit.GeneratorUUID(name, workspaceName, namespace)
}

func (r *SecretUsecase) Create(ctx context.Context, secret *Secret) (*Secret, error) {
	if err := kit.Validate(secret); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 校验Namespace
	if secret.Scope == string(SecretTenant) && secret.Type != SecretTypeSSH {
		if err := resperms.CheckUserProject(ctx, secret.Namespace); err != nil {
			return nil, r.handleError.ErrPermissionDenied(ctx, err)
		}
	}

	params := &ExistSecretParams{
		Name:          secret.Name,
		WorkspaceName: secret.WorkspaceName,
		Namespace:     secret.Namespace,
	}
	exist, err := r.Exist(ctx, params)
	if err != nil {
		return nil, err
	}
	if exist {
		return nil, r.handleError.ErrAlreadyExists(ctx, fmt.Errorf("name=%s", secret.Name))
	}
	uuid := r.GenerateUUID(secret.Name, secret.WorkspaceName, secret.Namespace)
	secret.UUID = uuid
	secret.IsEnabled = true

	if err := r.upsert(ctx, secret); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Detail(ctx, uuid)
}

func (r *SecretUsecase) Detail(ctx context.Context, uuid uuid.UUID) (*Secret, error) {
	secret, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if secret.Scope != Public {
		if err := resperms.CheckUserProject(ctx, secret.Namespace); err != nil {
			return nil, r.handleError.ErrPermissionDenied(ctx, err)
		}
	}
	return secret, nil
}

func (r *SecretUsecase) List(
	ctx context.Context,
	param *ListSecretParams,
	page *kit.PageRequest,
) ([]*Secret, error) {
	if err := kit.Validate(param); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 处理命名空间参数
	if param.Type != nil {
		if param.Type.Value != string(SecretTypeSSH) {
			if err := r.handleNamespaceParams(ctx, param); err != nil {
				return nil, err
			}
		}
	}

	return r.repo.List(ctx, param, page)
}

func (r *SecretUsecase) TotalCount(ctx context.Context, param *ListSecretParams) (int, error) {
	if err := kit.Validate(param); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}

	// 处理命名空间参数
	if param.Type != nil {
		if param.Type.Value != string(SecretTypeSSH) {
			if err := r.handleNamespaceParams(ctx, param); err != nil {
				return 0, err
			}
		}
	}

	return r.repo.Total(ctx, param)
}

func (r *SecretUsecase) Change(ctx context.Context, vo *ChangeSecretVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	secret, err := r.repo.Detail(ctx, vo.UUID)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, secret); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	secret.Description = vo.Description
	if vo.Data.SSH != nil || vo.Data.Account != nil || vo.Data.SWR != nil || vo.Data.TLS != nil {
		secret.Data = vo.Data
	}
	secret.IsEnabled = vo.IsEnabled

	if err := kit.Validate(secret); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	if err := r.upsert(ctx, secret); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return nil
}

func (r *SecretUsecase) Delete(ctx context.Context, uuid uuid.UUID) error {
	secret, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if len(secret.Edges.Repositories)+len(secret.Edges.Instances) > 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("secret is used by instances or repositories"))
	}

	// 验证操作权限
	if err := r.validateOperatePermission(ctx, secret); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	return r.repo.Delete(ctx, uuid)
}

func (r *SecretUsecase) upsert(ctx context.Context, secret *Secret) error {
	if secret.ID > 0 {
		return r.repo.Update(ctx, secret)
	}

	return r.repo.Create(ctx, secret)
}

func (r *SecretUsecase) Exist(ctx context.Context, params *ExistSecretParams) (bool, error) {
	err := kit.Validate(params)
	if err != nil {
		return false, r.handleError.ErrInvalidInput(ctx, err)
	}

	return r.repo.Exist(ctx, r.GenerateUUID(params.Name, params.WorkspaceName, params.Namespace))
}

func (r *SecretUsecase) handleNamespaceParams(
	ctx context.Context,
	params *ListSecretParams,
) error {
	// 获取用户信息
	userInfo, err := auth.GetUserInfo(ctx)
	if err != nil {
		return r.handleError.ErrInternal(ctx, fmt.Errorf("获取用户信息失败: %w", err))
	}
	// 如果未指定命名空间，使用用户所有项目
	if params.Namespace == nil {
		params.NamespaceList = append(userInfo.Projects, "")
		return nil
	}

	// 如果指定了命名空间，检查权限
	if params.Namespace.Value != "" {
		if err := resperms.CheckUserProject(ctx, params.Namespace.Value); err != nil {
			return r.handleError.ErrPermissionDenied(ctx, err)
		}
	}

	return nil
}

// 验证操作数据项的权限
func (r *SecretUsecase) validateOperatePermission(ctx context.Context, dataItem *Secret) error {
	switch dataItem.Scope {
	case Public:
		return resperms.IsAdminPermission(ctx)
	case string(SecretPersonal):
		return nil
	default:
		return resperms.CheckUserProject(ctx, dataItem.Namespace)
	}
}

/* Recycle Implementation */

func (r *SecretUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.DetailWithEdges(ctx, uuid)
	if err != nil {
		return false
	}
	if !detail.IsDeleted {
		return false
	}
	if len(detail.Edges.Instances)+len(detail.Edges.Repositories) > 0 {
		return false
	}

	return true
}

func (r *SecretUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *SecretUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.repo.RecoverBatch(ctx, uuids)
}

func (r *SecretUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListSecretParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *Secret) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */
