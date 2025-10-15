package biz

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
)

type Recycler interface {
	Cleanable(ctx context.Context, uuid uuid.UUID) bool
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
	SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error)
}

type RecycleUsecase struct {
	recyclers []*RecycleTemplate

	handleError    *cerrors.HandleError
	auditLogSender rpc.IAuditLogSender
}

func NewRecycleUsecase(
	logger log.Logger,
	instance *InstanceUsecase,
	trainingJob *TrainingJobUsecase,
	inference *InferenceUsecase,
	auditLogSender rpc.IAuditLogSender,
) *RecycleUsecase {
	return &RecycleUsecase{
		recyclers: []*RecycleTemplate{
			NewRecycleTemplate(instance, "instance", logger),
			NewRecycleTemplate(trainingJob, "trainingJob", logger),
			NewRecycleTemplate(inference, "inference", logger),
		},
		handleError:    cerrors.NewHandleError(logger),
		auditLogSender: auditLogSender,
	}
}

type RecycleBaseVO struct {
	ResourceType string      `validate:"required"`
	UUIDs        []uuid.UUID `validate:"gt=0,dive,required"`
}

func (r *RecycleUsecase) Recover(ctx context.Context, vo RecycleBaseVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	executor, err := r.switchResourceType(vo.ResourceType)
	if err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	return executor.RecoverBatch(ctx, vo.UUIDs)
}

func (r *RecycleUsecase) Cleanup(ctx context.Context, vo RecycleBaseVO) error {
	if err := kit.Validate(vo); err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	executor, err := r.switchResourceType(vo.ResourceType)
	if err != nil {
		return r.handleError.ErrInvalidInput(ctx, err)
	}
	return executor.CleanupByRecycleParams(ctx, RecycleParams{
		UUIDs:     vo.UUIDs,
		IsDeleted: true,
	})
}

func (r *RecycleUsecase) switchResourceType(resourceType string) (*RecycleTemplate, error) {
	for _, recycleTemplate := range r.recyclers {
		if strings.EqualFold(recycleTemplate.name, resourceType) {
			return recycleTemplate, nil
		}
	}
	return nil, errors.New("unsupported resource type")
}

func (r *RecycleUsecase) RecycleResourcesByTime(ctx context.Context, duration time.Duration) (err error) {
	// 审计日志
	defer func() {
		var (
			operatorItem   = "清理回收站"
			operatorModule = "nova"
			operatorDetail = `{}`
		)
		if err != nil {
			logErr := r.auditLogSender.SendAuditLog(ctx, operatorItem, operatorModule, operatorDetail, false)
			if logErr != nil {
				r.handleError.ErrInternal(ctx, logErr)
			}
			return
		}
		logErr := r.auditLogSender.SendAuditLog(ctx, operatorItem, operatorModule, operatorDetail, true)
		if logErr != nil {
			r.handleError.ErrInternal(ctx, logErr)
		}
	}()

	if duration >= 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("duration should be negative"))
	}

	recyclers := r.recyclers
	if len(recyclers) == 0 {
		return nil
	}

	var wg sync.WaitGroup
	errChan := make(chan error, len(recyclers))

	updatedBefore := time.Now().Add(duration)
	for _, recycler := range recyclers {
		wg.Add(1)
		go func(r *RecycleTemplate) {
			defer wg.Done()
			if err := r.CleanupByRecycleParams(ctx, RecycleParams{
				UpdatedBefore: &updatedBefore,
				IsDeleted:     true,
			}); err != nil {
				errChan <- err
			}
		}(recycler)
	}

	wg.Wait()
	close(errChan)

	if len(errChan) > 0 {
		errs := make([]error, 0, len(errChan))
		for err := range errChan {
			errs = append(errs, err)
		}
		return r.handleError.ErrInternal(ctx, errors.Join(errs...))
	}
	return nil
}

type RecycleParams struct {
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
}

type RecycleTemplate struct {
	Recycler

	name       string
	maxWorkers int
	log        *log.Helper
	handlError *cerrors.HandleError
}

func NewRecycleTemplate(recycler Recycler, name string, logger log.Logger) *RecycleTemplate {
	return &RecycleTemplate{
		Recycler:   recycler,
		name:       name,
		maxWorkers: 5,
		log:        log.NewHelper(logger),
		handlError: cerrors.NewHandleError(logger),
	}
}

func (t *RecycleTemplate) CleanupByRecycleParams(ctx context.Context, params RecycleParams) error {
	list, err := t.SearchByRecycleParams(ctx, params)
	if err != nil {
		return err
	}

	t.log.WithContext(ctx).Infof("Cleaning up %d %s", len(list), t.name)
	if len(list) == 0 {
		return nil
	}

	wg := sync.WaitGroup{}
	sem := make(chan struct{}, t.maxWorkers)
	errChan := make(chan error, len(list))

	for _, uuidi := range list {
		if !t.Cleanable(ctx, uuidi) {
			t.log.WithContext(ctx).Errorf("%s %s is not cleanable", t.name, uuidi)
			continue
		}

		wg.Add(1)
		sem <- struct{}{}

		go func(uuidg uuid.UUID) {
			defer wg.Done()
			defer func() { <-sem }()

			err := t.Cleanup(ctx, uuidg)
			if err != nil {
				t.log.WithContext(ctx).Errorf("Failed to cleanup %s %s: %v", t.name, uuidg, err)
				errChan <- err
			} else {
				t.log.WithContext(ctx).Infof("Successfully cleaned up %s %s", t.name, uuidg)
			}
		}(uuidi)
	}

	wg.Wait()
	close(errChan)

	if len(errChan) > 0 {
		errs := make([]error, 0, len(errChan))
		for err := range errChan {
			errs = append(errs, err)
		}
		return t.handlError.ErrInternal(ctx, errors.Join(errs...))
	}

	return nil
}
