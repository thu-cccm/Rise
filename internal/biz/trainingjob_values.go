package biz

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"nova/internal/constant"
	"nova/internal/kit"

	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
	vcjobv1 "volcano.sh/apis/pkg/apis/batch/v1alpha1"
)

func (r *TrainingJobUsecase) buildTrainingJobValues(
	job *TrainingJobParams,
	flavor *Flavor,
	image *Image,
	storages []*DataStorage,
) ([]byte, error) {
	resources := corev1.ResourceList{
		corev1.ResourceCPU:    resource.MustParse(fmt.Sprint(flavor.Vcpus)),
		corev1.ResourceMemory: resource.MustParse(fmt.Sprint(flavor.RAM, "Mi")),
	}

	// vgpu>=8 即独享整机的时候，hostNetwork为true
	hostNetwork := false
	if flavor.IsPrivateGPU() {
		if flavor.GpuFlavorInfo.VgpuCount >= 8 {
			hostNetwork = true
		}
		// 只有英伟达的卡才需要设置vgpu相关资源
		if flavor.IsNvidia() {
			vgpuNumber := v1.ResourceName(os.Getenv("ResourceVolcanoVgpuNumber"))
			if vgpuNumber == "" {
				vgpuNumber = ResourceVolcanoVgpuNumber
			}
			resources[vgpuNumber] = resource.MustParse(fmt.Sprint(flavor.GpuFlavorInfo.VgpuCount))

			if r.virtualGpuOn() {
				vgpuMemory := v1.ResourceName(os.Getenv("ResourceVolcanoVgpuMem"))
				if vgpuMemory == "" {
					vgpuMemory = ResourceVolcanoVgpuMem
				}
				vgpuCores := v1.ResourceName(os.Getenv("ResourceVolcanoVgpuCores"))
				if vgpuCores == "" {
					vgpuCores = ResourceVolcanoVgpuCores
				}
				resources[vgpuMemory] = resource.MustParse(fmt.Sprint(flavor.GpuFlavorInfo.MemoryPerVGpu * 100))
				resources[vgpuCores] = resource.MustParse(fmt.Sprint(flavor.GpuFlavorInfo.CoresPerVGpu))
			}
		}
	}
	// 昇腾卡支持虚卡训练，也支持整卡训练，这里直接通过昇腾卡资源名命名规则来设置资源
	if flavor.IsAscend() {
		resources[v1.ResourceName("volcano.sh/"+flavor.CardType)] =
			resource.MustParse(fmt.Sprint(flavor.GpuFlavorInfo.VgpuCount))
		if flavor.GpuFlavorInfo.MemoryPerVGpu > 0 {
			resources[v1.ResourceName("volcano.sh/"+flavor.CardType)+"-memory"] =
				resource.MustParse(fmt.Sprint(flavor.GpuFlavorInfo.MemoryPerVGpu))
		}
	}

	username, password, err := image.Edges.Repository.GetAccount()
	if err != nil {
		return nil, err
	}

	activeDeadlineSeconds := &job.ActiveDeadlineSeconds
	if job.ActiveDeadlineSeconds == 0 {
		activeDeadlineSeconds = nil
	}
	spec := taskv1.NovaVcJobSpec{
		Name:                  job.Name,
		WorkspaceName:         job.WorkspaceName,
		ProjectName:           job.Namespace,
		Framework:             job.Framework,
		Creator:               job.Creator,
		Image:                 image.Artifact,
		TrainingJobUUID:       job.UUID.String(),
		Resource:              resources,
		ActiveDeadlineSeconds: activeDeadlineSeconds,
		Envs:                  r.envs(job),
		Tags:                  r.tags(job),
		Tasks:                 job.Tasks,
		HttpServerDomain:      job.HTTPServerDomain,
		ImagePullPolicy:       corev1.PullIfNotPresent,
		ImagePullSecrets: []taskv1.ImagePullSecret{
			{
				Registry: image.Edges.Registry.Domain,
				Username: username,
				Password: base64.StdEncoding.EncodeToString([]byte(password)),
			},
		},
		ShmConfig: taskv1.ShmConfig{
			Enabled: job.ShmConfigEnabled,
			Device:  job.ShmConfigDevice,
			Size:    job.ShmConfigSize,
		},
		WorkingDir:  job.WorkingDir,
		RunAsUser:   kit.WrapperInt64ToInt64(job.RunAsUser),
		RunAsGroup:  kit.WrapperInt64ToInt64(job.RunAsGroup),
		HostNetwork: hostNetwork,

		JobSpec: vcjobv1.JobSpec{
			SchedulerName:     "volcano",
			MinAvailable:      job.MinAvailable,
			MaxRetry:          job.MaxRetry,
			Queue:             job.Queue,
			PriorityClassName: job.PriorityClassName,
		},
		NodeSelector: map[string]string{
			constant.LabelArch: flavor.Arch,
		},
	}

	for _, storage := range storages {
		spec.DataStorages = append(spec.DataStorages, storage.ToCRD())
	}

	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}

	vcjob := &taskv1.NovaVcJob{
		ObjectMeta: metav1.ObjectMeta{
			Name:      job.Name,
			Namespace: namespace,
			Labels: map[string]string{
				taskv1.ManagedBy: job.Name,
			},
		},
		Spec: spec,
	}

	return json.Marshal(vcjob)
}

func (r *TrainingJobUsecase) tags(job *TrainingJobParams) map[string]string {
	tags := map[string]string{
		taskv1.ManagedBy: job.Name,
	}

	for _, tag := range job.Tags {
		tags[tag.Name] = tag.Value
	}

	return tags
}

func (r *TrainingJobUsecase) virtualGpuOn() bool {
	virtualGpuOn := os.Getenv("VIRTUAL_GPU")
	if virtualGpuOn == "" {
		virtualGpuOn = VirtualGpuOFF
	}
	return strings.ToLower(virtualGpuOn) != VirtualGpuOFF
}

func (r *TrainingJobUsecase) envs(job *TrainingJobParams) []corev1.EnvVar {
	envs := make([]corev1.EnvVar, 0)
	for _, env := range job.Envs {
		envs = append(envs, corev1.EnvVar{
			Name:  env.Name,
			Value: env.Value,
		})
	}

	if !r.virtualGpuOn() {
		envs = append(envs, corev1.EnvVar{
			Name:  "CUDA_DISABLE_CONTROL",
			Value: "1",
		})
	}

	return append(envs, r.defaultEnvs(job)...)
}

// 不同的训练框架可以有一些默认的环境变量
func (r *TrainingJobUsecase) defaultEnvs(job *TrainingJobParams) []corev1.EnvVar {
	return []corev1.EnvVar{
		{
			Name:  "TENSORBOARD_LOG_PATH",
			Value: filepath.Join(DataStorageTensorboardPath, job.Namespace, job.Name),
		},
	}
}
