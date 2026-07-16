package gemini

import (
	"encoding/base64"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	taskcommon "github.com/QuantumNous/new-api/relay/channel/task/taskcommon"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
)

func TestGeminiOmniFlashBillingEndToEnd_TokensUsage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 1. 保存当前的运营价格比例配置，测试结束后还原
	savedModelPrices := ratio_setting.ModelPrice2JSONString()
	savedModelRatios := ratio_setting.ModelRatio2JSONString()
	savedCompletionRatios := ratio_setting.CompletionRatio2JSONString()
	savedGroupRatios := ratio_setting.GroupRatio2JSONString()
	t.Cleanup(func() {
		_ = ratio_setting.UpdateModelPriceByJSONString(savedModelPrices)
		_ = ratio_setting.UpdateModelRatioByJSONString(savedModelRatios)
		_ = ratio_setting.UpdateCompletionRatioByJSONString(savedCompletionRatios)
		_ = ratio_setting.UpdateGroupRatioByJSONString(savedGroupRatios)
	})

	// 清空模型价格配置，配置模型输入与补全比率，使其走按量计费
	modelPrices, err := common.Marshal(map[string]float64{})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(string(modelPrices)))

	modelRatios, err := common.Marshal(map[string]float64{
		"gemini-omni-flash-preview": 0.75,
	})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(string(modelRatios)))

	completionRatios, err := common.Marshal(map[string]float64{
		"gemini-omni-flash-preview": 11.666667,
	})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateCompletionRatioByJSONString(string(completionRatios)))

	groupRatios, err := common.Marshal(map[string]float64{
		"default": 1.0,
	})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateGroupRatioByJSONString(string(groupRatios)))

	// 2. 第一阶段：提交阶段的预扣款（EstimateBilling）
	reqObj := relaycommon.TaskSubmitReq{
		Model: "gemini-omni-flash-preview",
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("task_request", reqObj)

	info := &relaycommon.RelayInfo{
		OriginModelName: "gemini-omni-flash-preview",
		UserGroup:       "default",
		UsingGroup:      "default",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-omni-flash-preview",
		},
	}
	info.SetEstimatePromptTokens(62) // 模拟提交时计算的 prompt token 数

	adaptor := &TaskAdaptor{}
	adaptor.Init(info)

	// 获取基础价格，并初始化 info.PriceData
	priceData, err := helper.ModelPriceHelperPerCall(c, info)
	require.NoError(t, err)
	require.Equal(t, 11.666667, priceData.CompletionRatio)
	info.PriceData = priceData

	// 计算预扣时长
	otherRatios := adaptor.EstimateBilling(c, info)
	require.NotNil(t, otherRatios)
	require.Equal(t, float64(10), otherRatios["seconds"])

	for k, v := range otherRatios {
		info.PriceData.AddOtherRatio(k, v)
	}

	// 预期的预扣额度（使用 token 估算公式）：
	// targetQuota = (promptTokens + completionTokens * completionRatio) * modelRatio * groupRatio
	// targetQuota = (62 + (10 * 5792) * 11.666667) * 0.75 * 1.0 = 506,846 quota units
	// EstimateBilling 将 info.PriceData.Quota 设为 targetQuota / 10 = 50684
	// 经 info.PriceData.ApplyOtherRatiosToFloat 乘以 10 后为 506840
	expectedPreConsumeQuota := 506840
	preConsumedQuotaFloat := info.PriceData.ApplyOtherRatiosToFloat(float64(info.PriceData.Quota))
	preConsumedQuota, _ := common.QuotaFromFloatChecked(preConsumedQuotaFloat)
	assert.Equal(t, expectedPreConsumeQuota, preConsumedQuota)

	// 3. 第二阶段：任务完成时的差额结算（AdjustBillingOnComplete）
	// 模拟写入数据库的任务及 BillingContext
	task := &model.Task{
		TaskID: "task_test_123",
		Quota:  preConsumedQuota,
		Properties: model.Properties{
			OriginModelName: "gemini-omni-flash-preview",
		},
		PrivateData: model.TaskPrivateData{
			BillingContext: &model.TaskBillingContext{
				ModelPrice:      info.PriceData.ModelPrice,
				GroupRatio:      info.PriceData.GroupRatioInfo.GroupRatio,
				ModelRatio:      info.PriceData.ModelRatio,
				CompletionRatio: info.PriceData.CompletionRatio,
				PromptTokens:    info.GetEstimatePromptTokens(), // 将提交时估算或计算的真实 prompt tokens 保存到上下文
				OtherRatios:     info.PriceData.OtherRatios(),
				OriginModelName: info.OriginModelName,
				PerCallBilling:  false,
			},
		},
	}

	// 模拟从 Google Interactions 响应中提取的 usage 字段数据：
	// total_input_tokens=62, total_output_tokens=57920, total_thought_tokens=148
	taskResult := &relaycommon.TaskInfo{
		PromptTokens:     62,
		CompletionTokens: 57920,
		ThoughtTokens:    148,
		TotalTokens:      58130,
	}

	// 运行 AdjustBillingOnComplete 重新计算结算额度
	actualQuota := AdjustBillingOnComplete(task, taskResult)

	// 预期结算额度计算:
	// quota = (promptTokens + (completionTokens + thoughtTokens) * completionRatio) * modelRatio * groupRatio
	// quota = (62 + (57920 + 148) * 11.666667) * 0.75 * 1.0
	//       = (62 + 58068 * 11.666667) * 0.75
	//       = (62 + 677460.019396) * 0.75
	//       = 677522.019396 * 0.75
	//       = 508141.514547 => 截断取整 508141 quota units
	expectedFinalQuota := 508141
	assert.Equal(t, expectedFinalQuota, actualQuota)
}

