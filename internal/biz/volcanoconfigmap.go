package biz

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"nova/internal/biz/manager"
	"nova/internal/kit"
	"nova/internal/kit/cerrors"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"gopkg.in/yaml.v3"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

type VolcanoConfigmap struct {
	ID           int64
	UUID         uuid.UUID
	Name         string `validate:"required"`
	Namespace    string `validate:"required"`
	ConfigKey    string
	Actions      string
	Tiers        []VolcanoConfigmapTier
	Version      string
	TemplateID   int64
	TemplateUUID uuid.UUID `validate:"required"`
	IsEnabled    bool
	IsDeleted    bool

	CreatedAt time.Time
	UpdatedAt time.Time
}

type VolcanoConfigmapTier struct {
	Plugins []VolcanoConfigmapTierPlugin `json:"plugins"`
}

// According to https://github.com/volcano-sh/volcano/blob/master/pkg/scheduler/conf/scheduler_conf.go#L47
type VolcanoConfigmapTierPlugin struct {
	Name                string                 `json:"name"`
	EnableJobOrder      *bool                  `json:"enableJobOrder,omitempty" yaml:"enableJobOrder,omitempty"`
	EnableHierarchy     *bool                  `json:"enableHierarchy,omitempty" yaml:"enableHierarchy,omitempty"`
	EnableJobReady      *bool                  `json:"enableJobReady,omitempty" yaml:"enableJobReady,omitempty"`
	EnableJobPipelined  *bool                  `json:"enableJobPipelined,omitempty" yaml:"enableJobPipelined,omitempty"`
	EnableTaskOrder     *bool                  `json:"enableTaskOrder,omitempty" yaml:"enableTaskOrder,omitempty"`
	EnablePreemptable   *bool                  `json:"enablePreemptable,omitempty" yaml:"enablePreemptable,omitempty"`
	EnableReclaimable   *bool                  `json:"enableReclaimable,omitempty" yaml:"enableReclaimable,omitempty"`
	EnablePreemptive    *bool                  `json:"enablePreemptive,omitempty" yaml:"enablePreemptive,omitempty"`
	EnableQueueOrder    *bool                  `json:"enableQueueOrder,omitempty" yaml:"enableQueueOrder,omitempty"`
	EnabledClusterOrder *bool                  `json:"EnabledClusterOrder,omitempty" yaml:"EnabledClusterOrder,omitempty"`
	EnablePredicate     *bool                  `json:"enablePredicate,omitempty" yaml:"enablePredicate,omitempty"`
	EnableBestNode      *bool                  `json:"enableBestNode,omitempty" yaml:"enableBestNode,omitempty"`
	EnableNodeOrder     *bool                  `json:"enableNodeOrder,omitempty" yaml:"enableNodeOrder,omitempty"`
	EnableTargetJob     *bool                  `json:"enableTargetJob,omitempty" yaml:"enableTargetJob,omitempty"`
	EnableReservedNodes *bool                  `json:"enableReservedNodes,omitempty" yaml:"enableReservedNodes,omitempty"`
	EnableJobEnqueued   *bool                  `json:"enableJobEnqueued,omitempty" yaml:"enableJobEnqueued,omitempty"`
	EnabledVictim       *bool                  `json:"enabledVictim,omitempty" yaml:"enabledVictim,omitempty"`
	EnableJobStarving   *bool                  `json:"enableJobStarving,omitempty" yaml:"enableJobStarving,omitempty"`
	EnabledOverused     *bool                  `json:"enabledOverused,omitempty" yaml:"enabledOverused,omitempty"`
	EnabledAllocatable  *bool                  `json:"enabledAllocatable,omitempty" yaml:"enabledAllocatable,omitempty"`
	Arguments           map[string]interface{} `json:"arguments,omitempty" yaml:"arguments,omitempty"`
}

type ListVolcanoConfigmapParams struct {
	/* RecycleParams Required */
	UUIDs         []uuid.UUID
	IsDeleted     bool
	UpdatedBefore *time.Time
	/* RecycleParams Required */

	Name       *wrappers.StringValue
	Namespace  *wrappers.StringValue
	Version    *wrappers.StringValue
	IsTemplate *wrappers.BoolValue
	IsEnabled  *wrappers.BoolValue
}

