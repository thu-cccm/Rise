package biz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/ptypes/wrappers"
	promv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

const (
	RecycleStrategyPrometheusName string = "rise-camp-recycle-rule"
	RecycleStrategyAlert          string = "Pod资源使用率过低"
	LowPodResourceUtilization     string = "low_pod_resource_util"
)

type RecycleStrategyLevel string

const (
	RecycleStrategyLevelSystem    RecycleStrategyLevel = "system"
	RecycleStrategyLevelWorkspace RecycleStrategyLevel = "workspace"
	RecycleStrategyLevelNamespace RecycleStrategyLevel = "namespace"
)

type RecycleStrategyCategory string

const (
	RecycleStrategyCategoryTK    RecycleStrategyCategory = "tk"
	RecycleStrategyCategoryJob   RecycleStrategyCategory = "job"
	RecycleStrategyCategoryInfer RecycleStrategyCategory = "infer"
)

// getName 获取策略名称
func (uc *RecycleStrategyUsecase) getName(ctx context.Context, l RecycleStrategyLevel, workspaceName, levelInstanceName, category string) (string, error) {
	var wsName, nsName string
	switch l {
	case RecycleStrategyLevelWorkspace:
		if levelInstanceName == "" && workspaceName == "" {
			return "", uc.handleError.ErrInvalidInput(ctx, errors.New("workspaceName is required"))
		}
		if levelInstanceName == "" {
			wsName = workspaceName
		} else {
			wsName = levelInstanceName
		}
	case RecycleStrategyLevelNamespace:
		if workspaceName == "" || levelInstanceName == "" {
			return "", uc.handleError.ErrInvalidInput(ctx, errors.New("workspaceName and namespaceName both required"))
		}
		wsName = workspaceName
		nsName = levelInstanceName
	}
	subName := kit.GeneratorUUID(string(l), "_", wsName, "_", nsName, "_", category)
	return fmt.Sprintf("%s_%s", LowPodResourceUtilization, subName), nil
}

type RecycleStrategyVO struct {
	Level          RecycleStrategyLevel `validate:"oneof=system workspace namespace"`
	Name           string               `validate:"required_unless=Level system"`
	WorkspaceName  string               `validate:"required_if=Level namespace"`
	Duration       string               `validate:"required"`
	CoreValue      string               `validate:"numeric"`
	MemValue       string               `validate:"numeric"`
	Category       string               `validate:"required,oneof=tk job infer"`
	RecycleEnabled string               `validate:"omitempty,oneof=true false"`
}

type ListRecycleStrategyParams struct {
	Level         *wrappers.StringValue `validate:"omitempty,oneof=system workspace namespace"`
	Name          *wrappers.StringValue `validate:"required_if=Level workspace,required_if=Level namespace"`
	WorkspaceName *wrappers.StringValue
}

type RecycleStrategyUsecase struct {
	ins            *InstanceUsecase
	trainingJob    *TrainingJobUsecase
	inference      *InferenceUsecase
	rpc            rpc.IRpcClient
	prometheus     rpc.IPromClient
	handleError    *cerrors.HandleError
	log            *log.Helper
	auditLogSender rpc.IAuditLogSender
}

func NewRecycleStrategyUsecase(
	logger log.Logger,
	ins *InstanceUsecase,
	trainingJob *TrainingJobUsecase,
	inference *InferenceUsecase,
	rpc rpc.IRpcClient,
	prometheus rpc.IPromClient,
	auditLogSender rpc.IAuditLogSender,
) *RecycleStrategyUsecase {
	return &RecycleStrategyUsecase{
		ins:            ins,
		trainingJob:    trainingJob,
		inference:      inference,
		rpc:            rpc,
		prometheus:     prometheus,
		handleError:    cerrors.NewHandleError(logger),
		log:            kit.LogHelper(logger),
		auditLogSender: auditLogSender,
	}
}

