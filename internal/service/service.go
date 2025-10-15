package service

import (
	pb "nova/protos/nova/v1"

	"github.com/google/wire"
)

// ProviderSet is server providers.
var ProviderSet = wire.NewSet(
	NewDataStorageService,
	NewImageService,
	NewRegistryService,
	NewInstanceService,
	NewFlavorService,
	NewRepositoryService,
	NewQuotaService,
	NewWorkspaceService,
	NewStorageEngineService,
	NewVolcanoConfigmapService,
	NewTrainingJobService,
	NewVolcanoQueueService,
	NewSecretService,
	NewEventService,
	NewStatusConditionService,
	NewCloudShellService,
	NewRecycleService,
	NewResourcePoolService,
	NewLabelService,
	NewRecycleStrategyService,
	NewSettingService,
	NewBillingService,
	NewBillRecordService,
	NewInferenceService,
	NewAuthService,
	NewModelService,
	NewModelBillingService,
	NewProjectService,
	NewSftpUserService,
	NewPodGroupService,
)

var pbErrorInvalidUUID = pb.ErrorInvalidArgument("uuid is invalid")
