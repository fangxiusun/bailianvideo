package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"bailianvideo/internal/log"
	"strings"
	"time"
)

type Client struct {
	host  string
	token string
	http  *http.Client
}

type MediaItem struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type Metadata struct {
	Resolution     string  `json:"resolution,omitempty"`
	Ratio          string  `json:"ratio,omitempty"`
	Duration       *int    `json:"duration,omitempty"`
	Watermark      *bool   `json:"watermark,omitempty"`
	Seed           *int    `json:"seed,omitempty"`
	AudioSetting   *string `json:"audio_setting,omitempty"`
	PromptExtend   *bool   `json:"prompt_extend,omitempty"`
	Audio          *bool   `json:"audio,omitempty"`
	ShotType       *string `json:"shot_type,omitempty"`
	NegativePrompt *string `json:"negative_prompt,omitempty"`
}

type VideoRequest struct {
	Model        string            `json:"model"`
	Prompt       string            `json:"prompt"`
	Media        []MediaItem       `json:"media,omitempty"`
	Metadata     Metadata          `json:"metadata"`
	AudioSetting *string           `json:"audio_setting,omitempty"`
	PromptExtend *bool             `json:"prompt_extend,omitempty"`
	Audio        *bool             `json:"audio,omitempty"`
	ShotType     *string           `json:"shot_type,omitempty"`
	NegativePrompt *string         `json:"negative_prompt,omitempty"`
}

type SubmitResponse struct {
	ID        string `json:"id"`
	TaskID    string `json:"task_id"`
	Object    string `json:"object"`
	Model     string `json:"model"`
	Status    string `json:"status"`
	Progress  int    `json:"progress"`
	CreatedAt int64  `json:"created_at"`
}

type PollResponse struct {
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Data    PollData        `json:"data"`
}

type PollData struct {
	TaskID     string         `json:"task_id"`
	Status     string         `json:"status"`
	FailReason string         `json:"fail_reason"`
	ResultURL  string         `json:"result_url"`
	Progress   string         `json:"progress"`
	SubmitTime int64          `json:"submit_time"`
	StartTime  int64          `json:"start_time"`
	FinishTime int64          `json:"finish_time"`
	Quota      int64          `json:"quota"`
	Result     *PollResult    `json:"data,omitempty"`
}

type PollResult struct {
	Output    *TaskOutput    `json:"output,omitempty"`
	RequestID string         `json:"request_id,omitempty"`
	Usage     *UsageData     `json:"usage,omitempty"`
}

type TaskOutput struct {
	StartTime       string `json:"scheduled_time,omitempty"`
	EndTime         string `json:"end_time,omitempty"`
	OrigPrompt      string `json:"orig_prompt,omitempty"`
	TaskID          string `json:"task_id,omitempty"`
	TaskStatus      string `json:"task_status,omitempty"`
	VideoURL        string `json:"video_url,omitempty"`
	SubmitTime      string `json:"submit_time,omitempty"`
	ScheduledTime   string `json:"scheduled_time,omitempty"`
}

type UsageData struct {
	SR                int `json:"SR,omitempty"`
	Duration          int `json:"duration,omitempty"`
	InputVideoDuration int `json:"input_video_duration,omitempty"`
	OutputVideoDuration int `json:"output_video_duration,omitempty"`
	VideoCount        int `json:"video_count,omitempty"`
}

func NewClient(host, token string) *Client {
	host = strings.TrimRight(host, "/")
	return &Client{
		host:  host,
		token: token,
		http: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (c *Client) SubmitTask(req VideoRequest) (*SubmitResponse, error) {
	log.Info("API SubmitTask: model=%s", req.Model)
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := c.host + "/v1/video/generations"
	httpReq, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		log.Error("API SubmitTask error: status=%d body=%s", resp.StatusCode, string(respBody))
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var result SubmitResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	log.Info("API SubmitTask success: task_id=%s status=%s", result.TaskID, result.Status)
	return &result, nil
}

func (c *Client) PollTask(taskID string) (*PollResponse, error) {
	url := fmt.Sprintf("%s/v1/video/generations/%s", c.host, taskID)
	httpReq, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to poll task: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		log.Error("API PollTask error: status=%d body=%s", resp.StatusCode, string(respBody))
		return nil, fmt.Errorf("poll error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var result PollResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse poll response: %w", err)
	}
	return &result, nil
}
