package biz

import (
	"github.com/google/wire"
	v1 "k8s.io/api/core/v1"
)

// ProviderSet is server providers.
var ProviderSet = wire.NewSet(
	NewDataStorageUsecase,
	NewRegistryUsecase,
	NewSecretUsecase,
	NewInstanceUsecase,
	NewImageUsecase,
	NewFlavorUsecase,
	NewRepositoryUsecase,
	NewQuotaUsecase,
	NewWorkspaceUsecase,
	NewStorageEngineUsecase,
	NewVolcanoConfigmapUsecase,
	NewTrainingJobUsecase,
	NewVolcanoQueueUsecase,
	NewEventUsecase,
	NewStatusConditionUsecase,
	NewCloudShellUsecase,
	NewRecycleUsecase,
	NewCardUsecase,
	NewResourcePoolUsecase,
	NewLabelUsecase,
	NewRecycleStrategyUsecase,
	NewSettingUsecase,
	NewBillingUsecase,
	NewBillRecordUsecase,
	NewInferenceUsecase,
	NewProjectUsecase,
	NewModelUsecase,
	NewModelBillingUsecase,
	NewInferenceEngineArgsBuiderManager,
	NewSftpUsecase,
	NewPodGroupUsecase,
)

const (
	GlobalWorkspace                           = "global"
	DefaultNamespace                          = "default"
	ResourceGpuMem            v1.ResourceName = "nvidia.com/gpumem"
	ResourceGpuCores          v1.ResourceName = "nvidia.com/gpucores"
	ResourcePriority          v1.ResourceName = "nvidia.com/priority"
	ResourceVolcanoVgpuNumber v1.ResourceName = "volcano.sh/vgpu-number"
	ResourceVolcanoVgpuMem    v1.ResourceName = "volcano.sh/vgpu-memory"
	ResourceVolcanoVgpuCores  v1.ResourceName = "volcano.sh/vgpu-cores"
	VirtualGpuOFF                             = "off"

	ModelType       = "model"
	PromptToken     = "输入 Token计费"
	CompletionToken = "输出 Token计费"

	Public = "public" // 公共

	StopReasonRecycle     = "Recycle"
	StopReasonRecycleText = "被回收"
)

type Uid struct {
	Uid string `validate:"required"`
}

type Uuid struct {
	Uuid string `validate:"required,uuid"`
}

type WorkspaceName struct {
	WorkspaceName string `validate:"required"`
}

type ProjectName struct {
	// WorkspaceName string `validate:"required"`
	ProjectName string `validate:"required"`
}
