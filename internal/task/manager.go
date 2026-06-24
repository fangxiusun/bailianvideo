package task

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"bailianvideo/internal/api"
	"bailianvideo/internal/log"
)

type TaskStatus string

const (
	StatusQueued    TaskStatus = "queued"
	StatusPolling   TaskStatus = "polling"
	StatusSuccess   TaskStatus = "success"
	StatusFailed    TaskStatus = "failed"
	StatusCanceled  TaskStatus = "canceled"
)

type MediaRecord struct {
	LocalPath  string `json:"local_path"`
	RemoteURL  string `json:"remote_url"`
	MediaType  string `json:"media_type"`
	SHA256     string `json:"sha256"`
}

type TaskLog struct {
	Timestamp  int64  `json:"timestamp"`
	StatusCode int    `json:"status_code,omitempty"`
	Body       string `json:"body,omitempty"`
	Error      string `json:"error,omitempty"`
}

type Task struct {
	ID          string            `json:"id"`
	TaskID      string            `json:"task_id"`
	Model       string            `json:"model"`
	Prompt      string            `json:"prompt"`
	Media       []MediaRecord     `json:"media"`
	Parameters  map[string]any    `json:"parameters"`
	RequestURL  string            `json:"request_url"`
	PostData    string            `json:"post_data"`
	Status      TaskStatus        `json:"status"`
	Progress    string            `json:"progress"`
	ResultURL   string            `json:"result_url"`
	LocalVideo  string            `json:"local_video"`
	FailReason  string            `json:"fail_reason"`
	Usage       *api.UsageData    `json:"usage,omitempty"`
	SubmitResp  string            `json:"submit_response"`
	PollLogs    []TaskLog         `json:"poll_logs"`
	CreatedAt   int64             `json:"created_at"`
	UpdatedAt   int64             `json:"updated_at"`
}

type Manager struct {
	mu       sync.RWMutex
	tasks    map[string]*Task
	filePath string
	quit     chan struct{}
	apiClient *api.Client
	events   chan TaskEvent
}

type TaskEvent struct {
	TaskID string
	Status TaskStatus
	Task   *Task
}

func NewManager(dataDir string) *Manager {
	os.MkdirAll(dataDir, 0755)
	os.MkdirAll(filepath.Join(dataDir, "videos"), 0755)
	return &Manager{
		tasks:    make(map[string]*Task),
		filePath: filepath.Join(dataDir, "tasks.json"),
		quit:     make(chan struct{}),
		events:   make(chan TaskEvent, 100),
	}
}

func (m *Manager) SetAPIClient(client *api.Client) {
	m.apiClient = client
}

func (m *Manager) Events() <-chan TaskEvent {
	return m.events
}

func (m *Manager) load() {
	log.Debug("Loading tasks from: %s", m.filePath)
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		return
	}
	var tasks []*Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return
	}
	for _, t := range tasks {
		m.tasks[t.ID] = t
	}
}

func (m *Manager) save() {
	tasks := make([]*Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		tasks = append(tasks, t)
	}
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		log.Error("save: marshal failed: %v", err)
		return
	}
	if err := os.WriteFile(m.filePath, data, 0644); err != nil {
		log.Error("save: write file failed: path=%s err=%v", m.filePath, err)
	} else {
		log.Debug("save: wrote %d tasks to %s", len(tasks), m.filePath)
	}
}

func (m *Manager) Start() {
	m.load()
	log.Info("TaskManager started, loaded %d tasks", len(m.tasks))
	go m.pollLoop()
}

func (m *Manager) Stop() {
	log.Info("TaskManager stopping")
	close(m.quit)
}

func (m *Manager) CreateTask(task *Task) {
	m.mu.Lock()
	defer m.mu.Unlock()
	task.CreatedAt = time.Now().Unix()
	task.UpdatedAt = time.Now().Unix()
	task.Status = StatusQueued
	task.PollLogs = make([]TaskLog, 0)
	m.tasks[task.ID] = task
	m.save()
	log.Info("Task created: id=%s model=%s", task.ID, task.Model)
}

func (m *Manager) UpdateTask(id string, updater func(*Task)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.tasks[id]; ok {
		updater(t)
		t.UpdatedAt = time.Now().Unix()
		m.save()
	}
}

func (m *Manager) GetTask(id string) *Task {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tasks[id]
}

