package vertex

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRealInteractions(t *testing.T) {
	geminiAPIKey := os.Getenv("GEMINI_API_KEY")
	vertexSAJSON := os.Getenv("VERTEX_SA_JSON") // GCP service account JSON content or filepath
	projectID := os.Getenv("VERTEX_PROJECT_ID")
	region := os.Getenv("VERTEX_REGION")
	if region == "" {
		region = "us-central1"
	}

	if geminiAPIKey == "" && vertexSAJSON == "" {
		t.Skip("Skipping real API test: neither GEMINI_API_KEY nor VERTEX_SA_JSON env variables are set.")
	}

	// 1. Test AI Studio
	if geminiAPIKey != "" {
		t.Run("AI Studio", func(t *testing.T) {
			t.Log("Testing Google AI Studio Interactions API...")
			testAIStudio(t, geminiAPIKey)
		})
	}

	// 2. Test Vertex AI
	if vertexSAJSON != "" {
		t.Run("Vertex AI", func(t *testing.T) {
			t.Log("Testing Vertex AI Interactions API...")
			testVertexAI(t, vertexSAJSON, projectID, region)
		})
	}
}

func testAIStudio(t *testing.T, apiKey string) {
	// a. POST Request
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
		t.Fatalf("Failed to submit request to AI Studio: %v", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	t.Logf("Submit Response StatusCode: %d", resp.StatusCode)
	t.Logf("Submit Response Body: %s", string(bodyBytes))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("AI Studio submit failed with status code %d", resp.StatusCode)
	}

	var submitRes map[string]any
	if err := json.Unmarshal(bodyBytes, &submitRes); err != nil {
		t.Fatalf("Failed to parse submit response: %v", err)
	}

	// The response is an interaction object. Its name field contains "interactions/{interaction_id}"
	name, _ := submitRes["name"].(string)
	if name == "" {
		t.Fatalf("Missing 'name' field in submit response")
	}
	t.Logf("Interaction Name: %s", name)

	// b. Poll GET until completed
	parts := strings.Split(name, "/")
	interactionID := parts[len(parts)-1]
	pollURL := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/interactions/%s?key=%s", interactionID, apiKey)

	var completedBody []byte
	for i := 0; i < 30; i++ {
		time.Sleep(5 * time.Second)
		pollResp, err := http.Get(pollURL)
		if err != nil {
			t.Logf("Poll request failed: %v, retrying...", err)
			continue
		}
		pollBody, _ := io.ReadAll(pollResp.Body)
		pollResp.Body.Close()

		t.Logf("Poll #%d StatusCode: %d", i+1, pollResp.StatusCode)
		
		var pollRes map[string]any
		if err := json.Unmarshal(pollBody, &pollRes); err != nil {
			t.Logf("Failed to parse poll body: %v", err)
			continue
		}

		status, _ := pollRes["status"].(string)
		t.Logf("Current Status: %s", status)

		if status == "completed" {
			completedBody = pollBody
			break
		} else if status == "failed" {
			t.Fatalf("Interaction failed: %s", string(pollBody))
		}
	}

	if len(completedBody) == 0 {
		t.Fatal("Timeout waiting for interaction to complete")
	}

	saveFixture(t, "omni_flash_completed_response.json", completedBody)
}

func testVertexAI(t *testing.T, saJSON, projectID, region string) {
	// Parse credentials
	var creds Credentials
	var err error
	if strings.HasPrefix(saJSON, "{") {
		err = json.Unmarshal([]byte(saJSON), &creds)
	} else {
		// treat as filepath
		fileContent, fileErr := os.ReadFile(saJSON)
		if fileErr != nil {
			t.Fatalf("Failed to read credentials file: %v", fileErr)
		}
		err = json.Unmarshal(fileContent, &creds)
	}
	if err != nil {
		t.Fatalf("Failed to parse GCP credentials: %v", err)
	}

	if projectID == "" {
		projectID = creds.ProjectID
	}

	t.Logf("Target project ID: %s, region: %s", projectID, region)

	// Acquire GCP Access Token
	token, err := AcquireAccessToken(creds, "")
	if err != nil {
		t.Fatalf("Failed to acquire GCP access token: %v", err)
	}

	// a. POST Request
	submitURL := fmt.Sprintf("https://%s-aiplatform.googleapis.com/v1beta1/projects/%s/locations/%s/interactions", region, projectID, region)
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
		t.Fatalf("Failed to submit Vertex request: %v", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	t.Logf("Vertex Submit StatusCode: %d", resp.StatusCode)
	t.Logf("Vertex Submit Body: %s", string(bodyBytes))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Vertex submit failed with status code %d", resp.StatusCode)
	}

	var submitRes map[string]any
	if err := json.Unmarshal(bodyBytes, &submitRes); err != nil {
		t.Fatalf("Failed to parse Vertex submit response: %v", err)
	}

	name, _ := submitRes["name"].(string)
	if name == "" {
		t.Fatalf("Missing 'name' field in Vertex submit response")
	}
	t.Logf("Vertex Interaction Name: %s", name)

	// b. Poll GET until completed
	parts := strings.Split(name, "/")
	interactionID := parts[len(parts)-1]
	pollURL := fmt.Sprintf("https://%s-aiplatform.googleapis.com/v1beta1/projects/%s/locations/%s/interactions/%s", region, projectID, region, interactionID)

	var completedBody []byte
	for i := 0; i < 30; i++ {
		time.Sleep(5 * time.Second)
		pollReq, _ := http.NewRequest(http.MethodGet, pollURL, nil)
		pollReq.Header.Set("Authorization", "Bearer "+token)
		pollReq.Header.Set("Api-Revision", "2026-05-20")

		pollResp, err := client.Do(pollReq)
		if err != nil {
			t.Logf("Vertex Poll request failed: %v, retrying...", err)
			continue
		}
		pollBody, _ := io.ReadAll(pollResp.Body)
		pollResp.Body.Close()

		t.Logf("Vertex Poll #%d StatusCode: %d", i+1, pollResp.StatusCode)

		var pollRes map[string]any
		if err := json.Unmarshal(pollBody, &pollRes); err != nil {
			t.Logf("Failed to parse Vertex poll body: %v", err)
			continue
		}

		status, _ := pollRes["status"].(string)
		t.Logf("Vertex Current Status: %s", status)

		if status == "completed" {
			completedBody = pollBody
			break
		} else if status == "failed" {
			t.Fatalf("Vertex Interaction failed: %s", string(pollBody))
		}
	}

	if len(completedBody) == 0 {
		t.Fatal("Timeout waiting for Vertex interaction to complete")
	}

	saveFixture(t, "vertex_omni_flash_completed_response.json", completedBody)
}

func saveFixture(t *testing.T, filename string, data []byte) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working dir: %v", err)
	}

	// Go up to project root: from relay/channel/vertex, go up 3 levels
	projectRoot := filepath.Dir(filepath.Dir(filepath.Dir(wd)))
	fixturesDir := filepath.Join(projectRoot, "test", "fixtures")
	if err := os.MkdirAll(fixturesDir, 0755); err != nil {
		t.Fatalf("Failed to create fixtures dir: %v", err)
	}

	fixturePath := filepath.Join(fixturesDir, filename)
	
	// Pretty print JSON
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, data, "", "  "); err == nil {
		data = prettyJSON.Bytes()
	}

	if err := os.WriteFile(fixturePath, data, 0644); err != nil {
		t.Fatalf("Failed to write fixture file: %v", err)
	}
	t.Logf("Saved fixture to: %s", fixturePath)
}
