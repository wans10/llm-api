package common

import "strings"

var (
	// OpenAIResponseOnlyModels is a list of models that are only available for OpenAI responses.
	OpenAIResponseOnlyModels = []string{
		"gpt-5.4-pro",
		"gpt-5.2-pro",
		"gpt-5-pro",
		"gpt-5.3-codex",
		"gpt-5.2-codex",
		"gpt-5.1-codex",
		"gpt-5.1-codex-max",
		"gpt-5.1-codex-mini",
		"gpt-5-codex",
		"o3-pro",
		"o1-pro",
		"o3-deep-research",
		"o4-mini-deep-research",
	}
	// OpenAIRealtimeModels 定义适用于 OpenAI Realtime 响应的模型列表。--LLM Hub
	OpenAIRealtimeModels = []string{
		"gpt-realtime",
		"gpt-realtime-mini",
		"gpt-4o-realtime-preview",
		"gpt-4o-mini-realtime-preview",
	}
	// ImageGenerationModels 定义适用于 OpenAI ImageGeneration 响应的模型列表。--LLM Hub
	ImageGenerationModels = []string{
		"gpt-image-2",
		"gpt-image-1.5",
		"gpt-image-1",
		"gpt-image-1-mini",
		"dall-e-3",
		"dall-e-2",
		"prefix:imagen-",
		"flux-",
		"flux.1-",
	}
	OpenAITextModels = []string{
		"gpt-",
		"o1",
		"o3",
		"o4",
		"chatgpt",
	}
)

func IsOpenAIResponseOnlyModel(modelName string) bool {
	for _, m := range OpenAIResponseOnlyModels {
		if strings.Contains(modelName, m) {
			return true
		}
	}
	return false
}

// IsOpenAIRealtimeModel 添加 OpenAI Realtime 端点支持--LLM Hub
func IsOpenAIRealtimeModel(modelName string) bool {
	for _, m := range OpenAIRealtimeModels {
		if strings.Contains(modelName, m) {
			return true
		}
	}
	return false
}

func IsImageGenerationModel(modelName string) bool {
	modelName = strings.ToLower(modelName)
	for _, m := range ImageGenerationModels {
		if strings.Contains(modelName, m) {
			return true
		}
		if strings.HasPrefix(m, "prefix:") && strings.HasPrefix(modelName, strings.TrimPrefix(m, "prefix:")) {
			return true
		}
	}
	return false
}

func IsOpenAITextModel(modelName string) bool {
	modelName = strings.ToLower(modelName)
	for _, m := range OpenAITextModels {
		if strings.Contains(modelName, m) {
			return true
		}
	}
	return false
}
