package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel/vertex"
	"github.com/gin-gonic/gin"
)

func TestInteractions(c *gin.Context) {
	// 1. Find the channel
	channelIDStr := c.Query("channel_id")
	var channel *model.Channel
	var err error
	if channelIDStr != "" {
		id, _ := strconv.Atoi(channelIDStr)
		channel, err = model.GetChannelById(id, true)
	} else {
		// Find first active Vertex AI or Gemini channel
		var channels []*model.Channel
		model.DB.Where("type = ? OR type = ?", constant.ChannelTypeVertexAi, constant.ChannelTypeGemini).Find(&channels)
		if len(channels) > 0 {
			channel = channels[0]
		}
	}

	if err != nil || channel == nil {
		c.JSON(400, gin.H{"error": "Channel not found", "msg": err})
		return
	}

	c.Writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.Writer.WriteHeader(200)
	c.Writer.Write([]byte(fmt.Sprintf("Testing Channel ID: %d, Name: %s, Type: %d (%s)\n", channel.Id, channel.Name, channel.Type, constant.ChannelTypeNames[channel.Type])))

	if channel.Type == constant.ChannelTypeVertexAi {
		testVertexChannel(c, channel)
	} else if channel.Type == constant.ChannelTypeGemini {
		testGeminiChannel(c, channel)
	} else {
		c.Writer.Write([]byte("Unsupported channel type for interactions\n"))
	}
}

