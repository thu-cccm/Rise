package biz

import (
	"context"
	"fmt"
	"strings"
)

var (
	vllmPromptStartParams = map[string]interface{}{
		"--trust-remote-code":      true,
		"--enable-prefix-caching":  true,
		"--disable-log-requests":   true,
		"--gpu-memory-utilization": 0.8,
		"--max-model-len":          8192,
	}
	sglangPromptStartParams = map[string]interface{}{
		"--trust-remote-code": true,
		"--host":              "0.0.0.0",
		"--show-time-cost":    true,
		"--enable-metrics":    true,
		"--context-length":    8192,
	}
)

type InferenceEngineArgsBuiderManager struct {
	builders map[string]InferenceEngineArgsBuider
}

func NewInferenceEngineArgsBuiderManager() *InferenceEngineArgsBuiderManager {
	return &InferenceEngineArgsBuiderManager{
		builders: map[string]InferenceEngineArgsBuider{
			InferenceEngineVLLM: &VLLMArgsBuider{
				commonArgsBuider: &CommonArgsBuider{},
			},
			InferenceEngineSGLang: &SGlangArgsBuider{
				commonArgsBuider: &CommonArgsBuider{},
			},
			InferenceEngineMindIE: &MindIEArgsBuider{
				commonArgsBuider: &CommonArgsBuider{},
			},
		},
	}
}

func (m *InferenceEngineArgsBuiderManager) Get(name string) InferenceEngineArgsBuider {
	return m.builders[name]
}

type InferenceEngineArgsBuider interface {
	Build(ctx context.Context, customArgs []string, inference *Inference, flavor *Flavor, model *Model) ([]string, error)
}

type VLLMArgsBuider struct {
	commonArgsBuider *CommonArgsBuider
}

func (b *VLLMArgsBuider) Build(
	ctx context.Context,
	customArgs []string,
	inference *Inference,
	flavor *Flavor,
	model *Model,
) ([]string, error) {
	requiredParams := map[string]interface{}{
		"--model":             model.Path,
		"--served-model-name": buildModelName(inference.Namespace, inference.TaskName),
		"--root-path":         fmt.Sprintf("/model-api/%s", inference.Name),
		"--port":              model.Port,
	}
	if strings.HasSuffix(flavor.Type, "_gpu") {
		requiredParams["-tp"] = flavor.GpuFlavorInfo.VgpuCount
	}
	return b.commonArgsBuider.Build(ctx, requiredParams, customArgs, inference, flavor, model)
}

type SGlangArgsBuider struct {
	commonArgsBuider *CommonArgsBuider
}

func (b *SGlangArgsBuider) Build(
	ctx context.Context,
	customArgs []string,
	inference *Inference,
	flavor *Flavor,
	model *Model,
) ([]string, error) {
	requiredParams := map[string]interface{}{
		"--model-path":        model.Path,
		"--served-model-name": buildModelName(inference.Namespace, inference.TaskName),
		"--host":              "0.0.0.0",
		"--port":              model.Port,
		"--enable-metrics":    true,
	}
	if strings.HasSuffix(flavor.Type, "_gpu") {
		requiredParams["--tp"] = flavor.GpuFlavorInfo.VgpuCount
	}
	return b.commonArgsBuider.Build(ctx, requiredParams, customArgs, inference, flavor, model)
}

type CommonArgsBuider struct{}

func (b *CommonArgsBuider) Build(ctx context.Context, requiredParams map[string]interface{}, customArgs []string, inference *Inference, flavor *Flavor, model *Model) ([]string, error) {
	args := make([]string, 0, len(customArgs)+len(requiredParams)*2)
	processedParams := make(map[string]bool)

	for i := 0; i < len(customArgs); i++ {
		arg := customArgs[i]
		args = append(args, arg)
		processedParams[arg] = true
		// 如果下一个不是flag，则作为当前flag的值
		if strings.HasPrefix(arg, "-") && i+1 < len(customArgs) && !strings.HasPrefix(customArgs[i+1], "-") {
			i++
			args = append(args, customArgs[i])
		}
	}

	for param, value := range requiredParams {
		if !processedParams[param] {
			args = append(args, param)
			if _, isBool := value.(bool); !isBool {
				args = append(args, fmt.Sprintf("%v", value))
			}
		}
	}
	return args, nil
}

type MindIEArgsBuider struct {
	commonArgsBuider *CommonArgsBuider
}

func (b *MindIEArgsBuider) Build(
	ctx context.Context,
	customArgs []string,
	inference *Inference,
	flavor *Flavor,
	model *Model,
) ([]string, error) {
	worldSize := int64(1)
	if strings.HasSuffix(flavor.Type, "_gpu") {
		worldSize = flavor.GpuFlavorInfo.VgpuCount
	}
	requiredParams := map[string]interface{}{
		"--model-name":        buildModelName(inference.Namespace, inference.TaskName),
		"--model-weight-path": model.Path,
		"--world-size":        worldSize,
	}
	return b.commonArgsBuider.Build(ctx, requiredParams, customArgs, inference, flavor, model)
}
