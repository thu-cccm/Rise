package biz

import (
	"context"
	"fmt"
	"os"
	"time"

	"nova/internal/biz/manager"
	"nova/internal/kit"
	"nova/internal/kit/cerrors"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"volcano.sh/apis/pkg/apis/scheduling/v1beta1"
)

type VolcanoQueue struct {
	ID          int64
	UUID        uuid.UUID
	Name        string `validate:"required,k8s_name_strict"`
	AliasName   string `validate:"required,alias_name"`
	Reclaimable bool
	Weight      int32 `validate:"gte=0"`
	Status      VolcanoQueueStatus
	Creator     string `validate:"required"`
	IsDeleted   bool

	CreatedAt time.Time
	UpdatedAt time.Time
	SyncedAt  time.Time

	Edges VolcanoQueueEdges
}

type VolcanoQueueEdges struct {
	VolcanoQueueWorkspaces []*VolcanoQueueWorkspace
	TrainingJobs           []*TrainingJob
}

type VolcanoQueueStatus = v1beta1.QueueStatus

type VolcanoQueueChangeVO struct {
	UUID           uuid.UUID `validate:"required"`
	AliasName      string    `validate:"required,alias_name"`
	Reclaimable    bool
	Weight         int32 `validate:"gte=0"`
	WorkspaceNames []string
}

type ListVolcanoQueueParams struct {
	/* RecycleParams Required */
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
	/* RecycleParams Required */

	WorkspaceName *wrappers.StringValue
	Name          *wrappers.StringValue
}

type ExistVolcanoQueueParams struct {
	Name string `validate:"required"`
}

type VolcanoQueueRepo interface {
	Create(ctx context.Context, bizVolcanoQueue *VolcanoQueue, workspaceNames []string) error
	Update(ctx context.Context, bizVolcanoQueue *VolcanoQueue, workspaceNames []string) error
	SyncStatus(ctx context.Context, queues *v1beta1.QueueList) error
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Detail(ctx context.Context, uuid uuid.UUID) (*VolcanoQueue, error)
	DetailByName(ctx context.Context, name string) (*VolcanoQueue, error)
	List(ctx context.Context, params *ListVolcanoQueueParams, page *kit.PageRequest) ([]*VolcanoQueue, error)
	Total(ctx context.Context, params *ListVolcanoQueueParams) (int, error)
	Delete(ctx context.Context, uuid uuid.UUID) error
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	DetailWithEdges(ctx context.Context, uuid uuid.UUID) (*VolcanoQueue, error)
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
}

type VolcanoQueueUsecase struct {
	repo           VolcanoQueueRepo
	handleError    *cerrors.HandleError
	volcanoManager manager.VolcanoManagerInterface
	log            *log.Helper
}

func NewVolcanoQueueUsecase(
	repo VolcanoQueueRepo,
	logger log.Logger,
	volcanoManager manager.VolcanoManagerInterface,
) *VolcanoQueueUsecase {
	return &VolcanoQueueUsecase{
		repo:           repo,
		log:            kit.LogHelper(logger),
		handleError:    cerrors.NewHandleError(logger),
		volcanoManager: volcanoManager,
	}
}

func (r *VolcanoQueueUsecase) GenerateUUID(name string) uuid.UUID {
	return kit.GeneratorUUID(name)
}

func (r *VolcanoQueueUsecase) Create(
	ctx context.Context,
	volcanoQueue *VolcanoQueue,
	workspaceNames []string,
) (*VolcanoQueue, error) {
	if err := kit.Validate(volcanoQueue); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	exist, err := r.Exist(ctx, &ExistVolcanoQueueParams{Name: volcanoQueue.Name})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if exist {
		return nil, r.handleError.ErrAlreadyExists(ctx, fmt.Errorf("name=%s", volcanoQueue.Name))
	}

	uuid := r.GenerateUUID(volcanoQueue.Name)
	volcanoQueue.UUID = uuid
	volcanoQueue.IsDeleted = false

	queue := r.buildVolcanoQueueValues(volcanoQueue)
	err = r.volcanoManager.ApplyQueue(ctx, queue)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if err := r.upsert(ctx, volcanoQueue, workspaceNames); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Detail(ctx, uuid)
}

