package doubao

import (
	"testing"

	"github.com/QuantumNous/new-api/constant"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestVideoPriceTableRegistration 验证 init() 将 videoPriceTable 的绝对单价正确换算为
// 相对基准档（480P/720P，不含视频输入）的倍率并注册进 constant 注册表。
func TestVideoPriceTableRegistration(t *testing.T) {
	const eps = 1e-9

	table, ok := constant.GetVideoPriceTable("doubao-seedance-2-0-260128")
	require.True(t, ok, "seedance-2-0 应已注册")
	require.Len(t, table.Rows, 3, "seedance-2-0 应有 480P/720P、1080P、4K 三档")

	rowByRes := make(map[string]constant.VideoPriceRow, len(table.Rows))
	for _, r := range table.Rows {
		rowByRes[r.Resolution] = r
	}

	// 基准档：46/46 = 1.0，含视频 28/46。
	base := rowByRes["480P/720P"]
	assert.InDelta(t, 1.0, base.NoVideoMultiplier, eps)
	assert.InDelta(t, 28.0/46.0, base.HasVideoMultiplier, eps)

	// 1080P：51/46、31/46。
	p1080 := rowByRes["1080P"]
	assert.InDelta(t, 51.0/46.0, p1080.NoVideoMultiplier, eps)
	assert.InDelta(t, 31.0/46.0, p1080.HasVideoMultiplier, eps)

	// 4K：26/46、16/46。
	p4k := rowByRes["4K"]
	assert.InDelta(t, 26.0/46.0, p4k.NoVideoMultiplier, eps)
	assert.InDelta(t, 16.0/46.0, p4k.HasVideoMultiplier, eps)
}

// TestVideoPriceTableFastMiniSingleRow 验证 fast/mini 无 1080P/4K 档时仅注册基准行。
func TestVideoPriceTableFastMiniSingleRow(t *testing.T) {
	const eps = 1e-9

	for _, tc := range []struct {
		model   string
		hasVid  float64 // 期望的含视频倍率分子
		baseVal float64 // 基准价（分母）
	}{
		{"doubao-seedance-2-0-fast-260128", 22.0, 37.0},
		{"doubao-seedance-2-0-mini-260615", 5.6, 9.2},
	} {
		table, ok := constant.GetVideoPriceTable(tc.model)
		require.True(t, ok, "%s 应已注册", tc.model)
		require.Len(t, table.Rows, 1, "%s 应仅有基准档一行", tc.model)

		row := table.Rows[0]
		assert.Equal(t, "480P/720P", row.Resolution)
		assert.InDelta(t, 1.0, row.NoVideoMultiplier, eps)
		assert.InDelta(t, tc.hasVid/tc.baseVal, row.HasVideoMultiplier, eps)
	}
}

// TestVideoPriceTable25Registration 验证 seedance-2.5 注册了 480P/720P 和 1080P 两档。
func TestVideoPriceTable25Registration(t *testing.T) {
	const eps = 1e-9

	table, ok := constant.GetVideoPriceTable("doubao-seedance-2-5-260628")
	require.True(t, ok, "seedance-2.5 应已注册")
	require.Len(t, table.Rows, 2, "seedance-2.5 应有 480P/720P 和 1080P 两档")

	rowByRes := make(map[string]constant.VideoPriceRow, len(table.Rows))
	for _, r := range table.Rows {
		rowByRes[r.Resolution] = r
	}

	base := rowByRes["480P/720P"]
	assert.InDelta(t, 1.0, base.NoVideoMultiplier, eps)
	assert.InDelta(t, 42.0/70.0, base.HasVideoMultiplier, eps)

	p1080 := rowByRes["1080P"]
	assert.InDelta(t, 55.44/70.0, p1080.NoVideoMultiplier, eps)
	assert.InDelta(t, 33.12/70.0, p1080.HasVideoMultiplier, eps)
}

// TestGetVideoInputRatioUnchanged 确认计费真源 GetVideoInputRatio 行为不受展示派生影响。
func TestGetVideoInputRatioUnchanged(t *testing.T) {
	const eps = 1e-9

	ratio, ok := GetVideoInputRatio("doubao-seedance-2-0-260128", "1080p", false)
	require.True(t, ok)
	assert.InDelta(t, 51.0/46.0, ratio, eps)

	ratio, ok = GetVideoInputRatio("doubao-seedance-2-0-260128", "4k", true)
	require.True(t, ok)
	assert.InDelta(t, 16.0/46.0, ratio, eps)

	// 2.5
	ratio, ok = GetVideoInputRatio("doubao-seedance-2-5-260628", "1080p", true)
	require.True(t, ok)
	assert.InDelta(t, 33.12/70.0, ratio, eps)

	// 未配置模型返回 (0, false)。
	_, ok = GetVideoInputRatio("nonexistent-model", "1080p", false)
	assert.False(t, ok)
}

// TestVideoPriceAliasResolution 验证简称（渠道模型映射前的客户端名）与完整 ID 命中同一价格。
// 这是线上的关键路径：用户以 doubao-seedance-2.0 调用/展示，映射后上游用完整 ID。
func TestVideoPriceAliasResolution(t *testing.T) {
	const eps = 1e-9

	for _, alias := range []string{"doubao-seedance-2.0", "doubao-seedance-2.0-fast", "doubao-seedance-2.0-mini", "doubao-seedance-2.5"} {
		// 计费侧：简称与完整 ID 应得到相同倍率。
		canonical := resolveVideoPriceModel(alias)
		require.NotEqual(t, alias, canonical, "%s 应有别名映射", alias)

		aliasRatio, okA := GetVideoInputRatio(alias, "720p", true)
		canonRatio, okC := GetVideoInputRatio(canonical, "720p", true)
		require.True(t, okA, "简称 %s 计费应命中", alias)
		require.True(t, okC)
		assert.InDelta(t, canonRatio, aliasRatio, eps, "%s 简称与完整 ID 倍率应一致", alias)

		// 展示侧：简称与完整 ID 应注册同样的矩阵。
		aliasTable, okAT := constant.GetVideoPriceTable(alias)
		canonTable, okCT := constant.GetVideoPriceTable(canonical)
		require.True(t, okAT, "简称 %s 展示应命中", alias)
		require.True(t, okCT)
		assert.Equal(t, canonTable.Rows, aliasTable.Rows, "%s 简称与完整 ID 矩阵应一致", alias)
	}
}
