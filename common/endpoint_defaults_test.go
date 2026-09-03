package common

import (
	"testing"

	"github.com/QuantumNous/new-api/constant"
	"github.com/stretchr/testify/require"
)

func TestGetDefaultEndpointInfoOpenAIVideo(t *testing.T) {
	info, ok := GetDefaultEndpointInfo(constant.EndpointTypeOpenAIVideo)

	require.True(t, ok)
	require.Equal(t, EndpointInfo{Path: "/v1/video/generations", Method: "POST"}, info)
}