func (r *VolcanoQueueUsecase) Change(ctx context.Context, changeVO VolcanoQueueChangeVO) error {
	if err := kit.Validate(changeVO); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}

	volcanoQueue, err := r.repo.Detail(ctx, changeVO.UUID)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	if err := copier.Copy(&volcanoQueue, &changeVO); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	queue := r.buildVolcanoQueueValues(volcanoQueue)
	err = r.volcanoManager.ApplyQueue(ctx, queue)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if err := r.upsert(ctx, volcanoQueue, changeVO.WorkspaceNames); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return nil
}

func (r *VolcanoQueueUsecase) Detail(ctx context.Context, uuid uuid.UUID) (*VolcanoQueue, error) {
	return r.repo.Detail(ctx, uuid)
}

func (r *VolcanoQueueUsecase) List(
	ctx context.Context,
	params *ListVolcanoQueueParams,
	page *kit.PageRequest,
) ([]*VolcanoQueue, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.List(ctx, params, page)
}

func (r *VolcanoQueueUsecase) Total(ctx context.Context, params *ListVolcanoQueueParams) (int, error) {
	if err := kit.Validate(params); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Total(ctx, params)
}

func (r *VolcanoQueueUsecase) SyncAllStatus(ctx context.Context) error {
	queues, err := r.volcanoManager.ListQueues(ctx)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.SyncStatus(ctx, queues)
}

func (r *VolcanoQueueUsecase) SyncStatus(ctx context.Context, uuid uuid.UUID) error {
	return r.sync(ctx, uuid)
}

func (r *VolcanoQueueUsecase) Delete(ctx context.Context, uuid uuid.UUID) error {
	exist, err := r.repo.Exist(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if !exist {
		return r.handleError.ErrNotFound(ctx, nil)
	}
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	err = r.volcanoManager.DeleteQueue(ctx, detail.Name)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Delete(ctx, uuid)
}

func (r *VolcanoQueueUsecase) upsert(
	ctx context.Context,
	volcanoQueue *VolcanoQueue,
	workspaceNames []string,
) error {
	if volcanoQueue.ID > 0 {
		return r.repo.Update(ctx, volcanoQueue, workspaceNames)
	}

	return r.repo.Create(ctx, volcanoQueue, workspaceNames)
}

func (r *VolcanoQueueUsecase) sync(ctx context.Context, uuid uuid.UUID) error {
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return err
	}

	queue, err := r.volcanoManager.GetQueue(ctx, detail.Name)
	if err != nil {
		return err
	}

	detail.Status = queue.Status
	detail.SyncedAt = time.Now()

	workspaceNames := make([]string, len(detail.Edges.VolcanoQueueWorkspaces))
	for i, volcanoQueueWorkspace := range detail.Edges.VolcanoQueueWorkspaces {
		workspaceNames[i] = volcanoQueueWorkspace.WorkspaceName
	}

	return r.upsert(ctx, detail, workspaceNames)
}

func (r *VolcanoQueueUsecase) buildVolcanoQueueValues(volcanoQueue *VolcanoQueue) *v1beta1.Queue {
	namespace := os.Getenv("NAMESPACE")
	queue := &v1beta1.Queue{
		ObjectMeta: v1.ObjectMeta{
			Name:      volcanoQueue.Name,
			Namespace: namespace,
		},
		Spec: v1beta1.QueueSpec{
			Weight:      volcanoQueue.Weight,
			Reclaimable: &volcanoQueue.Reclaimable,
		},
	}
	return queue
}

func (r *VolcanoQueueUsecase) Exist(ctx context.Context, params *ExistVolcanoQueueParams) (bool, error) {
	if err := kit.Validate(params); err != nil {
		return false, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Exist(ctx, r.GenerateUUID(params.Name))
}

/* Recycle Implementation */
func (r *VolcanoQueueUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.DetailWithEdges(ctx, uuid)
	if err != nil {
		return false
	}
	if !detail.IsDeleted {
		return false
	}
	if len(detail.Edges.TrainingJobs) > 0 || len(detail.Edges.VolcanoQueueWorkspaces) > 0 {
		return false
	}

	return true
}

func (r *VolcanoQueueUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *VolcanoQueueUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.repo.RecoverBatch(ctx, uuids)
}

func (r *VolcanoQueueUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListVolcanoQueueParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *VolcanoQueue) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */
