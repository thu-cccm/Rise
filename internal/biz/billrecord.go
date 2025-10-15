package biz

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"nova/internal/constant"
	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	v1 "nova/protos/auc/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	v1Prom "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

type BillRecordLevel string

const (
	BillRecordLevelSystem    BillRecordLevel = "system"
	BillRecordLevelWorkspace BillRecordLevel = "workspace"
	BillRecordLevelNamespace BillRecordLevel = "namespace"
)

type BillRecordTimelineUnit string

const (
	BillRecordTimelineUnitDate  BillRecordTimelineUnit = "date"
	BillRecordTimelineUnitMonth BillRecordTimelineUnit = "month"
)

type BillRecordTimelineTarget string

const (
	BillRecordTimelineTargetAmount    BillRecordTimelineTarget = "amount"
	BillRecordTimelineTargetAllocated BillRecordTimelineTarget = "allocated"
)

type BillRecord struct {
	ID                           int64
	UUID                         uuid.UUID
	ObjectType                   string
	ObjectName                   string
	ObjectTaskName               string
	ObjectUUID                   uuid.UUID
	FlavorID                     int64
	CPUAmount                    int64
	AllocatedCPU                 int64
	MemoryAmount                 int64
	AllocatedMemory              int64
	GPUAmount                    int64
	AllocatedGPUCardManufacturer string
	AllocatedGPUCardType         string
	AllocatedGPUCores            int64
	AllocatedGPUMemory           int64
	AllocatedGPUCount            int64
	TotalAmount                  int64
	WorkspaceName                string
	WorkspaceAliasName           string
	Namespace                    string
	NamespaceAliasName           string
	Creator                      string
	StatisDate                   string
	StatisMonth                  string

	CreatedAt time.Time
	UpdatedAt time.Time

	Edges BillRecordEdges
}

func (r *BillRecord) ObjectTypeText() string {
	return constant.TaskType(r.ObjectType).Text()
}

type BillRecordEdges struct {
	Flavor *Flavor
}

type ListBillRecordParams struct {
	CreatedAtBegin *wrappers.StringValue `validate:"omitempty,datetime=2006-01-02 15:04:05"`
	CreatedAtEnd   *wrappers.StringValue `validate:"omitempty,datetime=2006-01-02 15:04:05"`

	WorkspaceName *wrappers.StringValue
	Namespace     *wrappers.StringValue
}

type BillSummary struct {
	Name  string
	Value int64
}

type BillSummaryWithTimeline struct {
	Amount    int64
	Allocated int64
	Time      string
}

type TopNItem struct {
	Name  string
	Value int64
}

type TimelineAggregateVO struct {
	CreatedAtBegin time.Time
	CreatedAtEnd   time.Time

	Resource     BillingResource        `validate:"omitempty,oneof=cpu memory gpu_memory"`
	TimelineUnit BillRecordTimelineUnit `validate:"required,oneof=date month"`

	Level BillRecordLevel `validate:"oneof=system workspace namespace"`

	WorkspaceNames []string `validate:"excluded_unless=Level system"`

	WorkspaceName string   `validate:"required_if=Level workspace,required_if=Level namespace"`
	Namespaces    []string `validate:"excluded_unless=Level workspace"`

	Target  BillRecordTimelineTarget `validate:"required,oneof=amount allocated"`
	Creator string
}

type TimelineAggregateItem struct {
	Time      string
	Amount    int64
	Allocated int64
}

type TimelineAggregate struct {
	Name string
	List []TimelineAggregateItem
}

type RecordBillingParams struct {
	StartAt time.Time
	EndAt   time.Time
	Offset  time.Duration
}