type VolcanoConfigmapChangeVo struct {
	Actions string
	Tiers   []VolcanoConfigmapTier
}

type ExistVolcanoConfigmapParams struct {
	Name      string `validate:"required"`
	Namespace string `validate:"required"`
}

type VolcanoConfigmapRepo interface {
	Create(ctx context.Context, vcm *VolcanoConfigmap) error
	Update(ctx context.Context, vcm *VolcanoConfigmap) error
	Detail(ctx context.Context, uuid uuid.UUID) (*VolcanoConfigmap, error)
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
	Enabled(ctx context.Context, uuid uuid.UUID) error
	Disabled(ctx context.Context, uuid uuid.UUID) error
	Delete(ctx context.Context, uuid uuid.UUID) error
	List(ctx context.Context, params *ListVolcanoConfigmapParams, page *kit.PageRequest) ([]*VolcanoConfigmap, error)
	Total(ctx context.Context, params *ListVolcanoConfigmapParams) (int, error)
	Cleanup(ctx context.Context, uuid uuid.UUID) error
	RecoverBatch(ctx context.Context, uuids []uuid.UUID) error
}

type VolcanoConfigmapUsecase struct {
	repo           VolcanoConfigmapRepo
	handleError    *cerrors.HandleError
	volcanoManager manager.VolcanoManagerInterface
	log            *log.Helper
}

func NewVolcanoConfigmapUsecase(
	repo VolcanoConfigmapRepo,
	logger log.Logger,
	volcanoManager manager.VolcanoManagerInterface,
) *VolcanoConfigmapUsecase {
	return &VolcanoConfigmapUsecase{
		repo:           repo,
		handleError:    cerrors.NewHandleError(logger),
		volcanoManager: volcanoManager,
		log:            kit.LogHelper(logger),
	}
}

func (r *VolcanoConfigmapUsecase) GenerateUUID(name, namespace string) uuid.UUID {
	return kit.GeneratorUUID(name, namespace)
}

func (r *VolcanoConfigmapUsecase) Create(ctx context.Context, vcm *VolcanoConfigmap) (*VolcanoConfigmap, error) {
	if err := kit.Validate(vcm); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	exist, err := r.Exist(ctx, &ExistVolcanoConfigmapParams{Name: vcm.Name, Namespace: vcm.Namespace})
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if exist {
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("volcano configmap already exist"))
	}

	vcm.UUID = r.GenerateUUID(vcm.Name, vcm.Namespace)
	template, err := r.repo.Detail(ctx, vcm.TemplateUUID)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	// 确保模板没有模板
	if template.TemplateID != 0 {
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("template_id should be a original template"))
	}

	// 校验actions和tiers
	strToSlice := func(actions string) []string {
		return kit.MapFunc(strings.Split(actions, ","), strings.TrimSpace)
	}
	templateActions := strToSlice(template.Actions)
	actions := strToSlice(vcm.Actions)
	for _, action := range actions {
		if !slices.Contains(templateActions, action) {
			return nil, r.handleError.ErrInvalidInput(ctx, fmt.Errorf("action '%s' is not valid", action))
		}
	}
	if len(template.Tiers) != len(vcm.Tiers) {
		return nil, r.handleError.ErrInvalidInput(ctx, errors.New("tiers length is not valid"))
	}

	tierToNames := func(tier VolcanoConfigmapTier) []string {
		return kit.MapFunc(tier.Plugins, func(p VolcanoConfigmapTierPlugin) string { return p.Name })
	}
	for i := range template.Tiers {
		templateNames := tierToNames(template.Tiers[i])
		names := tierToNames(vcm.Tiers[i])
		for _, name := range names {
			if !slices.Contains(templateNames, name) {
				return nil, r.handleError.ErrInvalidInput(ctx, fmt.Errorf("plugin '%s' is not valid", name))
			}
		}
	}

	vcm.TemplateID = template.ID
	vcm.ConfigKey = template.ConfigKey
	vcm.Version = template.Version
	if err = r.repo.Create(ctx, vcm); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return r.repo.Detail(ctx, vcm.UUID)
}

