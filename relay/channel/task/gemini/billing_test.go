package gemini

import (
	"encoding/base64"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
)

func TestGeminiOmniFlashBillingEndToEnd(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 1. 保存当前的运营价格比例配置，测试结束后还原
	savedModelPrices := ratio_setting.ModelPrice2JSONString()
	savedModelRatios := ratio_setting.ModelRatio2JSONString()
	savedGroupRatios := ratio_setting.GroupRatio2JSONString()
	t.Cleanup(func() {
		_ = ratio_setting.UpdateModelPriceByJSONString(savedModelPrices)
		_ = ratio_setting.UpdateModelRatioByJSONString(savedModelRatios)
		_ = ratio_setting.UpdateGroupRatioByJSONString(savedGroupRatios)
	})

	// 清空模型价格配置，使其走 ModelRatio 计费（按量计费）
	modelPrices, err := common.Marshal(map[string]float64{})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(string(modelPrices)))

	modelRatios, err := common.Marshal(map[string]float64{
		"gemini-omni-flash-preview": 0.75,
	})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(string(modelRatios)))

	groupRatios, err := common.Marshal(map[string]float64{
		"default": 1.0,
	})
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateGroupRatioByJSONString(string(groupRatios)))

	// 2. 第一阶段：提交阶段的预扣款（EstimateBilling）
	// 默认没有传入时长，系统会回退为预扣 10 秒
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

	adaptor := &TaskAdaptor{}
	adaptor.Init(info)

	// 计算预扣时长
	otherRatios := adaptor.EstimateBilling(c, info)
	require.NotNil(t, otherRatios)
	require.Equal(t, float64(10), otherRatios["seconds"])

	// 获取基础价格
	priceData, err := helper.ModelPriceHelperPerCall(c, info)
	require.NoError(t, err)

	for k, v := range otherRatios {
		priceData.AddOtherRatio(k, v)
	}

	// 预期的预扣额度: (modelRatio / 2) * QuotaPerUnit * groupRatio * seconds
	// 0.75 / 2 * 500000 * 1.0 * 10 = 1,875,000 quota units
	expectedPreConsumeQuota := 1875000
	preConsumedQuotaFloat := priceData.ApplyOtherRatiosToFloat(float64(priceData.Quota))
	preConsumedQuota, _ := common.QuotaFromFloatChecked(preConsumedQuotaFloat)
	assert.Equal(t, expectedPreConsumeQuota, preConsumedQuota)

	// 3. 第二阶段：任务完成时的差额结算（AdjustBillingOnComplete）
	// 模拟写入数据库的任务及 BillingContext，保留从第一阶段计算出的价格比率
	task := &model.Task{
		TaskID: "task_test_123",
		Quota:  preConsumedQuota,
		Properties: model.Properties{
			OriginModelName: "gemini-omni-flash-preview",
		},
		PrivateData: model.TaskPrivateData{
			BillingContext: &model.TaskBillingContext{
				ModelPrice:      priceData.ModelPrice,
				GroupRatio:      priceData.GroupRatioInfo.GroupRatio,
				ModelRatio:      priceData.ModelRatio,
				CompletionRatio: priceData.CompletionRatio,
				OtherRatios:     priceData.OtherRatios(),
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
	taskResult := &relaycommon.TaskInfo{
		Url: "data:video/mp4;base64," + base64Video,
	}

	// 运行 AdjustBillingOnComplete 重新计算结算额度
	actualQuota := AdjustBillingOnComplete(task, taskResult)

	// 预期结算额度: 5.0秒 * (0.75 / 2) * 500,000 * 1.0 = 937,500 quota units
	expectedFinalQuota := 937500
	assert.Equal(t, expectedFinalQuota, actualQuota)
}