func (s *RecycleStrategyUsecase) RecycleResourcesByMonitor(ctx context.Context) (err error) {
	client, err := s.prometheus.CPromClient()
	if err != nil {
		return s.handleError.ErrInternal(ctx, err)
	}
	conn, err := client.Conn()
	if err != nil {
		return s.handleError.ErrInternal(ctx, err)
	}
	alerts, err := v1.NewAPI(conn).Alerts(ctx)
	if err != nil {
		return s.handleError.ErrInternal(ctx, err)
	}

	vos, err := s.listRecycleStrategyVOs(ctx)
	if err != nil {
		return s.handleError.ErrInternal(ctx, err)
	}
	allGroupRules := make(map[string]RecycleStrategyVO)
	for _, vo := range vos {
		if vo.RecycleEnabled == "true" {
			rn, err := s.getName(ctx, vo.Level, vo.WorkspaceName, vo.Name, vo.Category)
			if err != nil {
				return s.handleError.ErrInternal(ctx, err)
			}
			allGroupRules[rn] = vo
		}
	}

	operatorDetail := make(map[string][]string)
	// 根据alerts 找到符合的alert record
	// annotations里有recycle字段，状态是firing，有level
	for _, alert := range alerts.Alerts {
		if alert.State != v1.AlertStateFiring {
			continue
		}
		if _, ok := alert.Annotations["recycle"]; !ok {
			continue
		}
		ruleName, ok := alert.Annotations["ruleName"]
		if !ok || !strings.HasPrefix(string(ruleName), LowPodResourceUtilization+"_") {
			continue
		}
		// 准备找出更高优先级的回收策略
		namespaceName := string(alert.Labels["namespace_name"])
		workspaceName := string(alert.Labels["workspace_name"])
		category := string(alert.Annotations["category"])
		level := string(alert.Annotations["level"])
		if level == string(RecycleStrategyLevelSystem) || level == string(RecycleStrategyLevelWorkspace) {
			namespacePriorityRuleName, err := s.getName(ctx, RecycleStrategyLevelNamespace, workspaceName, namespaceName, category)
			if err != nil {
				return s.handleError.ErrInternal(ctx, err)
			}
			if _, found := allGroupRules[namespacePriorityRuleName]; found {
				continue
			}
		}
		if level == string(RecycleStrategyLevelSystem) {
			workspacePriorityRuleName, err := s.getName(ctx, RecycleStrategyLevelWorkspace, workspaceName, "", category)
			if err != nil {
				return s.handleError.ErrInternal(ctx, err)
			}
			if _, found := allGroupRules[workspacePriorityRuleName]; found {
				continue
			}
		}
		jobName := string(alert.Labels["job_name"])
		if strings.HasPrefix(jobName, string(RecycleStrategyCategoryTK)+"-") {
			err = s.ins.StopByName(ctx, InstanceStopByNameVO{Name: jobName, Namespace: namespaceName, Reason: StopReasonRecycle})
			if err == nil {
				operatorDetail["instance"] = append(operatorDetail["instance"], jobName)
			}
		} else if strings.HasPrefix(jobName, string(RecycleStrategyCategoryJob)+"-") {
			err = s.trainingJob.StopByName(ctx, InstanceStopByNameVO{Name: jobName, Namespace: namespaceName, Reason: StopReasonRecycle})
			if err == nil {
				operatorDetail["distributed-job"] = append(operatorDetail["distributed-job"], jobName)
			}
		} else if strings.HasPrefix(jobName, string(RecycleStrategyCategoryInfer)+"-") {
			err = s.inference.StopByName(ctx, InstanceStopByNameVO{Name: jobName, Namespace: namespaceName, Reason: StopReasonRecycle})
			if err == nil {
				operatorDetail["inference"] = append(operatorDetail["inference"], jobName)
			}
		} else {
			continue
		}
		s.log.Infof("recyle resource by alert: %#v", alert)

		if err != nil {
			return s.handleError.ErrInternal(ctx, err)
		}
	}

	// 审计日志
	if len(operatorDetail) > 0 {
		operatorDetailByte, _ := json.Marshal(operatorDetail)
		_ = s.auditLogSender.SendAuditLog(ctx, "回收资源", "nova", string(operatorDetailByte), true)
	}

	return nil
}

