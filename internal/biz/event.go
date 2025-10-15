package biz

import (
	"context"
	"errors"
	"strings"
	"time"

	"nova/internal/constant"
	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/kit/resperms"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
)

type Event struct {
	UUID            string
	OwnerType       string
	OwnerUUID       string
	ObjectKind      string
	ObjectName      string
	Count           int32
	FirstTimestamp  time.Time
	LastTimestamp   time.Time
	Type            string
	Reason          string
	Message         string
	SourceComponent string
}

type ListEventParams struct {
	OwnerType  *wrappers.StringValue `validate:"required"`
	OwnerUUID  *wrappers.StringValue `validate:"required"`
	ObjectKind *wrappers.StringValue
	ObjectName *wrappers.StringValue
	Reason     *wrappers.StringValue
}

type ObjectKind struct {
	ObjectKind string `json:"object_kind"`
}

func (e *ObjectKind) ObjectKindText() string {
	switch e.ObjectKind {
	case "HorizontalPodAutoscaler":
		return "水平弹性伸缩器"
	case "Pod":
		return "容器组"
	case "CronJob":
		return "定时任务"
	default:
		return e.ObjectKind
	}
}

type ListObjectKindsParams struct {
	OwnerType *wrappers.StringValue `validate:"required"`
	OwnerUUID *wrappers.StringValue `validate:"required"`
}

type ListObjectNamesParams struct {
	OwnerType  *wrappers.StringValue `validate:"required"`
	OwnerUUID  *wrappers.StringValue `validate:"required"`
	ObjectKind *wrappers.StringValue `validate:"required"`
}

type ListReasonsParams struct {
	OwnerType  *wrappers.StringValue `validate:"required"`
	OwnerUUID  *wrappers.StringValue `validate:"required"`
	ObjectKind *wrappers.StringValue `validate:"required"`
	ObjectName *wrappers.StringValue `validate:"required"`
}

type EventRepo interface {
	Upsert(ctx context.Context, event *Event) error
	List(ctx context.Context, params *ListEventParams, page *kit.PageRequest) ([]*Event, error)
	Total(ctx context.Context, params *ListEventParams) (int, error)
	ListObjectKinds(ctx context.Context, params *ListObjectKindsParams) ([]*ObjectKind, error)
	ListObjectNames(ctx context.Context, params *ListObjectNamesParams) ([]string, error)
	ListReasons(ctx context.Context, params *ListReasonsParams) ([]string, error)
}
type EventUsecase struct {
	repo        EventRepo
	instance    InstanceRepo
	inference   InferenceRepo
	job         TrainingJobRepo
	handleError *cerrors.HandleError
}

func NewEventUsecase(
	repo EventRepo,
	instance InstanceRepo,
	inference InferenceRepo,
	job TrainingJobRepo,
	logger log.Logger,
) *EventUsecase {
	return &EventUsecase{
		repo:        repo,
		instance:    instance,
		inference:   inference,
		job:         job,
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *EventUsecase) Upsert(ctx context.Context, event *Event) error {
	if event.OwnerType == "" || event.OwnerUUID == "" {
		return errors.New("owner type or owner uuid is empty")
	}
	uuid, err := uuid.Parse(event.OwnerUUID)
	if err != nil {
		return err
	}
	switch constant.TaskType(event.OwnerType) {
	case constant.TaskTypeTrainingJob:
		if ok, _ := r.job.Exist(ctx, uuid); !ok {
			return errors.New("trainingJob not found")
		}
	case constant.TaskTypeInstance:
		if ok, _ := r.instance.Exist(ctx, uuid); !ok {
			return errors.New("instance not found")
		}
	case constant.TaskTypeInference:
		if ok, _ := r.inference.Exist(ctx, uuid); !ok {
			return errors.New("inference not found")
		}
	}
	return r.repo.Upsert(ctx, event)
}

func (r *EventUsecase) List(ctx context.Context, params *ListEventParams, page *kit.PageRequest) ([]*Event, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	params.OwnerType.Value = strings.ToLower(params.OwnerType.Value)
	if err := r.checkPermission(ctx, params.OwnerType.GetValue(), params.OwnerUUID.GetValue()); err != nil {
		return nil, err
	}
	return r.repo.List(ctx, params, page)
}

func (r *EventUsecase) Total(ctx context.Context, params *ListEventParams) (int, error) {
	if err := kit.Validate(params); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}
	params.OwnerType.Value = strings.ToLower(params.OwnerType.Value)
	if err := r.checkPermission(ctx, params.OwnerType.GetValue(), params.OwnerUUID.GetValue()); err != nil {
		return 0, err
	}
	return r.repo.Total(ctx, params)
}

func (r *EventUsecase) ListObjectKinds(ctx context.Context, params *ListObjectKindsParams) ([]*ObjectKind, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	params.OwnerType.Value = strings.ToLower(params.OwnerType.Value)
	if err := r.checkPermission(ctx, params.OwnerType.GetValue(), params.OwnerUUID.GetValue()); err != nil {
		return nil, err
	}
	return r.repo.ListObjectKinds(ctx, params)
}

func (r *EventUsecase) ListObjectNames(ctx context.Context, params *ListObjectNamesParams) ([]string, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	params.OwnerType.Value = strings.ToLower(params.OwnerType.Value)
	if err := r.checkPermission(ctx, params.OwnerType.GetValue(), params.OwnerUUID.GetValue()); err != nil {
		return nil, err
	}
	return r.repo.ListObjectNames(ctx, params)
}

func (r *EventUsecase) ListReasons(ctx context.Context, params *ListReasonsParams) ([]string, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	params.OwnerType.Value = strings.ToLower(params.OwnerType.Value)
	if err := r.checkPermission(ctx, params.OwnerType.GetValue(), params.OwnerUUID.GetValue()); err != nil {
		return nil, err
	}
	return r.repo.ListReasons(ctx, params)
}

func (r *EventUsecase) checkPermission(ctx context.Context, ownerType string, ownerUUID string) error {
	if ownerType == "" || ownerUUID == "" {
		return errors.New("owner type or owner uuid is empty")
	}
	projectName := ""
	switch strings.ToLower(ownerType) {
	case string(constant.TaskTypeInference):
		if inference, err := r.inference.Detail(ctx, uuid.MustParse(ownerUUID)); err != nil {
			return r.handleError.ErrNotFound(ctx, errors.New("owner not found"))
		} else {
			projectName = inference.Namespace
		}
	case string(constant.TaskTypeTrainingJob):
		if trainingJob, err := r.job.Detail(ctx, uuid.MustParse(ownerUUID)); err != nil {
			return r.handleError.ErrNotFound(ctx, errors.New("owner not found"))
		} else {
			projectName = trainingJob.Namespace
		}
	case string(constant.TaskTypeInstance):
		if instance, err := r.instance.Detail(ctx, uuid.MustParse(ownerUUID)); err != nil {
			return r.handleError.ErrNotFound(ctx, errors.New("owner not found"))
		} else {
			projectName = instance.Namespace
		}
	default:
		return errors.New("invalid owner type")
	}

	if err := resperms.CheckUserProject(ctx, projectName); err != nil {
		return r.handleError.ErrPermissionDenied(ctx, err)
	}
	return nil
}
