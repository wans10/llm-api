package dto

import (
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

type GeminiInteractionsRequest struct {
	Model                 string                 `json:"model"`
	Input                 string                 `json:"input"`
	PreviousInteractionID string                 `json:"previous_interaction_id,omitempty"`
	ResponseFormat        map[string]interface{} `json:"response_format,omitempty"`
}

func (r *GeminiInteractionsRequest) GetTokenCountMeta() *types.TokenCountMeta {
	return &types.TokenCountMeta{
		CombineText: r.Input,
		TokenType:   types.TokenTypeTokenizer,
	}
}

func (r *GeminiInteractionsRequest) IsStream(c *gin.Context) bool {
	return false
}

func (r *GeminiInteractionsRequest) SetModelName(modelName string) {
	r.Model = modelName
}