type AggregateBillRecordBaseParams struct {
	CreatedAtBegin time.Time
	CreatedAtEnd   time.Time

	WorkspaceName  string `validate:"required_if=Level workspace,required_if=Level namespace"`
	Namespace      string `validate:"required_if=Level namespace"`
	ObjectName     string
	ObjectTaskName string
	ObjectType     string `validate:"omitempty,oneof=instance trainingjob"`

	WorkspaceNameLike  string
	NamespaceLike      string
	ObjectNameLike     string
	ObjectTaskNameLike string

	Resource BillingResource `validate:"omitempty,oneof=cpu memory gpu_memory"`
	Level    BillRecordLevel `validate:"omitempty,oneof=system workspace namespace"`
	Creator  string
}

type BillRecordRepo interface {
	Create(ctx context.Context, record *BillRecord) error
	CreateBatch(ctx context.Context, records []*BillRecord) error
	Total(ctx context.Context, params *ListBillRecordParams) (int, error)
	List(ctx context.Context, params *ListBillRecordParams, page *kit.PageRequest) ([]*BillRecord, error)
	AggregateTotal(ctx context.Context, params *AggregateBillRecordBaseParams) (int, error)
	AggregateList(ctx context.Context, params *AggregateBillRecordBaseParams, page *kit.PageRequest) ([]*BillRecord, error)
	TopN(ctx context.Context, vo *AggregateBillRecordBaseParams, topN int64) ([]*BillRecord, error)
	ResourceAmounts(ctx context.Context, params *AggregateBillRecordBaseParams) ([]*BillRecord, error)
	TimelineAggregate(ctx context.Context, vo *TimelineAggregateVO) ([]*BillRecord, error)
}

type BillRecordUsecase struct {
	repo        BillRecordRepo
	handleError *cerrors.HandleError
	billing     *BillingUsecase
	instance    *InstanceUsecase
	inference   *InferenceUsecase
	trainingJob *TrainingJobUsecase
	prometheus  rpc.IPromClient
	rpc         rpc.IRpcClient
	log         *log.Helper
}

func NewBillRecordUsecase(
	repo BillRecordRepo,
	billing *BillingUsecase,
	instance *InstanceUsecase,
	inference *InferenceUsecase,
	trainingJob *TrainingJobUsecase,
	prometheus rpc.IPromClient,
	rpc rpc.IRpcClient,
	logger log.Logger,
) *BillRecordUsecase {
	return &BillRecordUsecase{
		repo:        repo,
		billing:     billing,
		instance:    instance,
		inference:   inference,
		trainingJob: trainingJob,
		prometheus:  prometheus,
		rpc:         rpc,
		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *BillRecordUsecase) Total(ctx context.Context, params *ListBillRecordParams) (int, error) {
	if err := kit.Validate(params); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.Total(ctx, params)
}

func (r *BillRecordUsecase) List(
	ctx context.Context,
	params *ListBillRecordParams,
	page *kit.PageRequest,
) ([]*BillRecord, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	return r.repo.List(ctx, params, page)
}

func (r *BillRecordUsecase) AggregateTotal(ctx context.Context, params *AggregateBillRecordBaseParams) (int, error) {
	if err := kit.Validate(params); err != nil {
		return 0, r.handleError.ErrInvalidInput(ctx, err)
	}
	return r.repo.AggregateTotal(ctx, params)
}

func (r *BillRecordUsecase) AggregateList(
	ctx context.Context,
	params *AggregateBillRecordBaseParams,
	page *kit.PageRequest,
) ([]*BillRecord, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	list, err := r.repo.AggregateList(ctx, params, page)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	name2AliasName, err := r.getName2AliasNameByLevel(ctx, params.Level)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	for _, record := range list {
		r.setNameByLevel(params.Level, record, name2AliasName)
	}
	return list, nil
}

func (r *BillRecordUsecase) TopN(ctx context.Context, params *AggregateBillRecordBaseParams, topN int64) ([]TopNItem, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	if topN == 0 {
		topN = 5
	}
	billRecords, err := r.repo.TopN(ctx, params, topN)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	topNItems := make([]TopNItem, len(billRecords))
	name2AliasName, err := r.getName2AliasNameByLevel(ctx, params.Level)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	for i, record := range billRecords {
		topNItems[i] = TopNItem{
			Name:  r.getNameByLevel(params.Level, record, name2AliasName),
			Value: r.getAmountByResource(params.Resource, record),
		}
	}
	return topNItems, nil
}

func (r *BillRecordUsecase) ResourceAmounts(ctx context.Context, params *AggregateBillRecordBaseParams) ([]TopNItem, error) {
	if err := kit.Validate(params); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}
	billRecords, err := r.repo.ResourceAmounts(ctx, params)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	topNItems := make([]TopNItem, 3)
	topNItems[0].Name = string(BillingResourceCPU)
	topNItems[1].Name = string(BillingResourceMemory)
	topNItems[2].Name = string(BillingResourceGPU)
	for _, record := range billRecords {
		topNItems[0].Value += record.CPUAmount
		topNItems[1].Value += record.MemoryAmount
		topNItems[2].Value += record.GPUAmount
	}
	slices.SortFunc(topNItems, func(a, b TopNItem) int {
		return int(b.Value - a.Value)
	})
	return topNItems, nil
}