func TestGeminiOmniFlashBillingEndToEnd_FallbackMvhd(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 1. 保存当前的运营价格比例配置，测试结束后还原
	savedModelPrices := ratio_setting.ModelPrice2JSONString()
	savedModelRatios := ratio_setting.ModelRatio2JSONString()
	savedCompletionRatios := ratio_setting.CompletionRatio2JSONString()
	savedGroupRatios := ratio_setting.GroupRatio2JSONString()
	t.Cleanup(func() {
		_ = ratio_setting.UpdateModelPriceByJSONString(savedModelPrices)
		_ = ratio_setting.UpdateModelRatioByJSONString(savedModelRatios)
		_ = ratio_setting.UpdateCompletionRatioByJSONString(savedCompletionRatios)
		_ = ratio_setting.UpdateGroupRatioByJSONString(savedGroupRatios)
	})

	// 清空模型价格配置，配置模型输入与补全比率，使其走按量计费
	modelPrices, err := common.Marshal(map[string]float64{})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(string(modelPrices)))

	modelRatios, err := common.Marshal(map[string]float64{
		"gemini-omni-flash-preview": 0.75,
	})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(string(modelRatios)))

	completionRatios, err := common.Marshal(map[string]float64{
		"gemini-omni-flash-preview": 11.666667,
	})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateCompletionRatioByJSONString(string(completionRatios)))

	groupRatios, err := common.Marshal(map[string]float64{
		"default": 1.0,
	})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateGroupRatioByJSONString(string(groupRatios)))

	// 2. 第一阶段：提交阶段的预扣款（EstimateBilling）
	reqObj := relaycommon.TaskSubmitReq{
		Model: "gemini-omni-flash-preview",
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("task_request", reqObj)

	info := &relaycommon.RelayInfo{
		OriginModelName: "gemini-omni-flash-preview",
		UserGroup:       "default",
		UsingGroup:      "default",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-omni-flash-preview",
		},
	}
	info.SetEstimatePromptTokens(62) // 模拟提交时估算的 prompt token 数

	adaptor := &TaskAdaptor{}
	adaptor.Init(info)

	// 获取基础价格，并初始化 info.PriceData
	priceData, err := helper.ModelPriceHelperPerCall(c, info)
	require.NoError(t, err)
	info.PriceData = priceData

	// 计算预扣时长
	otherRatios := adaptor.EstimateBilling(c, info)
	require.NotNil(t, otherRatios)
	require.Equal(t, float64(10), otherRatios["seconds"])

	for k, v := range otherRatios {
		info.PriceData.AddOtherRatio(k, v)
	}

	// 预期的预扣额度: 506,840 quota units
	expectedPreConsumeQuota := 506840
	preConsumedQuotaFloat := info.PriceData.ApplyOtherRatiosToFloat(float64(info.PriceData.Quota))
	preConsumedQuota, _ := common.QuotaFromFloatChecked(preConsumedQuotaFloat)
	assert.Equal(t, expectedPreConsumeQuota, preConsumedQuota)

	// 3. 第二阶段：任务完成时的差额结算（AdjustBillingOnComplete）
	// 模拟写入数据库的任务及 BillingContext
	task := &model.Task{
		TaskID: "task_test_123",
		Quota:  preConsumedQuota,
		Properties: model.Properties{
			OriginModelName: "gemini-omni-flash-preview",
		},
		PrivateData: model.TaskPrivateData{
			BillingContext: &model.TaskBillingContext{
				ModelPrice:      info.PriceData.ModelPrice,
				GroupRatio:      info.PriceData.GroupRatioInfo.GroupRatio,
				ModelRatio:      info.PriceData.ModelRatio,
				CompletionRatio: info.PriceData.CompletionRatio,
				PromptTokens:    info.GetEstimatePromptTokens(), // 传入提交时估算得到的真实 prompt tokens
				OtherRatios:     info.PriceData.OtherRatios(),
				OriginModelName: info.OriginModelName,
				PerCallBilling:  false,
			},
		},
	}

	// 构造时长为 5.0 秒 of MP4 极简二进制流以供 AdjustBillingOnComplete 提取
	mvhdPayload := []byte{
		0, 0, 0, 28, // mvhd size: 28 bytes
		'm', 'v', 'h', 'd',
		0, 0, 0, 0, // version 0, flags 0
		0, 0, 0, 0, // creation time
		0, 0, 0, 0, // modification time
		0, 0, 3, 232, // timescale: 1000 (1000 Hz)
		0, 0, 19, 136, // duration: 5000 (5000 / 1000 = 5 seconds)
	}
	moovBox := []byte{
		0, 0, 0, 36, // moov size: 8 + 28 = 36 bytes
		'm', 'o', 'o', 'v',
	}
	moovBox = append(moovBox, mvhdPayload...)

	base64Video := base64.StdEncoding.EncodeToString(moovBox)
	// 未返回 PromptTokens 与 CompletionTokens，促使触发 fallback mvhd 二进制解析路径
	taskResult := &relaycommon.TaskInfo{
		Url: "data:video/mp4;base64," + base64Video,
	}

	// 运行 AdjustBillingOnComplete 重新计算结算额度
	actualQuota := AdjustBillingOnComplete(task, taskResult)

	// 预期结算额度（时换算为 estimated completionTokens = 5 * 5792 = 28960）：
	// quota = (62 + 28960 * 11.666667) * 0.75 * 1.0 = 253,446 quota units
	expectedFinalQuota := 253446
	assert.Equal(t, expectedFinalQuota, actualQuota)
}