func (s *RecycleStrategyUsecase) UpsertRecycleStrategy(ctx context.Context, vo *RecycleStrategyVO) error {
	if err := kit.Validate(vo); err != nil {
		return s.handleError.ErrInvalidInput(ctx, err)
	}
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}

	prom, err := s.prometheus.Client()
	if err != nil {
		return s.handleError.ErrInternal(ctx, err)
	}
	rule, err := prom.MonitoringV1().PrometheusRules(namespace).
		Get(ctx, RecycleStrategyPrometheusName, metav1.GetOptions{})
	if err != nil {
		if !apierrors.IsNotFound(err) {
			return s.handleError.ErrInternal(ctx, err)
		} else {
			rule = &promv1.PrometheusRule{
				ObjectMeta: metav1.ObjectMeta{
					Name:      RecycleStrategyPrometheusName,
					Namespace: namespace,
					Labels: map[string]string{
						"prometheus": "k8s",
						"role":       "alert-rules",
						"release":    "prometheus",
					},
				},
				Spec: promv1.PrometheusRuleSpec{
					Groups: []promv1.RuleGroup{},
				},
			}
			_, err = prom.MonitoringV1().PrometheusRules(namespace).Create(ctx, rule, metav1.CreateOptions{})
			if err != nil {
				return s.handleError.ErrInternal(ctx, err)
			}
		}
	}

	duration := promv1.Duration(vo.Duration)
	ruleName, err := s.getName(ctx, vo.Level, vo.WorkspaceName, vo.Name, vo.Category)
	if err != nil {
		return s.handleError.ErrInvalidInput(ctx, err)
	}
	exprTmpl := `(
					max by (job_name, namespace_name, workspace_name) (
						avg by (pod_name, job_name, namespace_name, workspace_name) (vast_container_core_util{%s})
					) < %s
				)
				and
				(
					max by (job_name, namespace_name, workspace_name) (
						avg by (pod_name, job_name, namespace_name, workspace_name) (vast_container_memory_util{%s})
					) < %s
				)`
	annotations := map[string]string{
		"alertCoreValue": vo.CoreValue,
		"alertMemValue":  vo.MemValue,
		"recycle":        "true",
		"ruleName":       ruleName,
		"level":          string(vo.Level),
		"target":         "job_name",
		"levelName":      vo.Name,
		"category":       vo.Category,
	}

	filters := []string{}
	filters = append(filters, fmt.Sprintf("pod_name=~\"%s-.*\"", vo.Category))
	if vo.Level == RecycleStrategyLevelWorkspace {
		filters = append(filters, fmt.Sprintf("workspace_name=\"%s\"", vo.Name))
		annotations["workspaceName"] = vo.Name
	} else if vo.Level == RecycleStrategyLevelNamespace {
		filters = append(filters, fmt.Sprintf("workspace_name=\"%s\"", vo.WorkspaceName))
		filters = append(filters, fmt.Sprintf("namespace_name=\"%s\"", vo.Name))
		annotations["namespaceName"] = vo.Name
		annotations["workspaceName"] = vo.WorkspaceName
	}
	exprTmpl = fmt.Sprintf(exprTmpl, strings.Join(filters, ","), vo.CoreValue, strings.Join(filters, ","), vo.MemValue)
	exprTmpl = strings.ReplaceAll(strings.ReplaceAll(exprTmpl, "\t", ""), "\n", "")

	group := promv1.RuleGroup{
		Name: ruleName,
		Rules: []promv1.Rule{
			{
				Alert: RecycleStrategyAlert,
				Expr:  intstr.FromString(exprTmpl),
				For:   &duration,
				Labels: map[string]string{
					"severity": "critical",
				},
				Annotations: annotations,
			},
			{
				Record: fmt.Sprintf("alert:%s::count", strings.ReplaceAll(ruleName, "-", "_")),
				Expr:   intstr.FromString(fmt.Sprintf(`count_over_time(ALERTS{alertname="%s"}[24h])`, RecycleStrategyAlert)),
			},
		},
	}

	updated := false
	for i, curGroup := range rule.Spec.Groups {
		if curGroup.Name == ruleName {
			rule.Spec.Groups[i] = group
			updated = true
			break
		}
	}
	if !updated {
		rule.Spec.Groups = append(rule.Spec.Groups, group)
	}
	_, err = prom.MonitoringV1().PrometheusRules(namespace).Update(ctx, rule, metav1.UpdateOptions{})
	if err != nil {
		return s.handleError.ErrInternal(ctx, err)
	}
	return nil
}

