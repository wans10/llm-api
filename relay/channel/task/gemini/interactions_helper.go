package gemini

import (
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel/task/taskcommon"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

// GetPreviousInteractionID resolves the upstream previous interaction ID.
func GetPreviousInteractionID(info *relaycommon.RelayInfo) string {
	if info == nil || info.OriginTaskID == "" {
		return ""
	}
	if !strings.HasPrefix(info.OriginTaskID, "task_") {
		if decoded, err := taskcommon.DecodeLocalTaskID(info.OriginTaskID); err == nil && decoded != "" {
			return decoded
		}
	}
	if originTask, exist, err := model.GetByTaskId(info.UserId, info.OriginTaskID); err == nil && exist && originTask != nil {
		if originTask.PrivateData.UpstreamTaskID != "" {
			// UpstreamTaskID is always stored as EncodeLocalTaskID(rawGoogleID) by both
			// Gemini (adaptor.go:162/179) and Vertex (adaptor.go:261/278) DoResponse.
			// Decode it to recover the original Google interaction/operation name.
			if decoded, err := taskcommon.DecodeLocalTaskID(originTask.PrivateData.UpstreamTaskID); err == nil && decoded != "" {
				return decoded
			}
			return originTask.PrivateData.UpstreamTaskID
		}
	}
	return ""
}

type interactionsUsage struct {
	TotalInputTokens   int `json:"total_input_tokens"`
	TotalOutputTokens  int `json:"total_output_tokens"`
	TotalThoughtTokens int `json:"total_thought_tokens"`
	TotalTokens        int `json:"total_tokens"`
}

type interactionsResponse struct {
	ID     string             `json:"id"`
	Status string             `json:"status"`
	Usage  *interactionsUsage `json:"usage,omitempty"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
	Steps []struct {
		Type    string `json:"type"`
		Content []struct {
			MimeType string `json:"mime_type"`
			Data     string `json:"data"`
			Text     string `json:"text"`
		} `json:"content"`
	} `json:"steps"`
}

// ParseInteractionsResult parses the Gemini Interactions API response.
func ParseInteractionsResult(respBody []byte) (*relaycommon.TaskInfo, error) {
	var op interactionsResponse
	if err := common.Unmarshal(respBody, &op); err != nil {
		return nil, fmt.Errorf("unmarshal interactions response failed: %w", err)
	}

	ti := &relaycommon.TaskInfo{}
	if op.Error != nil && op.Error.Message != "" {
		ti.Status = model.TaskStatusFailure
		ti.Reason = op.Error.Message
		ti.Progress = "100%"
		return ti, nil
	}

	switch op.Status {
	case "completed":
		ti.Status = model.TaskStatusSuccess
		ti.Progress = "100%"

		if op.Usage != nil {
			ti.PromptTokens = op.Usage.TotalInputTokens
			ti.CompletionTokens = op.Usage.TotalOutputTokens
			ti.ThoughtTokens = op.Usage.TotalThoughtTokens
			ti.TotalTokens = op.Usage.TotalTokens
		}

		// Find video/mp4 output in steps
		var base64Data string
		for _, step := range op.Steps {
			if step.Type == "model_output" {
				for _, part := range step.Content {
					if part.MimeType == "video/mp4" && part.Data != "" {
						base64Data = part.Data
						break
					}
				}
			}
		}

		if base64Data != "" {
			ti.Url = "data:video/mp4;base64," + base64Data
		} else {
			ti.Status = model.TaskStatusFailure
			ti.Reason = "Video content missing in completed response"
		}
		return ti, nil

	case "failed":
		ti.Status = model.TaskStatusFailure
		ti.Progress = "100%"
		if op.Error != nil && op.Error.Message != "" {
			ti.Reason = op.Error.Message
		} else {
			ti.Reason = "Unknown interactions failure"
		}
		return ti, nil

	default: // "in_progress" or others
		ti.Status = model.TaskStatusInProgress
		ti.Progress = "50%"
		return ti, nil
	}
}

// ParseInteractionsSubmitResponse parses the initial submission response.
type interactionsSubmitResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func ParseInteractionsSubmitResponse(respBody []byte) (string, error) {
	var s interactionsSubmitResponse
	if err := common.Unmarshal(respBody, &s); err != nil {
		return "", err
	}
	if s.Error != nil && s.Error.Message != "" {
		return "", fmt.Errorf("upstream error: %s", s.Error.Message)
	}
	if strings.TrimSpace(s.ID) == "" {
		return "", fmt.Errorf("missing interaction id in response")
	}
	return s.ID, nil
}
