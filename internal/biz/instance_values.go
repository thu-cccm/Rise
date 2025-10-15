package biz

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"nova/internal/constant"
	"nova/internal/kit"

	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

func buildInstanceValues(
	task *AiDeployerTask,
	instance *Instance,
	flavor *Flavor,
	image *Image,
	storages []*DataStorage,
	secrets []*Secret,
	factor int,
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

	requests := make(corev1.ResourceList)
	limits := make(corev1.ResourceList)

	requests[corev1.ResourceCPU] = resource.MustParse(fmt.Sprint(flavor.Vcpus))
	requests[corev1.ResourceMemory] = resource.MustParse(fmt.Sprint(flavor.RAM, "Mi"))
	requests[resourcePriority] = resource.MustParse("0")
	limits[resourcePriority] = resource.MustParse("0")
	if factor > 0 {
		limits[corev1.ResourceCPU] = resource.MustParse(fmt.Sprint(flavor.Vcpus * int64(factor)))
		limits[corev1.ResourceMemory] = resource.MustParse(fmt.Sprint(flavor.RAM*int64(factor), "Mi"))
	}

	spec := taskv1.NovaNotebookSpec{
		WorkspaceName: task.WorkspaceName,
		ProjectName:   task.ProjectName,
		Creator:       task.Creator,
		Image:         image.Artifact,
		ImagePullSecrets: []taskv1.ImagePullSecret{
			{
				Registry: image.Edges.Registry.Domain,
				Username: username,
				Password: base64.StdEncoding.EncodeToString([]byte(password)),
			},
		},
		InstanceUUID:     instance.UUID.String(),
		HttpServerDomain: task.IDEDomain,
		ImagePullPolicy:  corev1.PullIfNotPresent,
		JupyterConfig:    taskv1.EnabledConfig{Enabled: task.JupyterEnabled},
		VscodeConfig:     taskv1.EnabledConfig{Enabled: task.VscodeEnabled},
		SSHConfig:        taskv1.EnabledConfig{Enabled: task.SSHEnabled},
		CloudShellConfig: taskv1.EnabledConfig{Enabled: true},
		Command:          task.Command,
		Args:             task.Args,
		Requests:         requests,
		Limits:           limits,
		ShmConfig: taskv1.ShmConfig{
			Enabled: task.ShmConfigEnabled,
			Device:  task.ShmConfigDevice,
			Size:    task.ShmConfigSize,
		},
		WorkingDir: task.WorkingDir,
		RunAsUser:  kit.WrapperInt64ToInt64(task.RunAsUser),
		RunAsGroup: kit.WrapperInt64ToInt64(task.RunAsGroup),
		NodeSelector: map[string]string{
			constant.LabelArch: flavor.Arch,
		},
	}

	spec.Schedule = taskv1.PodSchedule{
		Stop: taskv1.Schedule{
			After: task.Schedule.Stop.After,
		},
		Delete: taskv1.Schedule{
			After: task.Schedule.Delete.After,
		},
	}
	if !task.Schedule.Stop.At.IsZero() {
		spec.Schedule.Stop.At = task.Schedule.Stop.At.Format(time.RFC3339)
	}
	if !task.Schedule.Delete.At.IsZero() {
		spec.Schedule.Delete.At = task.Schedule.Delete.At.Format(time.RFC3339)
	}

	if len(secrets) > 0 {
		spec.SSHPublicKeys = kit.MapFunc(secrets, func(secret *Secret) string {
			return secret.Data.SSH.PublicKey
		})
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

	for _, storage := range storages {
		spec.DataStorages = append(spec.DataStorages, storage.ToCRD())
	}

	for _, env := range task.Envs {
		spec.Env = append(spec.Env, corev1.EnvVar{
			Name:  env.Name,
			Value: env.Value,
		})
	}

	labels := map[string]string{
		taskv1.ManagedBy: instance.Name,
	}

	annotations := map[string]string{
		taskv1.ManagedBy:        instance.Name,
		"rise.io/instance-uuid": instance.UUID.String(),
	}

	for _, tag := range task.Tags {
		annotations[tag.Name] = tag.Value
	}

	objectMeta := metav1.ObjectMeta{
		Namespace:   namespace,
		Name:        instance.Name,
		Labels:      labels,
		Annotations: annotations,
	}

	novaNotebook := &taskv1.NovaNotebook{
		ObjectMeta: objectMeta,
		Spec:       spec,
	}

	return json.Marshal(novaNotebook)
}