func (r *BillRecordUsecase) TimelineAggregate(ctx context.Context, vo *TimelineAggregateVO) ([]TimelineAggregate, error) {
	if err := kit.Validate(vo); err != nil {
		return nil, r.handleError.ErrInvalidInput(ctx, err)
	}

	records, err := r.repo.TimelineAggregate(ctx, vo)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	nameToaggregates := make(map[string][]TimelineAggregateItem)
	name2AliasName, err := r.getName2AliasNameByLevel(ctx, vo.Level)
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	for _, record := range records {
		name := r.getNameByLevel(vo.Level, record, name2AliasName)
		_, ok := nameToaggregates[name]
		if !ok {
			nameToaggregates[name] = make([]TimelineAggregateItem, 0)
		}
		nameToaggregates[name] = append(nameToaggregates[name], TimelineAggregateItem{
			Time:      r.getTimeByTimelineUnit(vo.TimelineUnit, record),
			Amount:    r.getAmountByResource(vo.Resource, record),
			Allocated: r.getAllocatedByResource(vo.Resource, record),
		})
	}

	timelineAggregates := make([]TimelineAggregate, 0)
	for name, aggregates := range nameToaggregates {
		timelineAggregates = append(timelineAggregates, TimelineAggregate{
			Name: name,
			List: aggregates,
		})
	}

	return timelineAggregates, nil
}

func (r *BillRecordUsecase) getNameByLevel(level BillRecordLevel, record *BillRecord, name2AliasName map[string]string) string {
	switch level {
	case BillRecordLevelSystem:
		if name2AliasName[record.WorkspaceName] != "" {
			return name2AliasName[record.WorkspaceName]
		}
		return record.WorkspaceName
	case BillRecordLevelWorkspace:
		if name2AliasName[record.Namespace] != "" {
			return name2AliasName[record.Namespace]
		}
		return record.Namespace
	case BillRecordLevelNamespace:
		return record.ObjectName
	}

	return ""
}

func (r *BillRecordUsecase) setNameByLevel(level BillRecordLevel, record *BillRecord, name2AliasName map[string]string) {
	switch level {
	case BillRecordLevelSystem:
		if name2AliasName[record.WorkspaceName] != "" {
			record.WorkspaceAliasName = name2AliasName[record.WorkspaceName]
		}
	case BillRecordLevelWorkspace:
		if name2AliasName[record.Namespace] != "" {
			record.NamespaceAliasName = name2AliasName[record.Namespace]
		}
	case BillRecordLevelNamespace:
		if name2AliasName[record.ObjectName] != "" {
			record.ObjectName = name2AliasName[record.ObjectName]
		}
	}
}

func (r *BillRecordUsecase) getAmountByResource(resource BillingResource, record *BillRecord) int64 {
	switch resource {
	case "":
		return record.TotalAmount
	case BillingResourceCPU:
		return record.CPUAmount
	case BillingResourceMemory:
		return record.MemoryAmount
	case BillingResourceGPU:
		return record.GPUAmount
	}

	return 0
}

