package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bailianvideo/internal/api"
	"bailianvideo/internal/config"
	"bailianvideo/internal/minio"
	"bailianvideo/internal/models"
	"bailianvideo/internal/task"
	"bailianvideo/internal/util"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx         context.Context
	cfgMgr      *config.Manager
	taskMgr     *task.Manager
	apiClient   *api.Client
	minioClient *minio.Uploader
	dataDir     string
}

func NewApp() *App {
	homeDir, _ := os.UserHomeDir()
	dataDir := filepath.Join(homeDir, ".bailianvideo")
	return &App{
		cfgMgr:  config.NewManager(),
		taskMgr: task.NewManager(dataDir),
		dataDir: dataDir,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.taskMgr.Start()
	a.initClients()
	go a.listenTaskEvents()
}

func (a *App) shutdown(ctx context.Context) {
	a.taskMgr.Stop()
}

func (a *App) initClients() {
	cfg := a.cfgMgr.Load()
	if cfg.APIHost != "" && cfg.APIToken != "" {
		a.apiClient = api.NewClient(cfg.APIHost, cfg.APIToken)
		a.taskMgr.SetAPIClient(a.apiClient)
	}
	if cfg.MinIOEndpoint != "" {
		a.minioClient = minio.NewUploader(
			cfg.MinIOEndpoint, cfg.MinIOAccessKey,
			cfg.MinIOSecretKey, cfg.MinIOBucket, cfg.MinIOUseSSL,
		)
	}
}

func (a *App) listenTaskEvents() {
	for ev := range a.taskMgr.Events() {
		taskData, _ := json.Marshal(ev.Task)
		runtime.EventsEmit(a.ctx, "task:"+string(ev.Status), string(taskData))
		runtime.EventsEmit(a.ctx, "task:updated", string(taskData))
	}
}

func (a *App) LoadConfig() config.Config {
	return a.cfgMgr.Load()
}

func (a *App) SaveConfig(cfg config.Config) error {
	err := a.cfgMgr.Save(cfg)
	if err != nil {
		return err
	}
	a.initClients()
	return nil
}

func (a *App) TestMinIOConnection(cfg config.Config) error {
	uploader := minio.NewUploader(
		cfg.MinIOEndpoint, cfg.MinIOAccessKey,
		cfg.MinIOSecretKey, cfg.MinIOBucket, cfg.MinIOUseSSL,
	)
	return uploader.TestConnection()
}

func (a *App) GetModelNames() []string {
	return models.GetModelNames()
}

func (a *App) GetModelInfo(modelName string) (models.ModelInfo, error) {
	info, ok := models.GetModelInfo(modelName)
	if !ok {
		return info, fmt.Errorf("model not found: %s", modelName)
	}
	return info, nil
}

func (a *App) OpenFileDialog(mediaType string, acceptTypes string, extensions []string) (string, error) {
	filters := []runtime.FileFilter{}
	if len(extensions) > 0 {
		pattern := ""
		for i, ext := range extensions {
			if i > 0 {
				pattern += ";"
			}
			pattern += "*" + ext
		}
		filters = append(filters, runtime.FileFilter{
			DisplayName: mediaType + " (" + pattern + ")",
			Pattern:     pattern,
		})
	}
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "选择" + mediaType + "文件",
		Filters: filters,
	})
	if err != nil {
		return "", err
	}
	if filePath == "" {
		return "", fmt.Errorf("未选择文件")
	}
	return filePath, nil
}

func (a *App) ComputeFileSHA256(filePath string) (string, error) {
	return util.ComputeFileSHA256(filePath)
}

func (a *App) UploadFileToMinIO(filePath, sha256Hash string) (*minio.UploadResult, error) {
	if a.minioClient == nil {
		cfg := a.cfgMgr.Get()
		a.minioClient = minio.NewUploader(
			cfg.MinIOEndpoint, cfg.MinIOAccessKey,
			cfg.MinIOSecretKey, cfg.MinIOBucket, cfg.MinIOUseSSL,
		)
	}
	return a.minioClient.UploadFile(filePath, sha256Hash)
}