func TestGeminiOmniFlashPreConsume_RelayTaskFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 1. 保存配置并设置测试环境运营价格
	savedModelPrices := ratio_setting.ModelPrice2JSONString()
	savedModelRatios := ratio_setting.ModelRatio2JSONString()
	savedCompletionRatios := ratio_setting.CompletionRatio2JSONString()
	savedGroupRatios := ratio_setting.GroupRatio2JSONString()
	t.Cleanup(func() {
		_ = ratio_setting.UpdateModelPriceByJSONString(savedModelPrices)
		_ = ratio_setting.UpdateModelRatioByJSONString(savedModelRatios)
		_ = ratio_setting.UpdateCompletionRatioByJSONString(savedCompletionRatios)
		_ = ratio_setting.UpdateGroupRatioByJSONString(savedGroupRatios)
	})

	// 走 ModelRatio 按量计费形式
	modelPrices, err := common.Marshal(map[string]float64{})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(string(modelPrices)))

	modelRatios, err := common.Marshal(map[string]float64{
		"gemini-omni-flash-preview": 0.75,
	})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(string(modelRatios)))

	completionRatios, err := common.Marshal(map[string]float64{
		"gemini-omni-flash-preview": 11.666667,
	})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateCompletionRatioByJSONString(string(completionRatios)))

	groupRatios, err := common.Marshal(map[string]float64{
		"default": 1.0,
	})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateGroupRatioByJSONString(string(groupRatios)))

	// 2. 初始化 RelayInfo 与 gin.Context
	reqObj := relaycommon.TaskSubmitReq{
		Model: "gemini-omni-flash-preview",
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("task_request", reqObj)

	info := &relaycommon.RelayInfo{
		OriginModelName: "gemini-omni-flash-preview",
		UserGroup:       "default",
		UsingGroup:      "default",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-omni-flash-preview",
		},
	}
	info.SetEstimatePromptTokens(62)

	adaptor := &TaskAdaptor{}
	adaptor.Init(info)

	// 模拟 relay_task.go 完整预扣流程：
	// 4. 调用 ModelPriceHelperPerCall
	priceData, err := helper.ModelPriceHelperPerCall(c, info)
	require.NoError(t, err)
	info.PriceData = priceData

	// 5. 计费估算，从 adaptor 获取估算比率并添加到 PriceData
	estimatedRatios := adaptor.EstimateBilling(c, info)
	require.NotNil(t, estimatedRatios)
	for k, v := range estimatedRatios {
		info.PriceData.AddOtherRatio(k, v)
	}

	// 6. 模拟 relay_task.go 最后的 Ratio 乘积应用与预扣款赋值
	quotaWithRatios := info.PriceData.ApplyOtherRatiosToFloat(float64(info.PriceData.Quota))
	quota, clamp := common.QuotaFromFloatChecked(quotaWithRatios)
	info.PriceData.Quota = quota
	require.Nil(t, clamp)

	// 验证经由先除后乘转换后的 pre-consume quota 与标准预期值完全一致
	// targetQuota = (62 + 57920 * 11.666667) * 0.75 * 1.0 = 506846
	// 预扣先除10所得 base Quota = 50684. 乘回 10.0 => 506840
	assert.Equal(t, 506840, info.PriceData.Quota)
}

