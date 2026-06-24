package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"bailianvideo/internal/api"
	"bailianvideo/internal/config"
	"bailianvideo/internal/log"
	"bailianvideo/internal/minio"
	"bailianvideo/internal/models"
	"bailianvideo/internal/task"
	"bailianvideo/internal/util"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	fileServer     *http.Server
	fileServerPort int
	ctx            context.Context
	cfgMgr         *config.Manager
	taskMgr        *task.Manager
	apiClient      *api.Client
	minioClient    *minio.Uploader
	dataDir        string
}

func getDataDir() string {
	exe, err := os.Executable()
	if err != nil {
		homeDir, _ := os.UserHomeDir()
		return filepath.Join(homeDir, ".bailianvideo")
	}
	return filepath.Dir(exe)
}

func NewApp() *App {
	dataDir := getDataDir()
	return &App{
		cfgMgr:  config.NewManager(dataDir),
		taskMgr: task.NewManager(dataDir),
		dataDir: dataDir,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	log.Init(a.dataDir)
	log.Info("Application startup")
	a.taskMgr.Start()
	a.initClients()
	a.startFileServer()
	if err := models.InitModels(a.dataDir); err != nil {
		log.Error("Failed to init models: %v", err)
	} else {
		log.Info("Models initialized: %d models loaded", len(models.ModelMap))
	}
	go a.listenTaskEvents()
	log.Info("All subsystems initialized")
}

func (a *App) startFileServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) {
		filePath := r.URL.Query().Get("path")
		if filePath == "" {
			http.Error(w, "missing path", http.StatusBadRequest)
			return
		}
		absPath, err := filepath.Abs(filePath)
		if err != nil {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}
		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			http.Error(w, "file not found", http.StatusNotFound)
			return
		}
		ext := filepath.Ext(absPath)
		mimeType := mime.TypeByExtension(ext)
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}
		w.Header().Set("Content-Type", mimeType)
		w.Header().Set("Accept-Ranges", "bytes")
		http.ServeFile(w, r, absPath)
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Error("Failed to start file server: %v", err)
		return
	}
	a.fileServerPort = listener.Addr().(*net.TCPAddr).Port
	a.fileServer = &http.Server{Handler: mux}
	go func() {
		if err := a.fileServer.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Error("File server error: %v", err)
		}
	}()
	log.Info("File server started on port %d", a.fileServerPort)
}

func (a *App) GetFilePreviewURL(filePath string) string {
	if a.fileServerPort == 0 {
		return ""
	}
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("http://127.0.0.1:%d/file?path=%s", a.fileServerPort, url.QueryEscape(absPath))
}

func (a *App) shutdown(ctx context.Context) {
	log.Info("Application shutting down")
	if a.fileServer != nil {
		a.fileServer.Close()
	}
	a.taskMgr.Stop()
	log.Close()
}

func (a *App) initClients() {
	cfg := a.cfgMgr.Load()
	if cfg.APIHost != "" && cfg.APIToken != "" {
		a.apiClient = api.NewClient(cfg.APIHost, cfg.APIToken)
		a.taskMgr.SetAPIClient(a.apiClient)
		log.Info("API client initialized: host=%s", cfg.APIHost)
	} else {
		log.Warn("API client not configured (missing host or token)")
	}
	if cfg.MinIOEndpoint != "" {
		a.minioClient = minio.NewUploader(
			cfg.MinIOEndpoint, cfg.MinIOAccessKey,
			cfg.MinIOSecretKey, cfg.MinIOBucket, cfg.MinIOUseSSL,
		)
		log.Info("MinIO client initialized: endpoint=%s bucket=%s", cfg.MinIOEndpoint, cfg.MinIOBucket)
	} else {
		log.Warn("MinIO client not configured (missing endpoint)")
	}
}

func (a *App) listenTaskEvents() {
	for ev := range a.taskMgr.Events() {
		log.Info("Task event: id=%s status=%s", ev.TaskID, string(ev.Status))
		taskData, _ := json.Marshal(ev.Task)
		runtime.EventsEmit(a.ctx, "task:"+string(ev.Status), string(taskData))
		runtime.EventsEmit(a.ctx, "task:updated", string(taskData))
	}
}

func (a *App) LoadConfig() config.Config {
	return a.cfgMgr.Load()
}

func (a *App) SaveConfig(cfg config.Config) error {
	log.Info("Saving config: api_host=%s minio=%s", cfg.APIHost, cfg.MinIOEndpoint)
	err := a.cfgMgr.Save(cfg)
	if err != nil {
		log.Error("Save config failed: %v", err)
		return err
	}
	a.initClients()
	log.Info("Config saved successfully")
	return nil
}

