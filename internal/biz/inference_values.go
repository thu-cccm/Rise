package biz

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"nova/internal/constant"
	"nova/internal/kit"

	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

type updateInferenceValuesVO struct {
	Replicas *int64
}

func (r *InferenceUsecase) buildInferenceValues(
	ctx context.Context,
	task *CreateInferenceTaskVO,
	inference *Inference,
	flavor *Flavor,
	image *Image,
	model *Model,
	storages []*DataStorage,
	openWebUIStorage *DataStorage,
) ([]byte, error) {
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}

	domain, err := url.Parse(task.IDEDomain)
	if err != nil {
		return nil, err
	}
	if domain.Host == "" || domain.Scheme == "" {
		return nil, errors.New("invalid domain")
	}

	username, password, err := image.Edges.Repository.GetAccount()
	if err != nil {
		return nil, err
	}
	resourcePriority := v1.ResourceName(os.Getenv("ResourcePriority"))
	if resourcePriority == "" {
		resourcePriority = ResourcePriority
	}

	// 检查定时扩缩容任务是否冲突
	if err := r.checkCronConflicts(ctx, task.AutoScaler); err != nil {
		return nil, err
	}

	requests := make(corev1.ResourceList)
	limits := make(corev1.ResourceList)
	requests[corev1.ResourceCPU] = resource.MustParse(fmt.Sprint(flavor.Vcpus))
	requests[corev1.ResourceMemory] = resource.MustParse(fmt.Sprint(flavor.RAM, "Mi"))
	requests[resourcePriority] = resource.MustParse("0")

	limits[corev1.ResourceCPU] = resource.MustParse(fmt.Sprint(flavor.Vcpus))
	limits[corev1.ResourceMemory] = resource.MustParse(fmt.Sprint(flavor.RAM, "Mi"))
	limits[resourcePriority] = resource.MustParse("0")

	var args, command []string
	label := GetLabelCategory(CategoryInferenceEngine, image.Edges.Labels)
	if label == nil {
		return nil, fmt.Errorf("image do not contains %s label", CategoryInferenceEngine)
	}
	imageLabelName := label.Name
	modelName := buildModelName(inference.Namespace, inference.TaskName)
	var mindieConfig *taskv1.MindIEConfig
	var envs []corev1.EnvVar
	switch imageLabelName {
	case InferenceEngineVLLM, InferenceEngineVLLMAscend:
		command = []string{"python3", "-m", "vllm.entrypoints.openai.api_server"}
		args, err = r.engineArgsBuider.Get(InferenceEngineVLLM).Build(ctx, task.Args, inference, flavor, model)
		if err != nil {
			return nil, err
		}
	case InferenceEngineSGLang:
		command = []string{"python3", "-m", "sglang.launch_server"}
		args, err = r.engineArgsBuider.Get(InferenceEngineSGLang).Build(ctx, task.Args, inference, flavor, model)
		if err != nil {
			return nil, err
		}
	case InferenceEngineMindIE:
		command = []string{"/shared/entrypoint.sh"}
		mindieConfig = &taskv1.MindIEConfig{
			Enabled: true,
		}
		mindieConfig.Args, err = r.engineArgsBuider.Get(InferenceEngineMindIE).Build(ctx, task.Args, inference, flavor, model)
		if err != nil {
			return nil, err
		}
		envs = append(envs, corev1.EnvVar{
			Name:  "MIES_SERVICE_MONITOR_MODE",
			Value: "1",
		}, corev1.EnvVar{
			Name:  "MINDIE_LOG_TO_STDOUT",
			Value: "1",
		})
	default:
		return nil, fmt.Errorf("%s %s do not support", CategoryInferenceEngine, imageLabelName)
	}

	spec := taskv1.NovaInferenceSpec{
		Creator:       task.Creator,
		WorkspaceName: task.WorkspaceName,
		ProjectName:   task.ProjectName,

		Replicas:       task.Replicas,
		MaxUnavailable: task.MaxUnavailable,

		Image: image.Artifact,
		ImagePullSecrets: []taskv1.ImagePullSecret{
			{
				Registry: image.Edges.Registry.Domain,
				Username: username,
				Password: base64.StdEncoding.EncodeToString([]byte(password)),
			},
		},
		ImagePullPolicy: corev1.PullIfNotPresent,
		Command:         command,
		Args:            args,
		Env:             envs,
		WorkingDir:      task.WorkingDir,
		Requests:        requests,
		Limits:          limits,
		RunAsUser:       kit.WrapperInt64ToInt64(task.RunAsUser),
		RunAsGroup:      kit.WrapperInt64ToInt64(task.RunAsGroup),

		ShmConfig: taskv1.ShmConfig{
			Enabled: task.ShmConfigEnabled,
			Device:  task.ShmConfigDevice,
			Size:    task.ShmConfigSize,
		},

		MindIEConfig: mindieConfig,

		HttpServerDomain: task.IDEDomain,

		InferenceUUID: inference.UUID.String(),
		Model:         modelName,
		OpenWebUI: taskv1.OpenWebUIConfig{
			Enabled: task.OpenWebUIEnabled,
		},

		AutoScaler: task.AutoScaler,

		NodeSelector: map[string]string{
			constant.LabelArch: flavor.Arch,
		},
	}

	for _, env := range task.Envs {
		spec.Env = append(spec.Env, corev1.EnvVar{
			Name:  env.Name,
			Value: env.Value,
		})
	}
	if flavor.Type == FlavorTypePrivateGPU {
		spec.Env = append(spec.Env, corev1.EnvVar{
			Name:  "CUDA_DISABLE_CONTROL",
			Value: "true",
		})
	}

	envMap := make(map[string]corev1.EnvVar)
	for _, env := range spec.Env {
		envMap[env.Name] = env
	}

	spec.Env = make([]corev1.EnvVar, 0, len(envMap))
	for _, env := range envMap {
		spec.Env = append(spec.Env, env)
	}

	if task.OpenWebUIEnabled {
		spec.OpenWebUI.Mode = task.OpenWebUIMode
		for _, env := range task.OpenWebUIEnvs {
			spec.OpenWebUI.Envs = append(spec.OpenWebUI.Envs, corev1.EnvVar{
				Name:  env.Name,
				Value: env.Value,
			})
		}
		ds := openWebUIStorage.ToCRD()
		switch task.OpenWebUIMode {
		case OpenWebUIModeSelf:
			ds.SubPath = inference.Name
		case OpenWebUIModeProject:
			ds.SubPath = task.ProjectName
		}
		spec.OpenWebUI.DataStorage = &ds
	}

	for _, storage := range storages {
		spec.DataStorages = append(spec.DataStorages, storage.ToCRD())
	}

	if strings.HasSuffix(flavor.Type, "_gpu") {
		spec.GpuFlavor = flavor.GpuFlavorName
		gpuType := ""
		switch flavor.Type {
		case FlavorTypeShareGPU:
			gpuType = "shared"
		case FlavorTypePrivateGPU:
			gpuType = "dedicated"
		}
		spec.GpuResourcePool = fmt.Sprintf("%s-%s", task.WorkspaceName, gpuType)
	}

	for _, svc := range task.ExtraHTTPServices {
		spec.ExtraHttpServices = append(spec.ExtraHttpServices, taskv1.HttpService{
			Name:           svc.Name,
			Port:           svc.Port,
			EnabledRewrite: svc.EnabledRewrite,
		})
	}

	for _, svc := range task.ExtraTCPServices {
		spec.ExtraTCPServices = append(spec.ExtraTCPServices, taskv1.TCPService{
			Name:     svc.Name,
			Port:     svc.Port,
			NodePort: svc.NodePort,
		})
	}

	labels := map[string]string{
		taskv1.ManagedBy: inference.Name,
	}

	annotations := map[string]string{
		taskv1.ManagedBy:         inference.Name,
		"rise.io/inference-uuid": inference.UUID.String(),
		fmt.Sprintf("rise.io/%s", CategoryInferenceEngine): imageLabelName,
	}
	for _, tag := range task.Tags {
		annotations[tag.Name] = tag.Value
	}

	objectMeta := metav1.ObjectMeta{
		Namespace:   namespace,
		Name:        inference.Name,
		Labels:      labels,
		Annotations: annotations,
	}

	novaInference := &taskv1.NovaInference{
		ObjectMeta: objectMeta,
		Spec:       spec,
	}

	return json.Marshal(novaInference)
}

func updateInferenceValues(values string, vo updateInferenceValuesVO) (string, error) {
	novaInference := &taskv1.NovaInference{}
	if err := json.Unmarshal([]byte(values), novaInference); err != nil {
		return "", err
	}

	if vo.Replicas != nil {
		novaInference.Spec.Replicas = *vo.Replicas
	}

	valuesBytes, err := json.Marshal(novaInference)
	if err != nil {
		return "", err
	}

	return string(valuesBytes), nil
}

func (r *InferenceUsecase) checkCronConflicts(ctx context.Context, autoScaler *taskv1.AutoScaler) error {
	if autoScaler == nil || !autoScaler.Enabled || autoScaler.CronScale == nil {
		return nil
	}
	items := make([]kit.CronItem, len(autoScaler.CronScale.Items))
	for i, item := range autoScaler.CronScale.Items {
		items[i] = kit.CronItem{
			StartCron: item.ScaleOnCron,
			EndCron:   item.ScaleOffCron,
		}
	}
	conflicts, err := kit.DetectCronConflicts(items)
	if err != nil {
		return err
	}
	if len(conflicts) > 0 {
		return fmt.Errorf("cron scale conflicts: %v", conflicts)
	}
	return nil
}
