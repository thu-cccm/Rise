package biz

import (
	"context"
	"errors"
	"fmt"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
)

const (
	PublicImage = "public"
	TenantImage = "tenant"
)

const (
	OSArchAMD64 string = "amd64"
	OSArchARM64 string = "arm64"
)

type ListImageParams struct {
	/* RecycleParams Required */
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
	/* RecycleParams Required */

	Name          *wrappers.StringValue
	Namespace     *wrappers.StringValue
	WorkspaceName *wrappers.StringValue
	Creator       *wrappers.StringValue
	Type          *wrappers.StringValue
	IsEnabled     *wrappers.BoolValue
	Arch          *wrappers.StringValue
	TrainEnabled  *wrappers.BoolValue
}

type Image struct {
	ID            int64
	Name          string `validate:"required"`
	UUID          uuid.UUID
	Category      string `validate:"required"`
	RegistryID    int64  `validate:"required,gt=0"`
	RepositoryID  int64  `validate:"required,gt=0"`
	Artifact      string `validate:"required,image"`
	Type          string `validate:"required,oneof=public tenant"`
	Arch          []string
	TrainEnabled  bool
	Size          int64
	Detail        string
	Creator       string `validate:"required"`
	WorkspaceName string `validate:"required_if=Type tenant"`
	Namespace     string `validate:"required_if=Type tenant"`
	IsSynced      bool
	IsDeleted     bool
	IsEnabled     bool

	LabelIDs   []int64
	LabelUUIDs []string `validate:"dive,required,uuid"`

	CreatedAt time.Time
	SyncedAt  time.Time

	Edges ImageEdges
}

type ImageEdges struct {
	Instances         []*Instance
	TrainingJobs      []*TrainingJob
	Registry          *Registry
	Repository        *Repository
	Labels            []*Label
	InferenceVersions []*InferenceVersion
}

type ImageVO struct {
	UUID          uuid.UUID `validate:"required"`
	Namespace     string
	WorkspaceName string
}

type ChangeImageVO struct {
	UUID         uuid.UUID `validate:"required"`
	Arch         []string
	IsEnabled    bool
	TrainEnabled bool
	LabelUUIDs   []string `validate:"dive,required,uuid"`
}

type ChangeImageNameVO struct {
	UUID uuid.UUID `validate:"required"`
	Name string    `validate:"required"`
}

type ChangeImageArchVO struct {
	UUID uuid.UUID `validate:"required"`
	Arch []string
}
type ImageRepo interface {
	Create(ctx context.Context, image *Image) (*Image, error)
	Update(ctx context.Context, image *Image) error
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Detail(ctx context.Context, uuid uuid.UUID) (*Image, error)
	List(ctx context.Context, params *ListImageParams, page *kit.PageRequest) ([]*Image, error)
	Total(ctx context.Context, params *ListImageParams) (int, error)
	Delete(ctx context.Context, uuid uuid.UUID) error
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*Image, error)
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error

	ChangeName(ctx context.Context, uuid uuid.UUID, name string) error
	ChangeArch(ctx context.Context, uuid uuid.UUID, arch []string) error
	UpdateDetail(ctx context.Context, uuid uuid.UUID, info ImageInfo) error
}

type ImageUsecase struct {
	repo        ImageRepo
	rpc         rpc.IRpcClient
	label       *LabelUsecase
	ociFactory  OCIFactory
	handleError *cerrors.HandleError
	log         *log.Helper
}

func (r *ImageUsecase) GenerateUUID(image *Image) uuid.UUID {
	return kit.GeneratorUUID(image.Artifact, fmt.Sprint(image.RepositoryID))
}

