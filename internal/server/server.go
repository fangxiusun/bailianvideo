package server

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bailianvideo/internal/config"
	"bailianvideo/internal/core"
	"bailianvideo/internal/log"
)

// Server provides HTTP API for web mode
type Server struct {
	coreApp     *core.CoreApp
	hub         *Hub
	mux         *http.ServeMux
	addr        string
	frontendDir string
	embedFS     fs.FS
}

// New creates a new HTTP server with filesystem frontend
func New(coreApp *core.CoreApp, addr string) *Server {
	frontendDir := findFrontendDir()
	log.Info("Frontend directory: %s", frontendDir)

	s := &Server{
		coreApp:     coreApp,
		hub:         NewHub(),
		mux:         http.NewServeMux(),
		addr:        addr,
		frontendDir: frontendDir,
	}
	s.setupRoutes()
	return s
}

// NewWithEmbed creates a new HTTP server with embedded frontend
func NewWithEmbed(coreApp *core.CoreApp, addr string, embedFS fs.FS) *Server {
	s := &Server{
		coreApp: coreApp,
		hub:     NewHub(),
		mux:     http.NewServeMux(),
		addr:    addr,
		embedFS: embedFS,
	}
	s.setupRoutes()
	return s
}

func findFrontendDir() string {
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		candidate := filepath.Join(exeDir, "frontend", "dist")
		if dirExists(candidate) {
			return candidate
		}
		candidate = filepath.Join(exeDir, "..", "frontend", "dist")
		if dirExists(candidate) {
			return candidate
		}
	}

	cwd, err := os.Getwd()
	if err == nil {
		candidate := filepath.Join(cwd, "frontend", "dist")
		if dirExists(candidate) {
			return candidate
		}
	}

	return "frontend/dist"
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func (s *Server) setupRoutes() {
	corsHandler := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next(w, r)
		}
	}

	s.mux.HandleFunc("/api/config", corsHandler(s.handleConfig))
	s.mux.HandleFunc("/api/config/test-minio", corsHandler(s.handleTestMinIO))
	s.mux.HandleFunc("/api/models", corsHandler(s.handleModels))
	s.mux.HandleFunc("/api/models/reload", corsHandler(s.handleReloadModels))
	s.mux.HandleFunc("/api/tasks", corsHandler(s.handleTasks))
	s.mux.HandleFunc("/api/tasks/submit", corsHandler(s.handleSubmitTask))
	s.mux.HandleFunc("/api/tasks/detail", corsHandler(s.handleTaskDetail))
	s.mux.HandleFunc("/api/file/preview", corsHandler(s.handleFilePreview))
	s.mux.HandleFunc("/api/file/data-url", corsHandler(s.handleFileDataURL))
	s.mux.HandleFunc("/api/file/upload", corsHandler(s.handleFileUpload))
	s.mux.HandleFunc("/api/file/sha256", corsHandler(s.handleFileSHA256))
	s.mux.HandleFunc("/ws/tasks", corsHandler(s.handleWebSocket))
	s.mux.HandleFunc("/", corsHandler(s.handleStatic))
}

// Start starts the HTTP server
func (s *Server) Start() error {
	go s.hub.Run()
	go s.listenTaskEvents()
	log.Info("HTTP server starting on %s", s.addr)
	return http.ListenAndServe(s.addr, s.mux)
}

func (s *Server) listenTaskEvents() {
	for ev := range s.coreApp.GetTaskManager().Events() {
		log.Info("Task event: id=%s status=%s", ev.TaskID, string(ev.Status))
		taskData, _ := json.Marshal(ev.Task)
		s.hub.Broadcast(taskData)
	}
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		cfg := s.coreApp.LoadConfig()
		writeJSON(w, cfg)
	case "PUT", "POST":
		var cfg config.Config
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			writeError(w, http.StatusBadRequest, "invalid config: "+err.Error())
			return
		}
		if err := s.coreApp.SaveConfig(cfg); err != nil {
			writeError(w, http.StatusInternalServerError, "save failed: "+err.Error())
			return
		}
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleTestMinIO(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var cfg config.Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeError(w, http.StatusBadRequest, "invalid config: "+err.Error())
		return
	}
	if err := s.coreApp.TestMinIOConnection(cfg); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	modelName := r.URL.Query().Get("name")
	if modelName != "" {
		info, ok := s.coreApp.GetModelInfo(modelName)
		if !ok {
			writeError(w, http.StatusNotFound, "model not found")
			return
		}
		writeJSON(w, info)
		return
	}
	names := s.coreApp.GetModelNames()
	writeJSON(w, names)
}

