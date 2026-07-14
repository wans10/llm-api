package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	baseURL = "https://test.llmhub.net"
	token   = "sk-E2ikbpGTWqGGejO4NyxjHqsutIepxKXQpCh7xwaiCcPYT8Fq-10"
	model   = "gemini-omni-flash-preview"
)

type TaskSubmitReq struct {
	Prompt string `json:"prompt"`
	Model  string `json:"model"`
}

type TaskResponse struct {
	ID        string `json:"id"`
	TaskID    string `json:"task_id"`
	Status    string `json:"status"`
	Progress  any    `json:"progress"`
	Url       string `json:"url"`
	Quota     int    `json:"quota"`
	Reason    string `json:"fail_reason"`
	CreatedAt int64  `json:"created_at"`
}

func main() {
	fmt.Println("=== STEP 1: Submitting Video Generation Request ===")
	submitReq := TaskSubmitReq{
		Prompt: "a beautiful flying butterfly, detailed, 3d render",
		Model:  model,
	}
	taskID, err := submitTask(submitReq)
	if err != nil {
		fmt.Printf("Submit failed: %v\n", err)
		return
	}
	fmt.Printf("Task submitted successfully. Task ID: %s\n", taskID)

	fmt.Println("\n=== STEP 2: Polling Video Task Status ===")
	taskURL := fmt.Sprintf("/v1/video/generations/%s", taskID)
	finalTask, err := pollTask(taskURL)
	if err != nil {
		fmt.Printf("Polling failed: %v\n", err)
		return
	}
	if finalTask.Status != "success" && finalTask.Status != "succeeded" {
		fmt.Printf("Task did not succeed. Status: %s, Reason: %s\n", finalTask.Status, finalTask.Reason)
		return
	}
	fmt.Printf("Task completed successfully!\n")
	fmt.Printf("Quota Consumed: %d\n", finalTask.Quota)
	if len(finalTask.Url) > 100 {
		fmt.Printf("Video URL (truncated): %s...\n", finalTask.Url[:100])
	} else {
		fmt.Printf("Video URL: %s\n", finalTask.Url)
	}

	fmt.Println("\n=== STEP 3: Submitting Remix Edit Request ===")
	remixReq := TaskSubmitReq{
		Prompt: "change the background to night",
		Model:  model,
	}
	remixTaskID, err := submitRemix(taskID, remixReq)
	if err != nil {
		fmt.Printf("Remix submit failed: %v\n", err)
		return
	}
	fmt.Printf("Remix task submitted successfully. Remix Task ID: %s\n", remixTaskID)

	fmt.Println("\n=== STEP 4: Polling Remix Task Status ===")
	remixTaskURL := fmt.Sprintf("/v1/video/generations/%s", remixTaskID)
	finalRemixTask, err := pollTask(remixTaskURL)
	if err != nil {
		fmt.Printf("Remix polling failed: %v\n", err)
		return
	}
	if finalRemixTask.Status != "success" && finalRemixTask.Status != "succeeded" {
		fmt.Printf("Remix task did not succeed. Status: %s, Reason: %s\n", finalRemixTask.Status, finalRemixTask.Reason)
		return
	}
	fmt.Printf("Remix completed successfully!\n")
	fmt.Printf("Remix Quota Consumed: %d\n", finalRemixTask.Quota)
	if len(finalRemixTask.Url) > 100 {
		fmt.Printf("Remix Video URL (truncated): %s...\n", finalRemixTask.Url[:100])
	} else {
		fmt.Printf("Remix Video URL: %s\n", finalRemixTask.Url)
	}
}

func submitTask(req TaskSubmitReq) (string, error) {
	data, _ := json.Marshal(req)
	hReq, err := http.NewRequest(http.MethodPost, baseURL+"/v1/video/generations", bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	hReq.Header.Set("Content-Type", "application/json")
	hReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(hReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status code %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var res TaskResponse
	if err := json.Unmarshal(bodyBytes, &res); err != nil {
		return "", err
	}
	if res.TaskID != "" {
		return res.TaskID, nil
	}
	return res.ID, nil
}

func submitRemix(originTaskID string, req TaskSubmitReq) (string, error) {
	data, _ := json.Marshal(req)
	url := fmt.Sprintf("%s/v1/videos/%s/remix", baseURL, originTaskID)
	hReq, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	hReq.Header.Set("Content-Type", "application/json")
	hReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(hReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status code %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var res TaskResponse
	if err := json.Unmarshal(bodyBytes, &res); err != nil {
		return "", err
	}
	if res.TaskID != "" {
		return res.TaskID, nil
	}
	return res.ID, nil
}

func pollTask(path string) (*TaskResponse, error) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	timeout := time.After(8 * time.Minute)

	for {
		select {
		case <-timeout:
			return nil, fmt.Errorf("polling timeout")
		case <-ticker.C:
			hReq, err := http.NewRequest(http.MethodGet, baseURL+path, nil)
			if err != nil {
				return nil, err
			}
			hReq.Header.Set("Authorization", "Bearer "+token)

			resp, err := http.DefaultClient.Do(hReq)
			if err != nil {
				fmt.Printf("Poll request failed: %v\n", err)
				continue
			}

			bodyBytes, _ := io.ReadAll(resp.Body)
			resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				fmt.Printf("Poll status code %d, body: %s\n", resp.StatusCode, string(bodyBytes))
				continue
			}

			var envelope struct {
				Code    string       `json:"code"`
				Message string       `json:"message"`
				Data    TaskResponse `json:"data"`
			}
			if err := json.Unmarshal(bodyBytes, &envelope); err != nil {
				fmt.Printf("Poll unmarshal error: %v\n", err)
				continue
			}
			res := envelope.Data

			fmt.Printf("[%s] Status: %s, Progress: %v, Quota: %d\n", time.Now().Format("15:04:05"), res.Status, res.Progress, res.Quota)

			if res.Status == "success" || res.Status == "succeeded" || res.Status == "failed" {
				return &res, nil
			}
		}
	}
}