func NewImageUsecase(
	repo ImageRepo,
	label *LabelUsecase,
	ociFactory OCIFactory,
	rpc rpc.IRpcClient,
	logger log.Logger,
) *ImageUsecase {
	return &ImageUsecase{
		repo:        repo,
		label:       label,
		ociFactory:  ociFactory,
		rpc:         rpc,
		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *ImageUsecase) CreateImage(ctx context.Context, image *Image) (*Image, error) {
	if err := kit.Validate(image); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	image.UUID = r.GenerateUUID(image)
	image.IsSynced = false
	image.IsDeleted = false
	image.IsEnabled = true

	var err error
	image.LabelIDs, err = r.label.ListIDsByUUIDs(ctx, image.LabelUUIDs)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	exist, err := r.repo.Exist(ctx, image.UUID)
	if err != nil {
		return nil, err
	}
	if exist {
		return nil, r.handleError.ErrAlreadyExists(ctx, fmt.Errorf("name=%s", image.Name))
	}

	return r.repo.Create(ctx, image)
}

func (r *ImageUsecase) Detail(ctx context.Context, uuid uuid.UUID) (*Image, error) {
	return r.repo.Detail(ctx, uuid)
}

func (r *ImageUsecase) ChangeImageName(ctx context.Context, vo ChangeImageNameVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	if err := r.mustExist(ctx, vo.UUID); err != nil {
		return err
	}

	return r.repo.ChangeName(ctx, vo.UUID, vo.Name)
}

func (r *ImageUsecase) ChangeImageArch(ctx context.Context, vo ChangeImageArchVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	if err := r.mustExist(ctx, vo.UUID); err != nil {
		return err
	}

	return r.repo.ChangeArch(ctx, vo.UUID, vo.Arch)
}

func (r *ImageUsecase) ChangeImage(ctx context.Context, vo ChangeImageVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	image, err := r.repo.Detail(ctx, vo.UUID)
	if err != nil {
		return err
	}
	image.Arch = vo.Arch
	image.TrainEnabled = vo.TrainEnabled
	image.IsEnabled = vo.IsEnabled

	image.LabelIDs, err = r.label.ListIDsByUUIDs(ctx, vo.LabelUUIDs)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Update(ctx, image)
}

func (r *ImageUsecase) Delete(ctx context.Context, uuid uuid.UUID) error {
	image, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if len(image.Edges.Instances)+len(image.Edges.TrainingJobs) > 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("image is used by instances or training jobs"))
	}

	return r.repo.Delete(ctx, uuid)
}

func (r *ImageUsecase) SyncImageDetail(ctx context.Context, uuid uuid.UUID) error {
	img, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}
	oci, err := r.ociFactory.GetOCI(img.Edges.Registry.Type)
	if err != nil {
		return err
	}
	info, err := oci.GetImageDetail(
		ctx, img, img.Edges.Repository, img.Edges.Registry, img.Edges.Repository.Edges.Secret,
	)
	if err != nil {
		if err == ErrImageNotFound {
			if errDelete := r.repo.Delete(ctx, uuid); errDelete != nil {
				return r.handleError.ErrInternal(ctx, errDelete)
			}
		}
		return err
	}

	return r.repo.UpdateDetail(ctx, uuid, info)
}

func (r *ImageUsecase) Exist(ctx context.Context, uuid uuid.UUID) (bool, error) {
	return r.repo.Exist(ctx, uuid)
}

func (r *ImageUsecase) mustExist(ctx context.Context, uuid uuid.UUID) error {
	exist, err := r.repo.Exist(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if !exist {
		return r.handleError.ErrNotFound(ctx, nil)
	}
	return nil
}

func (r *ImageUsecase) Enabled(ctx context.Context, uuid uuid.UUID) error {
	image, err := r.repo.Detail(ctx, uuid)
	if err != nil || image.IsEnabled {
		return err
	}
	image.IsEnabled = true

	return r.repo.Update(ctx, image)
}

func (r *ImageUsecase) Disabled(ctx context.Context, uuid uuid.UUID) error {
	image, err := r.repo.Detail(ctx, uuid)
	if err != nil || !image.IsEnabled {
		return err
	}
	image.IsEnabled = false
	return r.repo.Update(ctx, image)
}

// TODO DELETE BEGIN

func (r *ImageUsecase) ChangeTenantImageName(ctx context.Context, vo *ImageVO, name string) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	if err := r.mustMatchNamespace(ctx, vo); err != nil {
		return err
	}

	return r.repo.ChangeName(ctx, vo.UUID, name)
}