func (r *BillRecordUsecase) getAllocatedByResource(resource BillingResource, record *BillRecord) int64 {
	switch resource {
	case BillingResourceCPU:
		return record.AllocatedCPU
	case BillingResourceMemory:
		return record.AllocatedMemory
	case BillingResourceGPU:
		return record.AllocatedGPUMemory
	}

	return 0
}

func (r *BillRecordUsecase) getTimeByTimelineUnit(timelineUnit BillRecordTimelineUnit, record *BillRecord) string {
	switch timelineUnit {
	case BillRecordTimelineUnitDate:
		return record.StatisDate
	case BillRecordTimelineUnitMonth:
		return record.StatisMonth
	}

	return record.CreatedAt.Format(time.RFC3339)
}

func (r *BillRecordUsecase) RecordBilling(ctx context.Context, params RecordBillingParams) error {
	aucClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	workspaces, err := aucClient.Search(ctx, &v1.WorkspaceSearchReq{})
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	systemBillings, err := r.billing.List(
		ctx,
		&ListBillingParams{Level: &wrapperspb.StringValue{Value: "system"}},
		nil,
	)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	// 将时间处理为整小时格式
	hourTime := "2006-01-02 15"
	startAt, err := time.ParseInLocation(hourTime, params.StartAt.Format(hourTime), time.Local)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	endAt, err := time.ParseInLocation(hourTime, params.EndAt.Format(hourTime), time.Local)
	if err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}

	errGroup, _ := errgroup.WithContext(ctx)
	errGroup.SetLimit(10)
	for _, workspace := range workspaces.List {
		if workspace.IsDeleted {
			continue
		}

		for at := startAt; at.Before(endAt); at = at.Add(time.Hour) {
			errGroup.Go(func() error {
				return r.recordBillingByWorkspace(ctx, workspace, systemBillings, RecordBillingParams{
					StartAt: at.Add(-params.Offset),
					EndAt:   at.Add(-params.Offset).Add(time.Hour),
				})
			})
		}
	}

	if err := errGroup.Wait(); err != nil {
		return r.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (r *BillRecordUsecase) recordBillingByWorkspace(
	ctx context.Context, workspace *v1.Workspace, systemBillings []*Billing, params RecordBillingParams,
) error {
	if workspace == nil || workspace.Edges == nil || len(workspace.Edges.Projects) == 0 {
		return nil
	}

	billings, err := r.billing.List(
		ctx,
		&ListBillingParams{
			Level:         &wrapperspb.StringValue{Value: "workspace"},
			WorkspaceName: &wrapperspb.StringValue{Value: workspace.Name},
		},
		nil,
	)
	if err != nil {
		return err
	}

	for _, systemBilling := range systemBillings {
		exist := slices.ContainsFunc(billings, func(billing *Billing) bool { return billing.UniqueEqual(systemBilling) })

		if !exist {
			billings = append(billings, systemBilling)
		}
	}

	errGroup, _ := errgroup.WithContext(ctx)
	errGroup.SetLimit(10)
	usageMapList := make([]map[string]int64, len(workspace.Edges.Projects))
	for i, project := range workspace.Edges.Projects {
		errGroup.Go(func() error {
			projectUsageMap, err := r.getResourceUsageByPrometheus(ctx, project.Name, params)
			if err != nil {
				return err
			}
			usageMapList[i] = projectUsageMap
			return nil
		})
	}
	if err := errGroup.Wait(); err != nil {
		return err
	}

	usageMap := make(map[string]int64)
	for _, projectUsageMap := range usageMapList {
		for key, usage := range projectUsageMap {
			value := usageMap[key]
			usageMap[key] = value + usage
		}
	}

	billRecords := make([]*BillRecord, 0)
	for key, usage := range usageMap {
		var flavor *Flavor
		var namespace string
		var creator string
		var name string
		var taskName string

		sepIndex := strings.LastIndex(key, "/")
		if sepIndex == -1 {
			r.log.Errorf("invalid key: %s", key)
			continue
		}
		resourceUUID, err := uuid.Parse(key[sepIndex+1:])
		if err != nil {
			r.log.Errorf("invalid uuid: %s", key[sepIndex+1:])
			continue
		}

		resourceType := constant.TaskType(key[:sepIndex])
		if resourceType == constant.TaskTypeInstance {
			ins, err := r.instance.Detail(ctx, resourceUUID)
			if err != nil {
				continue
			}
			flavor = ins.Edges.Flavor
			namespace = ins.Namespace
			creator = ins.Creator
			name = ins.Name
			taskName = ins.TaskName
		} else if resourceType == constant.TaskTypeTrainingJob {
			job, err := r.trainingJob.Detail(ctx, resourceUUID)
			if err != nil {
				continue
			}
			flavor = job.Edges.Flavor
			namespace = job.Namespace
			creator = job.Creator
			name = job.Name
			taskName = job.TaskName
		} else if resourceType == constant.TaskTypeInference {
			inference, err := r.inference.Detail(ctx, resourceUUID)
			if err != nil {
				continue
			}
			flavor = inference.Edges.Flavor
			namespace = inference.Namespace
			creator = inference.Creator
			name = inference.Name
			taskName = inference.TaskName
		} else {
			continue
		}

		billRecord := BillRecord{
			UUID:           kit.GeneratorUUID(string(resourceType), resourceUUID.String(), params.EndAt.String()),
			ObjectType:     string(resourceType),
			ObjectName:     name,
			ObjectTaskName: taskName,
			ObjectUUID:     resourceUUID,
			FlavorID:       flavor.ID,

			WorkspaceName: workspace.Name,
			Namespace:     namespace,
			Creator:       creator,

			CreatedAt: params.EndAt,
		}

		if flavor.Vcpus > 0 {
			index := slices.IndexFunc(billings, func(billing *Billing) bool { return billing.UniqueEqual(&Billing{Resource: BillingResourceCPU}) })
			if index != -1 {
				billing := billings[index]
				amount := billing.GetCostByMinute(usage * flavor.Vcpus)
				billRecord.AllocatedCPU = flavor.Vcpus
				billRecord.CPUAmount = amount
			}
		}

		if flavor.RAM > 0 {
			index := slices.IndexFunc(billings, func(billing *Billing) bool { return billing.UniqueEqual(&Billing{Resource: BillingResourceMemory}) })
			if index != -1 {
				billing := billings[index]
				amount := billing.GetCostByMinute(usage * flavor.RAM / 1024) // 计费策略单位为GiB 规格单位为MiB
				billRecord.AllocatedMemory = flavor.RAM
				billRecord.MemoryAmount = amount
			}
		}

		if flavor.GpuFlavorName != "" && flavor.GpuFlavorInfo.VgpuCount > 0 {
			var gpuMode BillingGpuMode
			if flavor.IsPrivateGPU() {
				gpuMode = BillingGpuModeDedicated
			} else if flavor.IsShareGPU() {
				gpuMode = BillingGpuModeShared
			} else {
				continue
			}

			index := slices.IndexFunc(
				billings,
				func(billing *Billing) bool {
					return billing.UniqueEqual(&Billing{
						Resource: BillingResourceGPU,
						Data: BillingData{
							GPU: &BillingDataGPU{
								GpuMode:      gpuMode,
								CardType:     flavor.GpuFlavorInfo.CardType,
								Manufacturer: flavor.GpuFlavorInfo.CardManufacturer,
							},
						},
					})
				},
			)
			if index != -1 {
				billing := billings[index]
				amount := billing.GetCostByMinute(usage * flavor.GpuFlavorInfo.VgpuCount * flavor.GpuFlavorInfo.MemoryPerVGpu)
				billRecord.AllocatedGPUCount = flavor.GpuFlavorInfo.VgpuCount
				billRecord.AllocatedGPUCores = flavor.GpuFlavorInfo.VgpuCount * flavor.GpuFlavorInfo.CoresPerVGpu
				billRecord.AllocatedGPUMemory = flavor.GpuFlavorInfo.VgpuCount * flavor.GpuFlavorInfo.MemoryPerVGpu * 1024 // 规格单位为GiB 分配量为MiB
				billRecord.AllocatedGPUCardType = flavor.GpuFlavorInfo.CardType
				billRecord.AllocatedGPUCardManufacturer = flavor.GpuFlavorInfo.CardManufacturer
				billRecord.GPUAmount = amount
			}
		}

		billRecord.TotalAmount = billRecord.CPUAmount + billRecord.MemoryAmount + billRecord.GPUAmount
		if billRecord.TotalAmount > 0 {
			billRecords = append(billRecords, &billRecord)
		}
	}

	r.log.Infow("workspace", workspace.Name, "params", fmt.Sprintf("%#v", params), "billRecords", len(billRecords))
	return r.repo.CreateBatch(ctx, billRecords)
}

func (r *BillRecordUsecase) getResourceUsageByPrometheus(
	ctx context.Context,
	namespace string,
	params RecordBillingParams,
) (map[string]int64, error) {
	client, err := r.prometheus.CPromClient()
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf("kube_pod_status_phase{phase=\"Running\",namespace=\"%s\",pod!=\"\"}==1", namespace)
	value, err := client.QueryRange(ctx, query, v1Prom.Range{
		Start: params.StartAt,
		End:   params.EndAt.Add(-time.Minute),
		Step:  time.Minute,
	})
	if err != nil {
		return nil, err
	}

	errPrometheusResultType := fmt.Errorf("prometheus query '%s' result type is not matrix", query)
	if value.Type() != model.ValMatrix {
		return nil, errPrometheusResultType
	}

	matrix, ok := value.(model.Matrix)
	if !ok {
		return nil, errPrometheusResultType
	}

	usageMap := make(map[string]int64)
	for _, sample := range matrix {
		podLabelName, ok := sample.Metric["pod"]
		if !ok {
			continue
		}
		podName := string(podLabelName)

		countInMinute := int64(len(sample.Values))
		if countInMinute == 0 {
			continue
		}

		taskType, uuidp := constant.PodNameToTaskType(podName)
		if taskType == "" {
			continue
		}

		key := fmt.Sprintf("%s/%s", taskType, uuidp)
		value := usageMap[key]
		usageMap[key] = value + countInMinute
	}

	return usageMap, nil
}

func (r *BillRecordUsecase) getName2AliasNameByLevel(ctx context.Context, level BillRecordLevel) (map[string]string, error) {
	if level == BillRecordLevelSystem {
		return r.getWorkspaceName2AliasName(ctx)
	} else if level == BillRecordLevelWorkspace {
		return r.getProjectName2AliasName(ctx)
	}
	return nil, nil
}

func (r *BillRecordUsecase) getWorkspaceName2AliasName(ctx context.Context) (map[string]string, error) {
	workspaceClient, err := r.rpc.WorkspaceClient()
	if err != nil {
		return nil, err
	}
	workspaces, err := workspaceClient.AllForBackend(ctx, &v1.Empty{})
	if err != nil {
		return nil, err
	}

	workspaceName2AliasName := make(map[string]string)
	for _, workspace := range workspaces.List {
		workspaceName2AliasName[workspace.Name] = workspace.AliasName
	}
	return workspaceName2AliasName, nil
}

func (r *BillRecordUsecase) getProjectName2AliasName(ctx context.Context) (map[string]string, error) {
	projectClient, err := r.rpc.ProjectClient()
	if err != nil {
		return nil, err
	}
	projects, err := projectClient.All(ctx, &v1.Empty{})
	if err != nil {
		return nil, err
	}

	projectName2AliasName := make(map[string]string)
	for _, project := range projects.List {
		projectName2AliasName[project.Name] = project.AliasName
	}
	return projectName2AliasName, nil
}