func (s *RecycleStrategyUsecase) DeleteRecycleStrategy(ctx context.Context, level RecycleStrategyLevel, workspaceName, name, category string) error {
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}

	prom, err := s.prometheus.Client()
	if err != nil {
		return s.handleError.ErrInternal(ctx, err)
	}
	rule, err := prom.MonitoringV1().PrometheusRules(namespace).Get(ctx, RecycleStrategyPrometheusName, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return s.handleError.ErrInternal(ctx, err)
	}

	if apierrors.IsNotFound(err) {
		return nil
	}

	ruleName, err := s.getName(ctx, level, workspaceName, name, category)
	if err != nil {
		return s.handleError.ErrInvalidInput(ctx, err)
	}
	for i, group := range rule.Spec.Groups {
		if group.Name == ruleName {
			rule.Spec.Groups = append(rule.Spec.Groups[:i], rule.Spec.Groups[i+1:]...)
			break
		}
	}

	_, err = prom.MonitoringV1().PrometheusRules(namespace).Update(ctx, rule, metav1.UpdateOptions{})
	if err != nil {
		return s.handleError.ErrInternal(ctx, err)
	}

	return nil
}

func (s *RecycleStrategyUsecase) Total(ctx context.Context, params *ListRecycleStrategyParams) (int, error) {
	vos, err := s.listRecycleStrategyVOs(ctx)
	if err != nil {
		return 0, s.handleError.ErrInternal(ctx, err)
	}

	vos = s.applyFilters(vos, params)
	return len(vos), nil
}

func (s *RecycleStrategyUsecase) List(ctx context.Context, params *ListRecycleStrategyParams, page *kit.PageRequest) ([]RecycleStrategyVO, error) {
	if err := kit.Validate(params); err != nil {
		return nil, s.handleError.ErrInvalidInput(ctx, err)
	}

	vos, err := s.listRecycleStrategyVOs(ctx)
	if err != nil {
		return nil, s.handleError.ErrInternal(ctx, err)
	}

	vos = s.applyFilters(vos, params)
	vos = s.applyPagination(vos, page)

	return vos, nil
}

func (s *RecycleStrategyUsecase) Exist(ctx context.Context, level RecycleStrategyLevel, workspaceName, name, category string) (bool, error) {
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}

	prom, err := s.prometheus.Client()
	if err != nil {
		return false, s.handleError.ErrInternal(ctx, err)
	}
	rule, err := prom.MonitoringV1().PrometheusRules(namespace).Get(ctx, RecycleStrategyPrometheusName, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return false, nil
		}
		return false, s.handleError.ErrInternal(ctx, err)
	}

	ruleName, err := s.getName(ctx, level, workspaceName, name, category)
	if err != nil {
		return false, s.handleError.ErrInvalidInput(ctx, err)
	}
	for _, group := range rule.Spec.Groups {
		if group.Name == ruleName {
			return true, nil
		}
	}
	return false, nil
}

func (s *RecycleStrategyUsecase) listRecycleStrategyVOs(ctx context.Context) ([]RecycleStrategyVO, error) {
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}

	prom, err := s.prometheus.Client()
	if err != nil {
		return nil, err
	}
	rule, err := prom.MonitoringV1().PrometheusRules(namespace).Get(ctx, RecycleStrategyPrometheusName, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return nil, err
	}

	vos := []RecycleStrategyVO{}

	if apierrors.IsNotFound(err) {
		return vos, nil
	}

	for _, group := range rule.Spec.Groups {
		// 遍历group.Rules，找到第一个Alert类型的rule
		for _, r := range group.Rules {
			// Alert类型的rule有Alert字段
			if r.Alert == "" || r.Annotations == nil {
				continue
			}
			var duration string
			if r.For != nil {
				duration = string(*r.For)
			}
			vo := RecycleStrategyVO{
				Level:         RecycleStrategyLevel(r.Annotations["level"]),
				Name:          r.Annotations["levelName"],
				WorkspaceName: r.Annotations["workspaceName"],
				Duration:      duration,
				CoreValue:     r.Annotations["alertCoreValue"],
				MemValue:      r.Annotations["alertMemValue"],
				Category:      r.Annotations["category"],
				RecycleEnabled: func() string {
					if val, ok := r.Annotations["recycle"]; ok {
						return val
					}
					return "false"
				}(),
			}
			vos = append(vos, vo)
			break
		}
	}

	return vos, nil
}