func (a *App) TestMinIOConnection(cfg config.Config) error {
	log.Info("Testing MinIO connection: endpoint=%s bucket=%s", cfg.MinIOEndpoint, cfg.MinIOBucket)
	uploader := minio.NewUploader(
		cfg.MinIOEndpoint, cfg.MinIOAccessKey,
		cfg.MinIOSecretKey, cfg.MinIOBucket, cfg.MinIOUseSSL,
	)
	err := uploader.TestConnection()
	if err != nil {
		log.Error("MinIO connection test failed: %v", err)
	} else {
		log.Info("MinIO connection test succeeded")
	}
	return err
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
	log.Debug("OpenFileDialog: type=%s accept=%s", mediaType, acceptTypes)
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
	log.Debug("Computing SHA256: %s", filePath)
	hash, err := util.ComputeFileSHA256(filePath)
	if err != nil {
		log.Error("SHA256 failed: file=%s err=%v", filePath, err)
	} else {
		log.Debug("SHA256: file=%s hash=%s", filePath, hash[:16]+"...")
	}
	return hash, err
}

func (a *App) UploadFileToMinIO(filePath, sha256Hash string) (*minio.UploadResult, error) {
	log.Info("Uploading to MinIO: file=%s sha256=%s", filePath, sha256Hash[:16]+"...")
	if a.minioClient == nil {
		cfg := a.cfgMgr.Get()
		a.minioClient = minio.NewUploader(
			cfg.MinIOEndpoint, cfg.MinIOAccessKey,
			cfg.MinIOSecretKey, cfg.MinIOBucket, cfg.MinIOUseSSL,
		)
	}
	return a.minioClient.UploadFile(filePath, sha256Hash)
}

func (a *App) SubmitVideoTask(requestJSON string) (t *task.Task, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("SubmitVideoTask panic: %v", r)
			err = fmt.Errorf("internal error: %v", r)
		}
	}()
	log.Info("SubmitVideoTask called")
	log.Debug("Request data: %s", requestJSON)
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
		apiReq.Metadata.AudioSetting = &as
	}
	if pe, ok := req.Parameters["prompt_extend"].(bool); ok {
		apiReq.Metadata.PromptExtend = &pe
	}
	if audio, ok := req.Parameters["audio"].(bool); ok {
		apiReq.Metadata.Audio = &audio
	}
	if st, ok := req.Parameters["shot_type"].(string); ok && st != "" {
		apiReq.Metadata.ShotType = &st
	}
	if np, ok := req.Parameters["negative_prompt"].(string); ok && np != "" {
		apiReq.Metadata.NegativePrompt = &np
	}
	if a.apiClient == nil {
		a.initClients()
	}
	if a.apiClient == nil {
		return nil, fmt.Errorf("请先配置 API 服务器信息")
	}
	apiReqJSON, _ := json.Marshal(apiReq)
	log.Debug("Actual API request: %s", string(apiReqJSON))

	submitResp, err := a.apiClient.SubmitTask(apiReq)
	log.Info("SubmitTask returned: err=%v", err)
	if err != nil {
		return nil, fmt.Errorf("提交任务失败: %w", err)
	}
	log.Info("SubmitTask resp: task_id=%s status=%s", submitResp.TaskID, submitResp.Status)
	submitRespJSON, _ := json.Marshal(submitResp)
	log.Info("submitRespJSON marshaled: len=%d", len(submitRespJSON))
	t = &task.Task{
		ID:         fmt.Sprintf("local_%d", time.Now().UnixNano()),
		TaskID:     submitResp.TaskID,
		Model:      req.Model,
		Prompt:     req.Prompt,
		Media:      req.Media,
		Parameters: req.Parameters,
		RequestURL: a.cfgMgr.Get().APIHost + "/v1/video/generations",
		PostData:   string(apiReqJSON),
		SubmitResp: string(submitRespJSON),
	}
	log.Info("Calling CreateTask...")
	a.taskMgr.CreateTask(t)
	log.Info("Task created: id=%s task_id=%s model=%s", t.ID, t.TaskID, t.Model)
	log.Info("SubmitVideoTask returning successfully")
	return t, nil
}

func (a *App) GetTaskList() []*task.Task {
	return a.taskMgr.GetAllTasks()
}

func (a *App) GetTaskDetail(taskID string) *task.Task {
	return a.taskMgr.GetTask(taskID)
}

func (a *App) OpenVideoFile(path string) error {
	log.Info("OpenVideoFile: %s", path)
	if path == "" {
		return fmt.Errorf("路径为空")
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		runtime.BrowserOpenURL(a.ctx, path)
		return nil
	}
	cmd := exec.Command("cmd", "/c", "start", "", path)
	if err := cmd.Start(); err != nil {
		log.Error("OpenVideoFile failed: %v", err)
		return fmt.Errorf("打开文件失败: %w", err)
	}
	log.Info("OpenVideoFile: opened with system default app")
	return nil
}

func (a *App) GetVideoPath(taskID string) string {
	t := a.taskMgr.GetTask(taskID)
	if t == nil || t.LocalVideo == "" {
		return ""
	}
	return t.LocalVideo
}

func (a *App) GetFileAsDataURL(filePath string) (string, error) {
	log.Debug("GetFileAsDataURL: %s", filePath)
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("read file failed: %w", err)
	}
	ext := filepath.Ext(filePath)
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	b64 := base64.StdEncoding.EncodeToString(data)
	return "data:" + mimeType + ";base64," + b64, nil
}

func (a *App) ReloadModels() error {
	log.Info("Reloading models from config file")
	return models.ReloadModels()
}

func (a *App) SaveModels() error {
	log.Info("Saving models to config file")
	return models.SaveModels()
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