func testVertexChannel(c *gin.Context, channel *model.Channel) {
	lines := strings.Split(channel.Key, "\n")
	c.Writer.Write([]byte(fmt.Sprintf("Key Length: %d, Lines: %d\n", len(channel.Key), len(lines))))
	c.Writer.Write([]byte(fmt.Sprintf("First line: %q\n", lines[0])))
	c.Writer.Write([]byte(fmt.Sprintf("Last line: %q\n", lines[len(lines)-1])))
	
	// Count curly braces
	openBraces := strings.Count(channel.Key, "{")
	closeBraces := strings.Count(channel.Key, "}")
	c.Writer.Write([]byte(fmt.Sprintf("Open Braces: %d, Close Braces: %d\n", openBraces, closeBraces)))

	// Let's print if it contains multiple concatenated JSONs.
	// We can try to split by "}{" or similar, or check if we can unmarshal a slice of keys.
	// If it fails to unmarshal, let's try to unmarshal only the first complete JSON block!
	var creds vertex.Credentials
	err := json.Unmarshal([]byte(channel.Key), &creds)
	if err != nil {
		c.Writer.Write([]byte(fmt.Sprintf("Direct Unmarshal failed: %v\n", err)))
		
		// Let's try to parse it by extracting the first valid JSON object using a decoder.
		dec := json.NewDecoder(strings.NewReader(channel.Key))
		if decErr := dec.Decode(&creds); decErr == nil {
			c.Writer.Write([]byte("Successfully parsed first valid JSON block using Decoder!\n"))
		} else {
			c.Writer.Write([]byte(fmt.Sprintf("Decoder parse failed: %v\n", decErr)))
			return
		}
	}

	c.Writer.Write([]byte(fmt.Sprintf("Project ID: %s, Client Email: %s\n", creds.ProjectID, creds.ClientEmail)))

	// Acquire GCP Access Token
	token, err := vertex.AcquireAccessToken(creds, "")
	if err != nil {
		c.Writer.Write([]byte(fmt.Sprintf("Failed to acquire access token: %v\n", err)))
		return
	}

	region := "us-central1" // Probe us-central1 first
	c.Writer.Write([]byte(fmt.Sprintf("Using Region: %s\n", region)))

	// POST
	submitURL := fmt.Sprintf("https://%s-aiplatform.googleapis.com/v1beta1/projects/%s/locations/%s/interactions", region, creds.ProjectID, region)
	payload := map[string]any{
		"model": "gemini-omni-flash-preview",
		"input": "A marble rolling fast on a chain reaction style track, continuous smooth shot.",
		"response_format": map[string]any{
			"type":         "video",
			"aspect_ratio": "16:9",
		},
		"background": true,
	}

	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPost, submitURL, bytes.NewReader(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Api-Revision", "2026-05-20")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.Writer.Write([]byte(fmt.Sprintf("Failed to send POST request: %v\n", err)))
		return
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	c.Writer.Write([]byte(fmt.Sprintf("POST Response Code: %d\n", resp.StatusCode)))
	c.Writer.Write([]byte(fmt.Sprintf("POST Response Body: %s\n", string(bodyBytes))))

	if resp.StatusCode != 200 {
		// If 403/404, try global region to check if global behaves differently
		c.Writer.Write([]byte("\nTrying fallback to region 'global'...\n"))
		regionGlobal := "global"
		submitURLGlobal := fmt.Sprintf("https://aiplatform.googleapis.com/v1beta1/projects/%s/locations/%s/interactions", creds.ProjectID, regionGlobal)
		reqG, _ := http.NewRequest(http.MethodPost, submitURLGlobal, bytes.NewReader(jsonData))
		reqG.Header.Set("Content-Type", "application/json")
		reqG.Header.Set("Authorization", "Bearer "+token)
		reqG.Header.Set("Api-Revision", "2026-05-20")
		respG, errG := client.Do(reqG)
		if errG == nil {
			defer respG.Body.Close()
			bodyBytesG, _ := io.ReadAll(respG.Body)
			c.Writer.Write([]byte(fmt.Sprintf("Global POST Response Code: %d\n", respG.StatusCode)))
			c.Writer.Write([]byte(fmt.Sprintf("Global POST Response Body: %s\n", string(bodyBytesG))))
		} else {
			c.Writer.Write([]byte(fmt.Sprintf("Global POST Request failed: %v\n", errG)))
		}
		return
	}

	var submitRes map[string]any
	json.Unmarshal(bodyBytes, &submitRes)
	name, _ := submitRes["name"].(string)
	if name == "" {
		c.Writer.Write([]byte("Error: Missing 'name' field in response\n"))
		return
	}

	// Poll GET until completed
	parts := strings.Split(name, "/")
	interactionID := parts[len(parts)-1]
	pollURL := fmt.Sprintf("https://%s-aiplatform.googleapis.com/v1beta1/projects/%s/locations/%s/interactions/%s", region, creds.ProjectID, region, interactionID)

	c.Writer.Write([]byte(fmt.Sprintf("\nPolling interaction %s...\n", interactionID)))

	for i := 0; i < 30; i++ {
		time.Sleep(5 * time.Second)
		pollReq, _ := http.NewRequest(http.MethodGet, pollURL, nil)
		pollReq.Header.Set("Authorization", "Bearer "+token)
		pollReq.Header.Set("Api-Revision", "2026-05-20")

		pollResp, err := client.Do(pollReq)
		if err != nil {
			c.Writer.Write([]byte(fmt.Sprintf("Poll error: %v\n", err)))
			continue
		}
		pollBody, _ := io.ReadAll(pollResp.Body)
		pollResp.Body.Close()

		c.Writer.Write([]byte(fmt.Sprintf("Poll #%d: Code=%d, Body=%s\n", i+1, pollResp.StatusCode, string(pollBody))))

		var pollRes map[string]any
		json.Unmarshal(pollBody, &pollRes)
		status, _ := pollRes["status"].(string)
		if status == "completed" || status == "failed" {
			break
		}
	}
}

func testGeminiChannel(c *gin.Context, channel *model.Channel) {
	apiKey := channel.Key
	c.Writer.Write([]byte("Testing AI Studio using key...\n"))

	submitURL := "https://generativelanguage.googleapis.com/v1beta/interactions?key=" + apiKey
	payload := map[string]any{
		"model": "gemini-omni-flash-preview",
		"input": "A marble rolling fast on a chain reaction style track, continuous smooth shot.",
		"response_format": map[string]any{
			"type":         "video",
			"aspect_ratio": "16:9",
		},
		"background": true,
	}

	jsonData, _ := json.Marshal(payload)
	resp, err := http.Post(submitURL, "application/json", bytes.NewReader(jsonData))
	if err != nil {
		c.Writer.Write([]byte(fmt.Sprintf("Failed to send POST to AI Studio: %v\n", err)))
		return
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	c.Writer.Write([]byte(fmt.Sprintf("POST Response Code: %d\n", resp.StatusCode)))
	c.Writer.Write([]byte(fmt.Sprintf("POST Response Body: %s\n", string(bodyBytes))))

	if resp.StatusCode != 200 {
		return
	}

	var submitRes map[string]any
	json.Unmarshal(bodyBytes, &submitRes)
	name, _ := submitRes["name"].(string)
	if name == "" {
		return
	}

	parts := strings.Split(name, "/")
	interactionID := parts[len(parts)-1]
	pollURL := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/interactions/%s?key=%s", interactionID, apiKey)

	c.Writer.Write([]byte(fmt.Sprintf("\nPolling interaction %s...\n", interactionID)))

	for i := 0; i < 30; i++ {
		time.Sleep(5 * time.Second)
		pollResp, err := http.Get(pollURL)
		if err != nil {
			c.Writer.Write([]byte(fmt.Sprintf("Poll error: %v\n", err)))
			continue
		}
		pollBody, _ := io.ReadAll(pollResp.Body)
		pollResp.Body.Close()

		c.Writer.Write([]byte(fmt.Sprintf("Poll #%d: Code=%d, Body=%s\n", i+1, pollResp.StatusCode, string(pollBody))))

		var pollRes map[string]any
		json.Unmarshal(pollBody, &pollRes)
		status, _ := pollRes["status"].(string)
		if status == "completed" || status == "failed" {
			break
		}
	}
}
