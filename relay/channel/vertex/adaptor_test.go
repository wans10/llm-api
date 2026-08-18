package vertex

import (
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/gin-gonic/gin"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVertexEmbeddingRequestConversion(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	adaptor := &Adaptor{}
	info := &common.RelayInfo{
		OriginModelName: "gemini-embedding-2",
		RelayMode:       constant.RelayModeEmbeddings,
		ChannelMeta: &common.ChannelMeta{
			UpstreamModelName: "gemini-embedding-2",
		},
	}
	adaptor.Init(info)
	require.Equal(t, RequestModeGemini, adaptor.RequestMode)

	req := dto.EmbeddingRequest{
		Model:      "gemini-embedding-2",
		Input:      "Hello world",
		Dimensions: lo.ToPtr(768),
	}

	converted, err := adaptor.ConvertEmbeddingRequest(c, info, req)
	require.NoError(t, err)
	require.NotNil(t, converted)
	require.True(t, info.IsGeminiBatchEmbedding)

	convertedMap, ok := converted.(map[string]interface{})
	require.True(t, ok)
	requests, ok := convertedMap["requests"].([]map[string]interface{})
	require.True(t, ok)
	require.Len(t, requests, 1)

	assert.Equal(t, "models/gemini-embedding-2", requests[0]["model"])
	assert.Equal(t, 768, requests[0]["outputDimensionality"])
	content, ok := requests[0]["content"].(dto.GeminiChatContent)
	require.True(t, ok)
	require.Len(t, content.Parts, 1)
	assert.Equal(t, "Hello world", content.Parts[0].Text)
}

func TestVertexEmbeddingURLBuilding(t *testing.T) {
	adaptor := &Adaptor{
		RequestMode: RequestModeGemini,
	}

	tests := []struct {
		name        string
		relayInfo   *common.RelayInfo
		expectedURL string
	}{
		{
			name: "openai_embeddings_format_service_account",
			relayInfo: &common.RelayInfo{
				OriginModelName:        "gemini-embedding-2",
				RelayMode:              constant.RelayModeEmbeddings,
				IsGeminiBatchEmbedding: true,
				ChannelMeta: &common.ChannelMeta{
					UpstreamModelName: "gemini-embedding-2",
					ApiKey:            `{"project_id":"my-project"}`,
					ApiVersion:        "global",
				},
			},
			expectedURL: "https://aiplatform.googleapis.com/v1/projects/my-project/locations/global/publishers/google/models/gemini-embedding-2:batchEmbedContents",
		},
		{
			name: "openai_embeddings_format_regional",
			relayInfo: &common.RelayInfo{
				OriginModelName:        "gemini-embedding-2",
				RelayMode:              constant.RelayModeEmbeddings,
				IsGeminiBatchEmbedding: true,
				ChannelMeta: &common.ChannelMeta{
					UpstreamModelName: "gemini-embedding-2",
					ApiKey:            `{"project_id":"my-project"}`,
					ApiVersion:        "us-central1",
				},
			},
			expectedURL: "https://us-central1-aiplatform.googleapis.com/v1/projects/my-project/locations/us-central1/publishers/google/models/gemini-embedding-2:batchEmbedContents",
		},
		{
			name: "gemini_native_single_embed",
			relayInfo: &common.RelayInfo{
				OriginModelName: "gemini-embedding-2",
				RelayMode:       constant.RelayModeGemini,
				RequestURLPath:  "/v1beta/models/gemini-embedding-2:embedContent",
				ChannelMeta: &common.ChannelMeta{
					UpstreamModelName: "gemini-embedding-2",
					ApiKey:            `{"project_id":"my-project"}`,
					ApiVersion:        "global",
				},
			},
			expectedURL: "https://aiplatform.googleapis.com/v1/projects/my-project/locations/global/publishers/google/models/gemini-embedding-2:embedContent",
		},
		{
			name: "gemini_native_batch_embed",
			relayInfo: &common.RelayInfo{
				OriginModelName:        "gemini-embedding-2",
				RelayMode:              constant.RelayModeGemini,
				RequestURLPath:         "/v1beta/models/gemini-embedding-2:batchEmbedContents",
				IsGeminiBatchEmbedding: true,
				ChannelMeta: &common.ChannelMeta{
					UpstreamModelName: "gemini-embedding-2",
					ApiKey:            `{"project_id":"my-project"}`,
					ApiVersion:        "global",
				},
			},
			expectedURL: "https://aiplatform.googleapis.com/v1/projects/my-project/locations/global/publishers/google/models/gemini-embedding-2:batchEmbedContents",
		},
		{
			name: "api_key_auth_embedding",
			relayInfo: &common.RelayInfo{
				OriginModelName:        "gemini-embedding-2",
				RelayMode:              constant.RelayModeEmbeddings,
				IsGeminiBatchEmbedding: true,
				ChannelMeta: &common.ChannelMeta{
					UpstreamModelName: "gemini-embedding-2",
					ApiKey:            "AIzaSyTest",
					ApiVersion:        "global",
					ChannelOtherSettings: dto.ChannelOtherSettings{
						VertexKeyType: dto.VertexKeyTypeAPIKey,
					},
				},
			},
			expectedURL: "https://aiplatform.googleapis.com/v1/publishers/google/models/gemini-embedding-2:batchEmbedContents?key=AIzaSyTest",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url, err := adaptor.GetRequestURL(tt.relayInfo)
			require.NoError(t, err)
			assert.Equal(t, tt.expectedURL, url)
		})
	}
}
