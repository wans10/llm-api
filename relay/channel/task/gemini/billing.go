package gemini

import (
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

// ParseVeoDurationSeconds extracts durationSeconds from metadata.
// Returns 8 (Veo default) when not specified or invalid.
func ParseVeoDurationSeconds(metadata map[string]any) int {
	if metadata == nil {
		return 8
	}
	v, ok := metadata["durationSeconds"]
	if !ok {
		return 8
	}
	switch n := v.(type) {
	case float64:
		if int(n) > 0 {
			return int(n)
		}
	case int:
		if n > 0 {
			return n
		}
	}
	return 8
}

// ParseVeoResolution extracts resolution from metadata.
// Returns "720p" when not specified.
func ParseVeoResolution(metadata map[string]any) string {
	if metadata == nil {
		return "720p"
	}
	v, ok := metadata["resolution"]
	if !ok {
		return "720p"
	}
	if s, ok := v.(string); ok && s != "" {
		return strings.ToLower(s)
	}
	return "720p"
}

// ResolveVeoDuration returns the effective duration in seconds.
// Priority: metadata["durationSeconds"] > stdDuration > stdSeconds > default (8).
// The result is capped because it is used as a billing multiplier and the
// metadata path bypasses standard request validation.
func ResolveVeoDuration(metadata map[string]any, stdDuration int, stdSeconds string) int {
	if metadata != nil {
		if _, exists := metadata["durationSeconds"]; exists {
			if d := ParseVeoDurationSeconds(metadata); d > 0 {
				return min(d, relaycommon.MaxTaskDurationSeconds)
			}
		}
	}
	if stdDuration > 0 {
		return min(stdDuration, relaycommon.MaxTaskDurationSeconds)
	}
	if s, err := strconv.Atoi(stdSeconds); err == nil && s > 0 {
		return min(s, relaycommon.MaxTaskDurationSeconds)
	}
	return 8
}

// ResolveVeoResolution returns the effective resolution string (lowercase).
// Priority: metadata["resolution"] > SizeToVeoResolution(stdSize) > default ("720p").
func ResolveVeoResolution(metadata map[string]any, stdSize string) string {
	if metadata != nil {
		if _, exists := metadata["resolution"]; exists {
			if r := ParseVeoResolution(metadata); r != "" {
				return r
			}
		}
	}
	if stdSize != "" {
		return SizeToVeoResolution(stdSize)
	}
	return "720p"
}

// SizeToVeoResolution converts a "WxH" size string to a Veo resolution label.
func SizeToVeoResolution(size string) string {
	parts := strings.SplitN(strings.ToLower(size), "x", 2)
	if len(parts) != 2 {
		return "720p"
	}
	w, _ := strconv.Atoi(parts[0])
	h, _ := strconv.Atoi(parts[1])
	maxDim := w
	if h > maxDim {
		maxDim = h
	}
	if maxDim >= 3840 {
		return "4k"
	}
	if maxDim >= 1920 {
		return "1080p"
	}
	return "720p"
}

// SizeToVeoAspectRatio converts a "WxH" size string to a Veo aspect ratio.
func SizeToVeoAspectRatio(size string) string {
	parts := strings.SplitN(strings.ToLower(size), "x", 2)
	if len(parts) != 2 {
		return "16:9"
	}
	w, _ := strconv.Atoi(parts[0])
	h, _ := strconv.Atoi(parts[1])
	if w <= 0 || h <= 0 {
		return "16:9"
	}
	if h > w {
		return "9:16"
	}
	return "16:9"
}

// VeoResolutionRatio returns the pricing multiplier for the given resolution.
// Standard resolution (720p) returns 1.0.
// 1080p and 4K return model-specific multipliers based on Google's official pricing
// (video + audio, paid tier, per second):
//
//	veo-3.1          720p=$0.40  1080p=$0.40  4k=$0.60  → 1080p×1.0  4k×1.5
//	veo-3.1-fast     720p=$0.10  1080p=$0.12  4k=$0.30  → 1080p×1.2  4k×3.0
//	veo-3.1-lite     720p=$0.05  1080p=$0.08  4k=N/A    → 1080p×1.6  4k×1.0(fallback)
//	veo-3.0 / other  (no per-resolution surcharge documented) → 1.0
func VeoResolutionRatio(modelName, resolution string) float64 {
	switch resolution {
	case "1080p":
		if strings.Contains(modelName, "3.1-lite-generate") {
			return 1.6 // $0.08 / $0.05
		}
		if strings.Contains(modelName, "3.1-fast-generate") {
			return 1.2 // $0.12 / $0.10
		}
		return 1.0 // veo-3.1 standard: $0.40 == $0.40; veo-3.0: no surcharge
	case "4k":
		if strings.Contains(modelName, "3.1-lite-generate") {
			return 1.0 // 4K not supported by lite; upstream will error
		}
		if strings.Contains(modelName, "3.1-fast-generate") {
			return 3.0 // $0.30 / $0.10
		}
		if strings.Contains(modelName, "3.1-generate") || strings.Contains(modelName, "3.1") {
			return 1.5 // $0.60 / $0.40
		}
		return 1.0 // veo-3.0 and others: no 4K surcharge documented
	default:
		return 1.0
	}
}

// veoSecondPriceRows 各 Veo 3.1 GA 模型分辨率档倍率，相对 720p 基准（defaultModelPrice 中的值）。
// preview 版价格已过期，不注册。
// 倍率来源 Gemini API 官方定价（视频+音频，付费层，按秒）：
//
//	veo-3.1-generate-001:      720p=$0.40  1080p=$0.40  4K=$0.60
//	veo-3.1-fast-generate-001: 720p=$0.10  1080p=$0.12  4K=$0.30
//	veo-3.1-lite-generate-001: 720p=$0.05  1080p=$0.08  4K 不支持
var veoSecondPriceRows = map[string][]constant.VideoSecondPriceRow{
	"veo-3.1-generate-001": {
		{Resolution: "720p",  Multiplier: 1.0},
		{Resolution: "1080p", Multiplier: 1.0}, // $0.40 / $0.40
		{Resolution: "4K",    Multiplier: 1.5}, // $0.60 / $0.40
	},
	"veo-3.1-fast-generate-001": {
		{Resolution: "720p",  Multiplier: 1.0},
		{Resolution: "1080p", Multiplier: 1.2}, // $0.12 / $0.10
		{Resolution: "4K",    Multiplier: 3.0}, // $0.30 / $0.10
	},
	"veo-3.1-lite-generate-001": {
		{Resolution: "720p",  Multiplier: 1.0},
		{Resolution: "1080p", Multiplier: 1.6}, // $0.08 / $0.05
	},
}

func init() {
	for modelName, rows := range veoSecondPriceRows {
		constant.RegisterVideoSecondPriceTable(modelName, constant.VideoSecondPriceTable{Rows: rows})
	}
}
