package biz

import (
	"context"
	"fmt"
	"time"

	"nova/internal/constant"
	"nova/internal/rpc"

	"github.com/prometheus/client_golang/api"
	promV1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

func listPrometheusMonitoringUtil(
	ctx context.Context,
	iPromClient rpc.IPromClient,
	namespace string,
) (
	cpuUtilMap map[string]model.SampleValue,
	memUtilMap map[string]model.SampleValue,
	gpuUtilMap map[string]model.SampleValue,
	gpuMemUtilMap map[string]model.SampleValue,
	err error,
) {
	client, err := iPromClient.CPromClient()
	if err != nil {
		return
	}
	conn, err := client.Conn()
	if err != nil {
		return
	}

	cpuUtilMap, err = listPrometheusMonitoring(
		ctx,
		conn,
		"pod",
		//nolint:lll
		fmt.Sprintf("100.0 * sum(node_namespace_pod_container:container_cpu_usage_seconds_total:sum_irate{namespace=\"%s\", container!=\"\"}) by (pod)", namespace),
	)
	if err != nil {
		return
	}
	memUtilMap, err = listPrometheusMonitoring(
		ctx,
		conn,
		"pod",
		//nolint:lll
		fmt.Sprintf(`100.0 * sum(container_memory_working_set_bytes{job="kubelet", metrics_path="/metrics/cadvisor", namespace="%s", container!="", image!=""}) by (pod) / sum(kube_pod_container_resource_requests{job="kube-state-metrics", namespace="%s", resource="memory"}) by (pod)`, namespace, namespace))
	if err != nil {
		return
	}
	gpuUtilMap, err = listPrometheusMonitoring(
		ctx, conn, "job_name", fmt.Sprintf("vast_container_core_util{namespace_name=\"%s\"}", namespace),
	)
	if err != nil {
		return
	}
	gpuMemUtilMap, err = listPrometheusMonitoring(
		ctx, conn, "job_name", fmt.Sprintf("vast_container_memory_util{namespace_name=\"%s\"}", namespace),
	)
	if err != nil {
		return
	}

	return
}

func listPrometheusMonitoring(
	ctx context.Context,
	conn api.Client,
	keyLabel,
	query string,
) (map[string]model.SampleValue, error) {
	value, _, err := promV1.NewAPI(conn).Query(ctx, query, time.Time{})
	if err != nil {
		return nil, err
	}

	if value.Type() != model.ValVector {
		return nil, fmt.Errorf("prometheus query '%s' result type is not vector", query)
	}

	vector := value.(model.Vector)
	result := make(map[string]model.SampleValue)
	for _, sample := range vector {
		jobLabelName, ok := sample.Metric[model.LabelName(keyLabel)]
		if !ok {
			continue
		}
		jobName := string(jobLabelName)
		if keyLabel == "pod" {
			taskType, uuid := constant.PodNameToTaskType(jobName)
			if taskType == "" {
				continue
			}
			jobName = uuid.String()
		}
		if value, ok := result[jobName]; ok {
			result[jobName] = max(value, sample.Value)
		} else {
			result[jobName] = sample.Value
		}
	}

	return result, nil
}
