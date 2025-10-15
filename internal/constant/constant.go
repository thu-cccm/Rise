package constant

import (
	"regexp"
	"strings"

	"github.com/google/uuid"
	v1 "k8s.io/api/core/v1"
	volcanov1 "volcano.sh/apis/pkg/apis/batch/v1alpha1"
)

const (
	statusInit    string = "Init"
	statusStopped string = "Stopped"
)

type PodStatus v1.PodPhase

func (s PodStatus) Text() string {
	text, ok := podStatusTextMap[s]
	if !ok {
		return string(s)
	}
	return text
}

const (
	PodStatusInit         PodStatus = PodStatus(statusInit)
	PodStatusStopped      PodStatus = PodStatus(statusStopped)
	PodStatusStarting     PodStatus = "PodStarting"
	PodStatusRunningError PodStatus = "PodRunningError"
	PodStatusPending      PodStatus = PodStatus(v1.PodPending)
	PodStatusRunning      PodStatus = PodStatus(v1.PodRunning)
	PodStatusFailed       PodStatus = PodStatus(v1.PodFailed)
	PodStatusSucceeded    PodStatus = PodStatus(v1.PodSucceeded)
	PodStatusUnknown      PodStatus = PodStatus(v1.PodUnknown)
)

var podStatusTextMap = map[PodStatus]string{
	PodStatusInit:         "待部署",
	PodStatusStopped:      "已关机",
	PodStatusStarting:     "启动中",
	PodStatusRunningError: "运行异常",
	PodStatusPending:      "部署中",
	PodStatusRunning:      "运行中",
	PodStatusFailed:       "运行失败",
	PodStatusSucceeded:    "运行成功",
	PodStatusUnknown:      "未知",
}

type CustomPodEventStatus string

func (s CustomPodEventStatus) Text() string {
	text, ok := customPodEventStatusTextMap[s]
	if !ok {
		return string(s)
	}
	return text
}

const (
	CustomPodEventStatusSnapshotting      CustomPodEventStatus = "Snapshotting"
	CustomPodEventStatusSnapshotError     CustomPodEventStatus = "SnapshotError"
	CustomPodEventStatusSnapshotSucceeded CustomPodEventStatus = "SnapshotSucceeded"
	CustomPodEventStatusSuspended         CustomPodEventStatus = "Suspended"
	CustomPodEventStatusRecovered         CustomPodEventStatus = "Recovered"
)

var customPodEventStatusTextMap = map[CustomPodEventStatus]string{
	CustomPodEventStatusSnapshotting:      "快照中",
	CustomPodEventStatusSnapshotError:     "快照异常",
	CustomPodEventStatusSnapshotSucceeded: "快照成功",
	CustomPodEventStatusSuspended:         "已挂起",
	CustomPodEventStatusRecovered:         "已恢复",
}

type TrainingJobStatus volcanov1.JobPhase

func (s TrainingJobStatus) Text() string {
	text, ok := trainingJobStatusTextMap[volcanov1.JobPhase(s)]
	if !ok {
		return string(s)
	}
	return text
}

const (
	TrainingJobStatusInit    TrainingJobStatus = TrainingJobStatus(statusInit)
	TrainingJobStatusStopped TrainingJobStatus = TrainingJobStatus(statusStopped)
)

var trainingJobStatusTextMap = map[volcanov1.JobPhase]string{
	volcanov1.JobPhase(TrainingJobStatusInit):    "待部署",
	volcanov1.Pending:                            "排队中",
	volcanov1.Aborting:                           "中止中",
	volcanov1.Aborted:                            "已中止",
	volcanov1.Running:                            "运行中",
	volcanov1.Restarting:                         "重启中",
	volcanov1.Completing:                         "完成中",
	volcanov1.Completed:                          "已完成",
	volcanov1.Terminating:                        "停止中",
	volcanov1.Terminated:                         "已停止",
	volcanov1.Failed:                             "运行失败",
	volcanov1.JobPhase(TrainingJobStatusStopped): "已关机",
}

type TaskType string

func (t TaskType) Text() string {
	text, ok := taskTypeTextMap[t]
	if !ok {
		return string(t)
	}
	return text
}

const (
	TaskTypeInstance    TaskType = "instance"
	TaskTypeTrainingJob TaskType = "trainingjob"
	TaskTypeInference   TaskType = "inference"
)

var taskTypeTextMap = map[TaskType]string{
	TaskTypeInstance:    "容器实例",
	TaskTypeTrainingJob: "训练任务",
	TaskTypeInference:   "推理任务",
}

// 根据pod名称解析所属应用类型和uuid
func PodNameToTaskType(podName string) (TaskType, uuid.UUID) {
	if strings.HasPrefix(podName, "tk-") {
		// tk-{replicas}-{uuid}-*
		re := regexp.MustCompile(`^tk-\d+-([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})(?:-.*)?$`)
		matches := re.FindStringSubmatch(podName)
		if len(matches) != 2 {
			return "", uuid.Nil
		}
		uuidm, err := uuid.Parse(matches[1])
		if err != nil {
			return "", uuid.Nil
		}
		return TaskTypeInstance, uuidm
	} else if strings.HasPrefix(podName, "job-") {
		// job-{uuid}*
		re := regexp.MustCompile(`^job-([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}).*$`)
		matches := re.FindStringSubmatch(podName)
		if len(matches) != 2 {
			return "", uuid.Nil
		}
		uuidm, err := uuid.Parse(matches[1])
		if err != nil {
			return "", uuid.Nil
		}
		return TaskTypeTrainingJob, uuidm
	} else if strings.HasPrefix(podName, "infer-") {
		// infer-{uuid}-*
		re := regexp.MustCompile(`^infer-([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}).*$`)
		matches := re.FindStringSubmatch(podName)
		if len(matches) != 2 {
			return "", uuid.Nil
		}
		uuidm, err := uuid.Parse(matches[1])
		if err != nil {
			return "", uuid.Nil
		}
		return TaskTypeInference, uuidm
	}

	return "", uuid.Nil
}

const (
	LabelArch = "kubernetes.io/arch"
)
