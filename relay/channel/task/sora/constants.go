package sora

import "github.com/QuantumNous/new-api/constant"

var ModelList = []string{
	"sora-2",
	"sora-2-pro",
}

var ChannelName = "sora"

// soraSecondPriceRows 各模型分辨率档倍率，相对 720p 基准价（defaultModelPrice 中的值）。
// sora-2:     仅支持 720p（$0.10/s）
// sora-2-pro: 720p=$0.30/s, 1024p=$0.50/s(×1.6667), 1080p=$0.70/s(×2.3333)
var soraSecondPriceRows = map[string][]constant.VideoSecondPriceRow{
	"sora-2": {
		{Resolution: "720p", Multiplier: 1.0},
	},
	"sora-2-pro": {
		{Resolution: "720p",  Multiplier: 1.0},
		{Resolution: "1024p", Multiplier: 1.666667},
		{Resolution: "1080p", Multiplier: 2.333333},
	},
}

func init() {
	for modelName, rows := range soraSecondPriceRows {
		constant.RegisterVideoSecondPriceTable(modelName, constant.VideoSecondPriceTable{Rows: rows})
	}
}
