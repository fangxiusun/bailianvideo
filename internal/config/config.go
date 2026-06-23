package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type Config struct {
	// New API settings
	APIHost string `json:"api_host"`
	APIToken string `json:"api_token"`

	// MinIO settings
	MinIOEndpoint  string `json:"minio_endpoint"`
	MinIOAccessKey string `json:"minio_access_key"`
	MinIOSecretKey string `json:"minio_secret_key"`
	MinIOBucket    string `json:"minio_bucket"`
	MinIOUseSSL    bool   `json:"minio_use_ssl"`
}

type Manager struct {
	mu       sync.RWMutex
	config   Config
	filePath string
}

func NewManager() *Manager {
	homeDir, _ := os.UserHomeDir()
	configDir := filepath.Join(homeDir, ".bailianvideo")
	os.MkdirAll(configDir, 0755)
	return &Manager{
		filePath: filepath.Join(configDir, "config.json"),
	}
}

func (m *Manager) filePath_() string {
	return m.filePath
}

func (m *Manager) Load() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()

	data, err := os.ReadFile(m.filePath)
	if err != nil {
		return m.config
	}
	json.Unmarshal(data, &m.config)
	return m.config
}

func (m *Manager) Save(cfg Config) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.config = cfg
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.filePath, data, 0644)
}

func (m *Manager) Get() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config
}