func (r *VolcanoConfigmapUsecase) Enabled(ctx context.Context, uuid uuid.UUID) error {
	vcm, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if !vcm.IsEnabled {
		if err := r.repo.Enabled(ctx, uuid); err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
	}
	configMap, err := r.bizToConfigmap(vcm)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if err := r.volcanoManager.ApplyConfigMap(ctx, configMap); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (r *VolcanoConfigmapUsecase) Disabled(ctx context.Context, uuid uuid.UUID) error {
	vcm, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	if vcm.IsEnabled {
		if err := r.repo.Disabled(ctx, uuid); err != nil {
			return r.handleError.ErrInternal(ctx, err)
		}
	}
	return nil
}

func (r *VolcanoConfigmapUsecase) Detail(ctx context.Context, uuid uuid.UUID) (*VolcanoConfigmap, error) {
	return r.repo.Detail(ctx, uuid)
}

func (r *VolcanoConfigmapUsecase) List(
	ctx context.Context,
	params *ListVolcanoConfigmapParams,
	page *kit.PageRequest,
) ([]*VolcanoConfigmap, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	return r.repo.List(ctx, params, page)
}

func (r *VolcanoConfigmapUsecase) Total(ctx context.Context, params *ListVolcanoConfigmapParams) (int, error) {
	if err := kit.Validate(params); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}

	return r.repo.Total(ctx, params)
}

func (r *VolcanoConfigmapUsecase) Delete(ctx context.Context, uuid uuid.UUID) error {
	vcm, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	if vcm.TemplateID == 0 {
		return r.handleError.ErrInvalidInput(ctx, errors.New("template cannot be deleted"))
	}

	return r.repo.Delete(ctx, uuid)
}

func (r *VolcanoConfigmapUsecase) bizToConfigmap(vc *VolcanoConfigmap) (*v1.ConfigMap, error) {
	conf := map[string]any{
		"actions": vc.Actions,
		"tiers":   vc.Tiers,
	}
	confBytes, err := yaml.Marshal(conf)
	if err != nil {
		return nil, err
	}

	configMap := &v1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      vc.Name,
			Namespace: vc.Namespace,
			Labels: map[string]string{
				taskv1.ManagedBy: "volcano-scheduler-config-map",
			},
		},
		Data: map[string]string{
			vc.ConfigKey: string(confBytes),
		},
	}
	return configMap, nil
}

func (r *VolcanoConfigmapUsecase) Exist(ctx context.Context, params *ExistVolcanoConfigmapParams) (bool, error) {
	if err := kit.Validate(params); err != nil {
		return false, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Exist(ctx, r.GenerateUUID(params.Name, params.Namespace))
}

/* Recycle Implementation */
func (r *VolcanoConfigmapUsecase) Cleanable(ctx context.Context, uuid uuid.UUID) bool {
	detail, err := r.repo.Detail(ctx, uuid)
	if err != nil {
		return false
	}
	return detail.IsDeleted
}

func (r *VolcanoConfigmapUsecase) Cleanup(ctx context.Context, uuid uuid.UUID) error {
	return r.repo.Cleanup(ctx, uuid)
}

func (r *VolcanoConfigmapUsecase) RecoverBatch(ctx context.Context, uuids []uuid.UUID) error {
	return r.repo.RecoverBatch(ctx, uuids)
}

func (r *VolcanoConfigmapUsecase) SearchByRecycleParams(ctx context.Context, params RecycleParams) ([]uuid.UUID, error) {
	list, err := r.repo.List(ctx, &ListVolcanoConfigmapParams{
		UUIDs:         params.UUIDs,
		IsDeleted:     params.IsDeleted,
		UpdatedBefore: params.UpdatedBefore,
	}, nil)
	if err != nil {
		return nil, err
	}
	return kit.MapFunc(list, func(i *VolcanoConfigmap) uuid.UUID { return i.UUID }), nil
}

/* Recycle Implementation */
