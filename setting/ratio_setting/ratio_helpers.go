package ratio_setting

// GetFinalRatios 统一获取最终计费倍率
// 如果启用分段倍率且匹配成功，返回分段倍率；否则返回默认倍率
// 返回值:
//   - modelRatio: 最终模型倍率
//   - completionRatio: 最终补全倍率
//   - usedSegmented: 是否使用了分段倍率
func GetFinalRatios(modelName string, promptTokens, completionTokens int, useSegmentedRatio bool, defaultModelRatio, defaultCompletionRatio float64) (modelRatio, completionRatio float64, usedSegmented bool) {
	// 默认使用传入的倍率
	modelRatio = defaultModelRatio
	completionRatio = defaultCompletionRatio
	usedSegmented = false

	// 如果启用分段倍率，尝试匹配规则
	if useSegmentedRatio {
		segModelRatio, segCompletionRatio, matched := EvaluateSegmentedRatio(modelName, promptTokens, completionTokens)
		if matched {
			modelRatio = segModelRatio
			completionRatio = segCompletionRatio
			usedSegmented = true
			return
		}
		// 如果分段倍率未匹配，尝试获取普通倍率作为回退
		stdModelRatio, success, _ := GetModelRatio(modelName)
		if success {
			modelRatio = stdModelRatio
			completionRatio = GetCompletionRatio(modelName)
		}
	}

	return
}

// GetFinalRatiosWithFallback 带有更灵活回退逻辑的倍率获取函数
// 如果分段倍率未匹配且无普通倍率配置，返回 noRatioFound = true
func GetFinalRatiosWithFallback(modelName string, promptTokens, completionTokens int, useSegmentedRatio bool) (modelRatio, completionRatio float64, usedSegmented bool, noRatioFound bool) {
	// 如果启用分段倍率，尝试匹配规则
	if useSegmentedRatio {
		segModelRatio, segCompletionRatio, matched := EvaluateSegmentedRatio(modelName, promptTokens, completionTokens)
		if matched {
			return segModelRatio, segCompletionRatio, true, false
		}
	}

	// 回退到普通倍率
	stdModelRatio, success, _ := GetModelRatio(modelName)
	if success {
		return stdModelRatio, GetCompletionRatio(modelName), false, false
	}

	// 无任何倍率配置
	return 0, 0, false, true
}
