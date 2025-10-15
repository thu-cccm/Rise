package manager

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewNovaNotebookManager,
	NewTrainingJobManager,
	NewVolcanoManager,
	NewNovaTensorboardManager,
	NewCloudShellManager,
	NewPodManager,
	NewNovaInferenceManager,
	NewStorageClassManager,
)