func (a *App) SubmitVideoTask(requestJSON string) (*task.Task, error) {
	var req struct {
		Model      string             `json:"model"`
		Prompt     string             `json:"prompt"`
		Media      []task.MediaRecord `json:"media"`
		Parameters map[string]any     `json:"parameters"`
	}
	if err := json.Unmarshal([]byte(requestJSON), &req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}
	apiReq := api.VideoRequest{
		Model:  req.Model,
		Prompt: req.Prompt,
	}
	for _, m := range req.Media {
		apiReq.Media = append(apiReq.Media, api.MediaItem{
			Type: m.MediaType,
			URL:  m.RemoteURL,
		})
	}
	if res, ok := req.Parameters["resolution"].(string); ok {
		apiReq.Metadata.Resolution = res
	}
	if ratio, ok := req.Parameters["ratio"].(string); ok {
		apiReq.Metadata.Ratio = ratio
	}
	if dur, ok := req.Parameters["duration"].(float64); ok {
		d := int(dur)
		apiReq.Metadata.Duration = &d
	}
	if wm, ok := req.Parameters["watermark"].(bool); ok {
		apiReq.Metadata.Watermark = &wm
	}
	if seed, ok := req.Parameters["seed"].(float64); ok {
		s := int(seed)
		apiReq.Metadata.Seed = &s
	}
	if as, ok := req.Parameters["audio_setting"].(string); ok && as != "" {
		apiReq.AudioSetting = &as
	}
	if pe, ok := req.Parameters["prompt_extend"].(bool); ok {
		apiReq.PromptExtend = &pe
	}
	if audio, ok := req.Parameters["audio"].(bool); ok {
		apiReq.Audio = &audio
	}
	if st, ok := req.Parameters["shot_type"].(string); ok && st != "" {
		apiReq.ShotType = &st
	}
	if a.apiClient == nil {
		a.initClients()
	}
	if a.apiClient == nil {
		return nil, fmt.Errorf("请先配置 API 服务器信息")
	}
	submitResp, err := a.apiClient.SubmitTask(apiReq)
	if err != nil {
		return nil, fmt.Errorf("提交任务失败: %w", err)
	}
	submitRespJSON, _ := json.Marshal(submitResp)
	t := &task.Task{
		ID:         fmt.Sprintf("local_%d", time.Now().UnixNano()),
		TaskID:     submitResp.TaskID,
		Model:      req.Model,
		Prompt:     req.Prompt,
		Media:      req.Media,
		Parameters: req.Parameters,
		RequestURL: a.cfgMgr.Get().APIHost + "/v1/video/generations",
		PostData:   requestJSON,
		SubmitResp: string(submitRespJSON),
	}
	a.taskMgr.CreateTask(t)
	return t, nil
}

func (a *App) GetTaskList() []*task.Task {
	return a.taskMgr.GetAllTasks()
}

func (a *App) GetTaskDetail(taskID string) *task.Task {
	return a.taskMgr.GetTask(taskID)
}

func (a *App) OpenVideoFile(path string) error {
	if path == "" {
		return fmt.Errorf("路径为空")
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		runtime.BrowserOpenURL(a.ctx, path)
		return nil
	}
	runtime.BrowserOpenURL(a.ctx, "file:///"+filepath.ToSlash(path))
	return nil
}

func (a *App) GetVideoPath(taskID string) string {
	t := a.taskMgr.GetTask(taskID)
	if t == nil || t.LocalVideo == "" {
		return ""
	}
	return t.LocalVideo
}

func (a *App) ShowError(title, message string) {
	runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
		Type:    runtime.ErrorDialog,
		Title:   title,
		Message: message,
	})
}

func (a *App) ShowInfo(title, message string) {
	runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
		Type:    runtime.InfoDialog,
		Title:   title,
		Message: message,
	})
}