func (r *ImageUsecase) ChangeTenantImageArch(ctx context.Context, uuid uuid.UUID, arch []string) error {
	if _, err := r.mustTenantDetail(ctx, uuid); err != nil {
		return err
	}

	return r.repo.ChangeArch(ctx, uuid, arch)
}

func (r *ImageUsecase) DeleteTenantImage(ctx context.Context, vo *ImageVO) error {
	if err := r.mustMatchNamespace(ctx, vo); err != nil {
		return err
	}

	return r.repo.Delete(ctx, vo.UUID)
}

func (r *ImageUsecase) DeletePublicImage(ctx context.Context, uuid uuid.UUID) error {
	img, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}
	if img.Type != PublicImage {
		return r.handleError.ErrPermissionDenied(ctx, nil)
	}

	return r.repo.Delete(ctx, uuid)
}

func (r *ImageUsecase) mustMatchNamespace(ctx context.Context, vo *ImageVO) error {
	if vo.UUID == uuid.Nil {
		return r.handleError.ErrInvalidInput(ctx, nil)
	}
	img, err := r.repo.Detail(ctx, vo.UUID)
	if err != nil {
		return err
	}
	if img.Namespace != vo.Namespace || img.WorkspaceName != vo.WorkspaceName || img.Type != TenantImage {
		return r.handleError.ErrPermissionDenied(ctx, nil)
	}

	return nil
}

func (r *ImageUsecase) SyncTenantImageDetail(ctx context.Context, uuid uuid.UUID) error {
	img, err := r.mustTenantDetail(ctx, uuid)
	if err != nil {
		return err
	}
	oci, err := r.ociFactory.GetOCI(img.Edges.Registry.Type)
	if err != nil {
		return err
	}
	info, err := oci.GetImageDetail(
		ctx, img, img.Edges.Repository, img.Edges.Registry, img.Edges.Repository.Edges.Secret,
	)
	if err != nil {
		if err == ErrImageNotFound {
			if errDelete := r.repo.Delete(ctx, uuid); errDelete != nil {
				return r.handleError.ErrInternal(ctx, errDelete)
			}
		}
		return err
	}

	return r.repo.UpdateDetail(ctx, uuid, info)
}

func (r *ImageUsecase) mustTenantDetail(ctx context.Context, uuid uuid.UUID) (*Image, error) {
	if err := r.mustExist(ctx, uuid); err != nil {
		return nil, err
	}
	img, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, err
	}
	if img.Type != TenantImage {
		return nil, r.handleError.ErrPermissionDenied(ctx, nil)
	}
	return img, nil
}

func (r *ImageUsecase) TenantEnabled(ctx context.Context, uuid uuid.UUID) error {
	image, err := r.repo.Detail(ctx, uuid)
	if err != nil || image.IsEnabled {
		return err
	}
	if image.Type != TenantImage {
		return r.handleError.ErrPermissionDenied(ctx, nil)
	}
	image.IsEnabled = true

	return r.repo.Update(ctx, image)
}

func (r *ImageUsecase) TenantDisabled(ctx context.Context, uuid uuid.UUID) error {
	image, err := r.repo.Detail(ctx, uuid)
	if err != nil || !image.IsEnabled {
		return err
	}
	if image.Type != TenantImage {
		return r.handleError.ErrPermissionDenied(ctx, nil)
	}
	image.IsEnabled = false

	return r.repo.Update(ctx, image)
}

// TODO DELETE END

/* Recycle Implementation */
func (r *ImageUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.DetailWithEdges(ctx, uuid)
	if err != nil {
		return false
	}
	if !detail.IsDeleted {
		return false
	}
	if len(detail.Edges.Instances)+len(detail.Edges.TrainingJobs) > 0 {
		return false
	}

	return true
}

func (r *ImageUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *ImageUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.repo.RecoverBatch(ctx, uuids)
}

func (r *ImageUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListImageParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *Image) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */
