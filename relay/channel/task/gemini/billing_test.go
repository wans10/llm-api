package gemini

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVeoResolutionRatio(t *testing.T) {
	cases := []struct {
		model      string
		resolution string
		want       float64
	}{
		// 720p — always 1.0
		{"veo-3.1-generate-preview", "720p", 1.0},
		{"veo-3.1-fast-generate-preview", "720p", 1.0},
		{"veo-3.1-lite-generate-preview", "720p", 1.0},
		{"veo-3.0-generate-001", "720p", 1.0},

		// 1080p
		{"veo-3.1-generate-preview", "1080p", 1.0},     // $0.40 == $0.40
		{"veo-3.1-fast-generate-preview", "1080p", 1.2}, // $0.12 / $0.10
		{"veo-3.1-lite-generate-preview", "1080p", 1.6}, // $0.08 / $0.05
		{"veo-3.0-generate-001", "1080p", 1.0},          // no surcharge documented

		// 4K
		{"veo-3.1-generate-preview", "4k", 1.5},      // $0.60 / $0.40
		{"veo-3.1-fast-generate-preview", "4k", 3.0}, // $0.30 / $0.10
		{"veo-3.1-lite-generate-preview", "4k", 1.0}, // not supported, fallback
		{"veo-3.0-generate-001", "4k", 1.0},           // no 4K for 3.0
	}
	for _, c := range cases {
		got := VeoResolutionRatio(c.model, c.resolution)
		assert.InDeltaf(t, c.want, got, 1e-9, "VeoResolutionRatio(%q, %q)", c.model, c.resolution)
	}
}

func TestSizeToVeoResolution(t *testing.T) {
	assert.Equal(t, "720p", SizeToVeoResolution("1280x720"))
	assert.Equal(t, "1080p", SizeToVeoResolution("1920x1080"))
	assert.Equal(t, "4k", SizeToVeoResolution("3840x2160"))
	assert.Equal(t, "720p", SizeToVeoResolution(""))
}
