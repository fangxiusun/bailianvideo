package core

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"bailianvideo/internal/api"
	"bailianvideo/internal/config"
	"bailianvideo/internal/log"
	"bailianvideo/internal/minio"
	"bailianvideo/internal/models"
	"bailianvideo/internal/task"
	"bailianvideo/internal/util"
)

// CoreApp contains the shared business logic for both desktop and web modes
type CoreApp struct {
	cfgMgr      *config.Manager
	taskMgr     *task.Manager
	apiClient   *api.Client
	minioClient *minio.Uploader
	dataDir     string
}

// GetDataDir returns the data directory path
func GetDataDir() string {
	exe, err := os.Executable()
	if err != nil {
		homeDir, _ := os.UserHomeDir()
		return filepath.Join(homeDir, ".bailianvideo")
	}
	return filepath.Dir(exe)
}

// NewCoreApp creates a new CoreApp instance
func NewCoreApp(dataDir string) *CoreApp {
	return &CoreApp{
		cfgMgr:  config.NewManager(dataDir),
		taskMgr: task.NewManager(dataDir),
		dataDir: dataDir,
	}
}

// Init initializes all subsystems
func (c *CoreApp) Init() error {
	log.Init(c.dataDir)
	log.Info("CoreApp initializing")

	c.taskMgr.Start()
	c.initClients()

	if err := models.InitModels(c.dataDir); err != nil {
		log.Error("Failed to init models: %v", err)
		return err
	}
	log.Info("Models initialized: %d models loaded", len(models.ModelMap))

	return nil
}

// Shutdown gracefully shuts down the application
func (c *CoreApp) Shutdown() {
	log.Info("CoreApp shutting down")
	c.taskMgr.Stop()
	log.Close()
}

// GetTaskManager returns the task manager instance
func (c *CoreApp) GetTaskManager() *task.Manager {
	return c.taskMgr
}

func (c *CoreApp) initClients() {
	cfg := c.cfgMgr.Load()
	if cfg.APIHost != "" && cfg.APIToken != "" {
		c.apiClient = api.NewClient(cfg.APIHost, cfg.APIToken)
		c.taskMgr.SetAPIClient(c.apiClient)
		log.Info("API client initialized: host=%s", cfg.APIHost)
	} else {
		log.Warn("API client not configured (missing host or token)")
	}
	if cfg.MinIOEndpoint != "" {
		c.minioClient = minio.NewUploader(
			cfg.MinIOEndpoint, cfg.MinIOAccessKey,
			cfg.MinIOSecretKey, cfg.MinIOBucket, cfg.MinIOUseSSL,
		)
		log.Info("MinIO client initialized: endpoint=%s bucket=%s", cfg.MinIOEndpoint, cfg.MinIOBucket)
	} else {
		log.Warn("MinIO client not configured (missing endpoint)")
	}
}

// LoadConfig returns the current configuration
func (c *CoreApp) LoadConfig() config.Config {
	return c.cfgMgr.Load()
}

// SaveConfig saves the configuration
func (c *CoreApp) SaveConfig(cfg config.Config) error {
	log.Info("Saving config: api_host=%s minio=%s", cfg.APIHost, cfg.MinIOEndpoint)
	err := c.cfgMgr.Save(cfg)
	if err != nil {
		log.Error("Save config failed: %v", err)
		return err
	}
	c.initClients()
	log.Info("Config saved successfully")
	return nil
}

// TestMinIOConnection tests the MinIO connection
func (c *CoreApp) TestMinIOConnection(cfg config.Config) error {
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

// GetModelNames returns a list of all model names
func (c *CoreApp) GetModelNames() []string {
	return models.GetModelNames()
}

// GetModelInfo returns information about a specific model
func (c *CoreApp) GetModelInfo(modelName string) (models.ModelInfo, bool) {
	return models.GetModelInfo(modelName)
}

// UploadFileToMinIO uploads a file to MinIO
func (c *CoreApp) UploadFileToMinIO(filePath string, sha256Hash string) (*minio.UploadResult, error) {
	log.Info("UploadFileToMinIO: file=%s hash=%s", filePath, sha256Hash)
	if c.minioClient == nil {
		c.initClients()
	}
	if c.minioClient == nil {
		return nil, fmt.Errorf("请先配置 MinIO 服务器信息")
	}
	return c.minioClient.UploadFile(filePath, sha256Hash)
}

// ComputeFileSHA256 computes the SHA256 hash of a file
func (c *CoreApp) ComputeFileSHA256(filePath string) (string, error) {
	return util.ComputeFileSHA256(filePath)
}

// SubmitVideoTask submits a new video generation task
func (c *CoreApp) SubmitVideoTask(requestJSON string) (t *task.Task, err error) {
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
	if c.apiClient == nil {
		c.initClients()
	}
	if c.apiClient == nil {
		return nil, fmt.Errorf("请先配置 API 服务器信息")
	}
	apiReqJSON, _ := json.Marshal(apiReq)
	log.Debug("Actual API request: %s", string(apiReqJSON))

	submitResp, err := c.apiClient.SubmitTask(apiReq)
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
		RequestURL: c.cfgMgr.Get().APIHost + "/v1/video/generations",
		PostData:   string(apiReqJSON),
		SubmitResp: string(submitRespJSON),
	}
	log.Info("Calling CreateTask...")
	c.taskMgr.CreateTask(t)
	log.Info("Task created: id=%s task_id=%s model=%s", t.ID, t.TaskID, t.Model)
	log.Info("SubmitVideoTask returning successfully")
	return t, nil
}

// GetTaskList returns all tasks
func (c *CoreApp) GetTaskList() []*task.Task {
	return c.taskMgr.GetAllTasks()
}

// GetTaskDetail returns details of a specific task
func (c *CoreApp) GetTaskDetail(taskID string) *task.Task {
	return c.taskMgr.GetTask(taskID)
}

// GetVideoPath returns the local video path for a task
func (c *CoreApp) GetVideoPath(taskID string) string {
	t := c.taskMgr.GetTask(taskID)
	if t == nil || t.LocalVideo == "" {
		return ""
	}
	return t.LocalVideo
}

// GetFileAsDataURL returns a file as a data URL
func (c *CoreApp) GetFileAsDataURL(filePath string) (string, error) {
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

// ReloadModels reloads model definitions from config file
func (c *CoreApp) ReloadModels() error {
	log.Info("Reloading models from config file")
	return models.ReloadModels()
}

// SaveModels saves current model definitions to config file
func (c *CoreApp) SaveModels() error {
	log.Info("Saving models to config file")
	return models.SaveModels()
}

// ServeFile serves a file for preview (used by both desktop and web modes)
func (c *CoreApp) ServeFile(w http.ResponseWriter, r *http.Request, filePath string) error {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return fmt.Errorf("invalid path")
	}
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return fmt.Errorf("file not found")
	}
	ext := filepath.Ext(absPath)
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Accept-Ranges", "bytes")
	http.ServeFile(w, r, absPath)
	return nil
}

// GetConfigManager returns the config manager
func (c *CoreApp) GetConfigManager() *config.Manager {
	return c.cfgMgr
}

