package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"

	"bailianvideo/internal/core"
	"bailianvideo/internal/log"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App wraps CoreApp for desktop mode with Wails integration
type App struct {
	*core.CoreApp
	ctx            context.Context
	fileServer     *http.Server
	fileServerPort int
}

// NewApp creates a new desktop App instance
func NewApp() *App {
	dataDir := core.GetDataDir()
	return &App{
		CoreApp: core.NewCoreApp(dataDir),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	log.Info("Desktop application startup")

	if err := a.CoreApp.Init(); err != nil {
		log.Error("Failed to initialize CoreApp: %v", err)
	}

	a.startFileServer()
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
		if err := a.CoreApp.ServeFile(w, r, filePath); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
		}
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

func (a *App) listenTaskEvents() {
	for ev := range a.CoreApp.GetTaskManager().Events() {
		log.Info("Task event: id=%s status=%s", ev.TaskID, string(ev.Status))
		taskData, _ := json.Marshal(ev.Task)
		runtime.EventsEmit(a.ctx, "task:"+string(ev.Status), string(taskData))
		runtime.EventsEmit(a.ctx, "task:updated", string(taskData))
	}
}

func (a *App) shutdown(ctx context.Context) {
	log.Info("Desktop application shutting down")
	if a.fileServer != nil {
		a.fileServer.Close()
	}
	a.CoreApp.Shutdown()
}

// GetFilePreviewURL returns a local URL for file preview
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

// OpenVideoFile opens a video file with the system default application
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

// OpenFileDialog opens a file dialog for selecting files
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
		Title:   mediaType,
		Filters: filters,
	})
	if err != nil {
		return "", err
	}
	return filePath, nil
}



// ShowError shows an error dialog
func (a *App) ShowError(title, message string) {
	runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
		Type:    runtime.ErrorDialog,
		Title:   title,
		Message: message,
	})
}

// ShowInfo shows an info dialog
func (a *App) ShowInfo(title, message string) {
	runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
		Type:    runtime.InfoDialog,
		Title:   title,
		Message: message,
	})
}