func (s *RecycleStrategyUsecase) applyFilters(vos []RecycleStrategyVO, params *ListRecycleStrategyParams) []RecycleStrategyVO {
	if params.Level != nil {
		level := params.Level.GetValue()
		name := params.Name.GetValue()
		if level == string(RecycleStrategyLevelWorkspace) {
			// 列出system workspace以及workspace下的所有namespace
			vos = kit.FilterFunc(vos, func(vo RecycleStrategyVO) bool {
				return vo.Level == RecycleStrategyLevelSystem ||
					vo.Level == RecycleStrategyLevelWorkspace && vo.Name == name ||
					vo.Level == RecycleStrategyLevelNamespace && vo.WorkspaceName == name
			})
		} else if level == string(RecycleStrategyLevelNamespace) {
			// 列出system namespace以及namespace对应的workspace

			// 过滤出namespace对应vo
			filteredVOs := kit.FilterFunc(vos, func(vo RecycleStrategyVO) bool {
				return vo.Level == RecycleStrategyLevelNamespace && vo.Name == name
			})
			workspaceName := ""
			if len(filteredVOs) > 0 {
				// 存在namespace对应的vo则可以列出namespace所属的workspace
				workspaceName = filteredVOs[0].WorkspaceName
			}
			if params.WorkspaceName != nil {
				workspaceName = params.WorkspaceName.GetValue()
			}
			vos = kit.FilterFunc(vos, func(vo RecycleStrategyVO) bool {
				return vo.Level == RecycleStrategyLevelSystem ||
					vo.Level == RecycleStrategyLevelWorkspace && vo.Name == workspaceName ||
					vo.Level == RecycleStrategyLevelNamespace && vo.Name == name
			})
		}
	}
	return vos
}

func (s *RecycleStrategyUsecase) applyPagination(vos []RecycleStrategyVO, page *kit.PageRequest) []RecycleStrategyVO {
	pageSize := page.GetPageSize()
	sortField := page.GetSortField()

	var sortFunc func(RecycleStrategyVO, RecycleStrategyVO) int
	switch strings.ReplaceAll(strings.ToLower(sortField), "_", "") {
	case "level":
		sortFunc = func(a, b RecycleStrategyVO) int {
			if a.Level == b.Level {
				return 0
			}
			if a.Level == RecycleStrategyLevelSystem {
				return -1
			}
			if a.Level == RecycleStrategyLevelWorkspace && b.Level == RecycleStrategyLevelNamespace {
				return -1
			}
			return 1
		}
	case "name":
		sortFunc = func(a, b RecycleStrategyVO) int {
			if a.Name < b.Name {
				return -1
			}
			if a.Name > b.Name {
				return 1
			}
			return 0
		}
	case "workspacename":
		sortFunc = func(a, b RecycleStrategyVO) int {
			if a.WorkspaceName < b.WorkspaceName {
				return -1
			}
			if a.WorkspaceName > b.WorkspaceName {
				return 1
			}
			return 0
		}
	case "duration":
		sortFunc = func(a, b RecycleStrategyVO) int {
			ad, err := time.ParseDuration(a.Duration)
			if err != nil {
				return 0
			}
			bd, err := time.ParseDuration(b.Duration)
			if err != nil {
				return 0
			}
			if ad < bd {
				return -1
			}
			if ad > bd {
				return 1
			}
			return 0
		}
	case "corevalue":
		sortFunc = func(a, b RecycleStrategyVO) int {
			av, err := strconv.ParseFloat(a.CoreValue, 64)
			if err != nil {
				return 0
			}
			bv, err := strconv.ParseFloat(b.CoreValue, 64)
			if err != nil {
				return 0
			}
			if av < bv {
				return -1
			}
			if av > bv {
				return 1
			}
			return 0
		}
	case "memvalue":
		sortFunc = func(a, b RecycleStrategyVO) int {
			av, err := strconv.ParseFloat(a.MemValue, 64)
			if err != nil {
				return 0
			}
			bv, err := strconv.ParseFloat(b.MemValue, 64)
			if err != nil {
				return 0
			}
			if av < bv {
				return -1
			}
			if av > bv {
				return 1
			}
			return 0
		}
	}

	if sortFunc != nil {
		slices.SortFunc(vos, sortFunc)
	}
	switch page.GetSort() {
	case kit.PageRequest_DESC:
		slices.Reverse(vos)
	}

	if pageNo, ok := page.GetPageNo(); ok {
		offset := (pageNo - 1) * pageSize
		if offset >= len(vos) {
			vos = []RecycleStrategyVO{}
		} else {
			vos = vos[offset:]
		}
	}
	return vos[:min(len(vos), pageSize)]
}