func (s *Server) handleReloadModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := s.coreApp.ReloadModels(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	tasks := s.coreApp.GetTaskList()
	writeJSON(w, tasks)
}

func (s *Server) handleTaskDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	taskID := r.URL.Query().Get("id")
	if taskID == "" {
		writeError(w, http.StatusBadRequest, "missing task id")
		return
	}
	task := s.coreApp.GetTaskDetail(taskID)
	if task == nil {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, task)
}

func (s *Server) handleSubmitTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	task, err := s.coreApp.SubmitVideoTask(string(body))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, task)
}

func (s *Server) handleFilePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		writeError(w, http.StatusBadRequest, "missing path")
		return
	}
	if err := s.coreApp.ServeFile(w, r, filePath); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
	}
}

func (s *Server) handleFileDataURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		writeError(w, http.StatusBadRequest, "missing path")
		return
	}
	dataURL, err := s.coreApp.GetFileAsDataURL(filePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]string{"data_url": dataURL})
}

func (s *Server) handleFileUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse form: "+err.Error())
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file")
		return
	}
	defer file.Close()

	tempDir := filepath.Join(os.TempDir(), "bailianvideo")
	os.MkdirAll(tempDir, 0755)
	tempPath := filepath.Join(tempDir, header.Filename)

	out, err := os.Create(tempPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create temp file")
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save file")
		return
	}

	hash, err := s.coreApp.ComputeFileSHA256(tempPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to compute hash")
		return
	}

	result, err := s.coreApp.UploadFileToMinIO(tempPath, hash)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "upload failed: "+err.Error())
		return
	}
	writeJSON(w, result)
}

func (s *Server) handleFileSHA256(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		writeError(w, http.StatusBadRequest, "missing path")
		return
	}
	hash, err := s.coreApp.ComputeFileSHA256(filePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]string{"sha256": hash})
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	ServeWs(s.hub, w, r)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/" {
		path = "/index.html"
	}

	// Clean the path
	cleanPath := filepath.Clean(path)
	if strings.Contains(cleanPath, "..") {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	// Check if this is a file request (has extension)
	ext := filepath.Ext(cleanPath)
	isFileRequest := ext != ""

	if s.embedFS != nil {
		// Use embedded filesystem
		fsPath := strings.TrimPrefix(filepath.ToSlash(cleanPath), "/")
		file, err := s.embedFS.Open(fsPath)
		if err == nil {
			defer file.Close()
			if seeker, ok := file.(io.ReadSeeker); ok {
				http.ServeContent(w, r, path, time.Time{}, seeker)
				return
			}
		}

		// Only fallback to index.html for SPA routes (not file requests)
		if !isFileRequest {
			indexFile, err := s.embedFS.Open("index.html")
			if err != nil {
				http.Error(w, "index.html not found", http.StatusInternalServerError)
				return
			}
			defer indexFile.Close()
			if seeker, ok := indexFile.(io.ReadSeeker); ok {
				http.ServeContent(w, r, "/index.html", time.Time{}, seeker)
			}
			return
		}

		// File not found
		http.Error(w, "File not found: "+path, http.StatusNotFound)
		return
	}

	// Use filesystem
	filePath := filepath.Join(s.frontendDir, filepath.FromSlash(cleanPath))
	if _, err := os.Stat(filePath); err == nil {
		http.ServeFile(w, r, filePath)
		return
	}

	// Only fallback to index.html for SPA routes
	if !isFileRequest {
		indexPath := filepath.Join(s.frontendDir, "index.html")
		http.ServeFile(w, r, indexPath)
		return
	}

	http.Error(w, "File not found: "+path, http.StatusNotFound)
}

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

