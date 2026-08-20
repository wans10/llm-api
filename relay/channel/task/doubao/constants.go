package doubao

import (
	"strings"

	"github.com/QuantumNous/new-api/constant"
)

var ModelList = []string{
	"doubao-seedance-1-0-pro-250528",
	"doubao-seedance-1-0-lite-t2v",
	"doubao-seedance-1-0-lite-i2v",
	"doubao-seedance-1-5-pro-251215",
	"doubao-seedance-2-0-260128",
	"doubao-seedance-2-0-fast-260128",
	"doubao-seedance-2-0-mini-260615",
	"doubao-seedance-2-5-260628",
}

var ChannelName = "doubao-video"

// videoPriceKey 价格表的键：输出分辨率档（is1080p/is4k 均为 false 即 480p/720p 基准档）、输入是否含视频。
type videoPriceKey struct {
	is1080p  bool
	is4k     bool
	hasVideo bool
}

// videoPriceTable 各模型在不同 (输出分辨率档, 是否含视频输入) 下的单价（元/百万 token）。
// 其中零值键 {480p/720p, 不含视频} 为基准价，等于管理员应配置的 ModelRatio；
// 计费时取 实际单价/基准价 作为 OtherRatio。
// 键为火山方舟官方完整 model ID。用户常通过渠道模型映射用简称（带点，如 doubao-seedance-2.0）
// 调用，故 videoPriceAliases 额外声明简称，使计费/展示对两种命名都能命中。
var videoPriceTable = map[string]map[videoPriceKey]float64{
	"doubao-seedance-2-0-260128": {
		{hasVideo: false}:                46.0,
		{hasVideo: true}:                 28.0,
		{is1080p: true, hasVideo: false}: 51.0,
		{is1080p: true, hasVideo: true}:  31.0,
		{is4k: true, hasVideo: false}:    26.0,
		{is4k: true, hasVideo: true}:     16.0,
	},
	"doubao-seedance-2-0-fast-260128": {
		{hasVideo: false}: 37.0,
		{hasVideo: true}:  22.0,
	},
	"doubao-seedance-2-0-mini-260615": {
		{hasVideo: false}: 23.0,
		{hasVideo: true}:  14.0,
	},
	"doubao-seedance-2-5-260628": {
		{hasVideo: false}:                70.0,
		{hasVideo: true}:                 42.0,
		{is1080p: true, hasVideo: false}: 77.0,
		{is1080p: true, hasVideo: true}:  46.0,
	},
}

// videoPriceAliases 官方简称 -> videoPriceTable 完整 ID 键。简称是稳定的公开产品名，
// 也是前端展示与客户端调用最常见的名字（经渠道模型映射转成完整 ID 上游）。
var videoPriceAliases = map[string]string{
	"doubao-seedance-2.0":      "doubao-seedance-2-0-260128",
	"doubao-seedance-2.0-fast": "doubao-seedance-2-0-fast-260128",
	"doubao-seedance-2.0-mini": "doubao-seedance-2-0-mini-260615",
	"doubao-seedance-2.5":      "doubao-seedance-2-5-260628",
}

// resolveVideoPriceModel 将模型名（可能是简称）解析为 videoPriceTable 的完整 ID 键。
func resolveVideoPriceModel(modelName string) string {
	if canonical, ok := videoPriceAliases[modelName]; ok {
		return canonical
	}
	return modelName
}

// GetVideoInputRatio 返回指定模型在给定输出分辨率/是否含视频输入下，相对基准价的计费倍率。
// 第二个返回值表示该模型是否配置了价格表；倍率为 1.0 时调用方可忽略该 OtherRatio。
func GetVideoInputRatio(modelName, resolution string, hasVideo bool) (float64, bool) {
	prices, ok := videoPriceTable[resolveVideoPriceModel(modelName)]
	base := prices[videoPriceKey{}] // 零值键 = {480p/720p, 不含视频} 基准价
	if !ok || base <= 0 {
		return 0, false
	}
	res := strings.ToLower(strings.TrimSpace(resolution))
	price, ok := prices[videoPriceKey{is1080p: res == "1080p", is4k: res == "4k", hasVideo: hasVideo}]
	if !ok {
		// 未配置的组合（如 fast 无 1080p/4k，上游会自行报错）按基准价计费即可。
		return 1.0, true
	}
	return price / base, true
}

// videoResolutionRows 定义分辨率定价矩阵的行顺序与展示标签，键映射到 videoPriceKey 的分辨率档。
var videoResolutionRows = []struct {
	label   string
	is1080p bool
	is4k    bool
}{
	{"480P/720P", false, false},
	{"1080P", true, false},
	{"4K", false, true},
}

// init 将 videoPriceTable（元/百万 token 绝对单价）换算为相对基准档的倍率，注册进
// constant 注册表供定价展示读取。videoPriceTable 仍是计费的唯一真源，此处仅派生展示数据。
// 每个模型同时以完整 ID 与其简称（videoPriceAliases）注册，展示侧无论用哪种名字都命中。
func init() {
	// 预先反转别名：完整 ID -> 简称列表。
	aliasesByCanonical := make(map[string][]string, len(videoPriceAliases))
	for alias, canonical := range videoPriceAliases {
		aliasesByCanonical[canonical] = append(aliasesByCanonical[canonical], alias)
	}

	for modelName, prices := range videoPriceTable {
		base := prices[videoPriceKey{}]
		if base <= 0 {
			continue
		}
		var table constant.VideoPriceTable
		for _, r := range videoResolutionRows {
			noVid, okNo := prices[videoPriceKey{is1080p: r.is1080p, is4k: r.is4k, hasVideo: false}]
			hasVid, okYes := prices[videoPriceKey{is1080p: r.is1080p, is4k: r.is4k, hasVideo: true}]
			if !okNo && !okYes {
				continue // 该档两列均未配置（如 fast/mini 无 1080p/4k）则跳过整行。
			}
			row := constant.VideoPriceRow{Resolution: r.label}
			if okNo {
				row.NoVideoMultiplier = noVid / base
			}
			if okYes {
				row.HasVideoMultiplier = hasVid / base
			}
			table.Rows = append(table.Rows, row)
		}
		if len(table.Rows) == 0 {
			continue
		}
		constant.RegisterVideoPriceTable(modelName, table)
		for _, alias := range aliasesByCanonical[modelName] {
			constant.RegisterVideoPriceTable(alias, table)
		}
	}
}