func setupBillingTestDB(t *testing.T) func() {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Task{}))
	old := model.DB
	model.DB = db
	return func() { model.DB = old }
}

func TestGetPreviousInteractionID(t *testing.T) {
	teardown := setupBillingTestDB(t)
	defer teardown()

	// Case 1: info.OriginTaskID has no "task_" prefix (direct base64-encoded upstream ID)
	rawUpstreamID := "interactions/video-12345"
	encodedUpstreamID := taskcommon.EncodeLocalTaskID(rawUpstreamID)
	infoDirect := &relaycommon.RelayInfo{
		TaskRelayInfo: &relaycommon.TaskRelayInfo{
			OriginTaskID: encodedUpstreamID,
		},
	}
	assert.Equal(t, rawUpstreamID, GetPreviousInteractionID(infoDirect), "Should decode direct upstream ID when no task_ prefix is present")

	// Case 2: info.OriginTaskID has "task_" prefix (local public ID)
	localTaskID := "task_1234567890abcdef1234567890abcdef"
	infoLocal := &relaycommon.RelayInfo{
		TaskRelayInfo: &relaycommon.TaskRelayInfo{
			OriginTaskID: localTaskID,
		},
	}
	infoLocal.UserId = 100

	// First, if task doesn't exist in DB, it should return empty
	assert.Empty(t, GetPreviousInteractionID(infoLocal), "Should return empty when local task ID is not in DB")

	// Now insert the task referencing that channel in GORM DB
	dbTask := &model.Task{
		TaskID: localTaskID,
		UserId: 100,
		Status: model.TaskStatusSuccess,
	}
	dbTask.PrivateData.UpstreamTaskID = encodedUpstreamID
	require.NoError(t, model.DB.Create(dbTask).Error)

	// Now it should fetch from DB, decode UpstreamTaskID, and return it
	assert.Equal(t, rawUpstreamID, GetPreviousInteractionID(infoLocal), "Should fetch task from DB and decode its UpstreamTaskID when task_ prefix is present")
}