func (m *Manager) GetAllTasks() []*Task {
	m.mu.RLock()
	defer m.mu.RUnlock()
	tasks := make([]*Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		tasks = append(tasks, t)
	}
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].CreatedAt > tasks[j].CreatedAt
	})
	return tasks
}

func (m *Manager) pollLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-m.quit:
			return
		case <-ticker.C:
			m.pollActiveTasks()
		}
	}
}

func (m *Manager) pollActiveTasks() {
	if m.apiClient == nil {
		return
	}

	m.mu.RLock()
	var activeTasks []*Task
	for _, t := range m.tasks {
		if t.Status == StatusQueued || t.Status == StatusPolling {
			activeTasks = append(activeTasks, t)
		}
	}
	m.mu.RUnlock()

	for _, t := range activeTasks {
		m.pollSingleTask(t)
	}
}

func (m *Manager) pollSingleTask(t *Task) {
	resp, err := m.apiClient.PollTask(t.TaskID)

	m.mu.Lock()
	defer m.mu.Unlock()

	task, ok := m.tasks[t.ID]
	if !ok {
		return
	}

	if err != nil {
		log.Error("Poll error: task_id=%s err=%v", t.TaskID, err)
		task.PollLogs = append(task.PollLogs, TaskLog{
			Timestamp: time.Now().Unix(),
			Error:     err.Error(),
		})
		m.save()
		return
	}

	respJSON, _ := json.Marshal(resp)
	task.PollLogs = append(task.PollLogs, TaskLog{
		Timestamp: time.Now().Unix(),
		Body:      string(respJSON),
	})

	// Map API status to task status
	apiStatus := resp.Data.Status
	switch apiStatus {
	case "SUCCESS":
		log.Info("Task succeeded: id=%s task_id=%s", t.ID, t.TaskID)
		task.Status = StatusSuccess
		task.Progress = "100%"
		if resp.Data.Result != nil && resp.Data.Result.Output != nil {
			task.ResultURL = resp.Data.Result.Output.VideoURL
			task.Usage = resp.Data.Result.Usage
			// Download video locally
			if task.ResultURL != "" {
				localPath, dlErr := m.downloadVideo(task.ResultURL, t.ID)
				if dlErr == nil {
					task.LocalVideo = localPath
				}
			}
		} else if resp.Data.ResultURL != "" {
			task.ResultURL = resp.Data.ResultURL
		}
		m.save()
		m.events <- TaskEvent{TaskID: task.ID, Status: StatusSuccess, Task: m.cloneTask(task)}
		return
	case "FAILED", "CANCELED", "UNKNOWN":
		log.Warn("Task failed: id=%s reason=%s", t.ID, resp.Data.FailReason)
		task.Status = StatusFailed
		task.FailReason = resp.Data.FailReason
		if task.FailReason == "" {
			task.FailReason = "任务失败，状态: " + apiStatus
		}
		m.save()
		m.events <- TaskEvent{TaskID: task.ID, Status: StatusFailed, Task: m.cloneTask(task)}
		return
	default:
		// PENDING, RUNNING, etc
		if apiStatus == "RUNNING" || apiStatus == "PROCESSING" {
			task.Status = StatusPolling
		}
		task.Progress = resp.Data.Progress
		m.save()
		m.events <- TaskEvent{TaskID: task.ID, Status: StatusPolling, Task: m.cloneTask(task)}
	}
}

func (m *Manager) downloadVideo(url, taskID string) (string, error) {
	videoDir := filepath.Join(filepath.Dir(m.filePath), "videos")
	os.MkdirAll(videoDir, 0755)

	log.Info("Downloading video: url=%s taskID=%s", url, taskID)
	localPath := filepath.Join(videoDir, taskID+".mp4")

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to download video: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	f, err := os.Create(localPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	_, err = io.Copy(f, resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	log.Info("Video downloaded: %s", localPath)
		return localPath, nil
}

func (m *Manager) cloneTask(t *Task) *Task {
	clone := *t
	clone.Media = make([]MediaRecord, len(t.Media))
	copy(clone.Media, t.Media)
	clone.PollLogs = make([]TaskLog, len(t.PollLogs))
	copy(clone.PollLogs, t.PollLogs)
	if t.Usage != nil {
		u := *t.Usage
		clone.Usage = &u
	}
	return &clone
}
