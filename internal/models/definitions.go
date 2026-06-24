package models

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

// ModelInfo represents a video generation model configuration
type ModelInfo struct {
	Name           string            `json:"name"`
	Description    string            `json:"description"`
	HelpLink       string            `json:"help_link"`
	Resolutions    []string          `json:"resolutions"`
	DefaultRes     string            `json:"default_resolution"`
	Ratio          *FieldConfig      `json:"ratio,omitempty"`
	DurationRange  DurationRange     `json:"duration_range"`
	HasWatermark   bool              `json:"has_watermark"`
	HasSeed        bool              `json:"has_seed"`
	AudioSetting   *FieldConfig      `json:"audio_setting,omitempty"`
	PromptExtend   *FieldConfig      `json:"prompt_extend,omitempty"`
	Audio          *FieldConfig      `json:"audio,omitempty"`
	ShotType       *FieldConfig      `json:"shot_type,omitempty"`
	NegativePrompt *FieldConfig      `json:"negative_prompt,omitempty"`
	MediaTypes     []MediaTypeConfig `json:"media_types"`
}

type FieldConfig struct {
	Visible bool     `json:"visible"`
	Options []string `json:"options,omitempty"`
	Default string   `json:"default,omitempty"`
}

type DurationRange struct {
	Min      int   `json:"min"`
	Max      int   `json:"max"`
	Step     int   `json:"step"`
	Discrete []int `json:"discrete,omitempty"`
	IsRange  bool  `json:"is_range"`
}

type MediaTypeConfig struct {
	Type        string   `json:"type"`
	Label       string   `json:"label"`
	AcceptTypes string   `json:"accept_types"`
	Extensions  []string `json:"extensions"`
	MaxCount    int      `json:"max_count"`
	Required    bool     `json:"required"`
}

// ModelMap is the global model definitions registry
var ModelMap map[string]ModelInfo

// dataDir is the directory where model config file is stored
var dataDir string

func init() {
	ModelMap = make(map[string]ModelInfo)
}

// InitModels initializes model configurations from file or built-in defaults
func InitModels(dir string) error {
	dataDir = dir
	configPath := filepath.Join(dir, "models.json")

	// Check if config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// Write built-in models to config file
		ModelMap = getBuiltinModels()
		return saveModelsToFile(configPath)
	}

	// Load from config file
	return loadModelsFromFile(configPath)
}

// getBuiltinModels returns the built-in model definitions
func getBuiltinModels() map[string]ModelInfo {
	return map[string]ModelInfo{
		"wan2.7-t2v": {
			Name:           "wan2.7-t2v",
			Description:    "万相2.7-文生视频模型基于文本提示词，生成一段流畅的视频",
			HelpLink:       "https://bailian.console.aliyun.com/cn-beijing?tab=api#/api/?type=model&url=2865250",
			Resolutions:    []string{"720P", "1080P"},
			DefaultRes:     "1080P",
			Ratio:          &FieldConfig{Visible: true, Options: []string{"16:9", "9:16", "1:1", "4:3", "3:4"}, Default: "16:9"},
			DurationRange:  DurationRange{Min: 2, Max: 15, Step: 1, IsRange: true},
			HasWatermark:   false,
			HasSeed:        true,
			AudioSetting:   &FieldConfig{Visible: false},
			PromptExtend:   &FieldConfig{Visible: true, Default: "true"},
			Audio:          &FieldConfig{Visible: false},
			ShotType:       &FieldConfig{Visible: false},
			NegativePrompt: &FieldConfig{Visible: false},
			MediaTypes: []MediaTypeConfig{
				{Type: "audio_url", Label: "音频文件", AcceptTypes: "audio/*", Extensions: []string{".wav", ".mp3"}, MaxCount: 1, Required: false},
			},
		},
		"wan2.1-i2v-plus": {
			Name:           "wan2.1-i2v-plus",
			Description:    "通义万相 图生视频模型，支持将图片转换为高质量视频。支持首帧和尾帧控制。",
			HelpLink:       "https://help.aliyun.com/zh/model-studio/text-to-video",
			Resolutions:    []string{"480P", "720P", "1080P"},
			DefaultRes:     "720P",
			Ratio:          &FieldConfig{Visible: true, Options: []string{"16:9", "9:16", "1:1"}, Default: "16:9"},
			DurationRange:  DurationRange{Min: 5, Max: 10, Step: 1, IsRange: true},
			HasWatermark:   false,
			HasSeed:        true,
			AudioSetting:   &FieldConfig{Visible: false},
			PromptExtend:   &FieldConfig{Visible: true, Default: "true"},
			Audio:          &FieldConfig{Visible: false},
			ShotType:       &FieldConfig{Visible: false},
			NegativePrompt: &FieldConfig{Visible: true},
			MediaTypes: []MediaTypeConfig{
				{Type: "img_url", Label: "参考图片", AcceptTypes: "image/*", Extensions: []string{".jpg", ".jpeg", ".png", ".webp"}, MaxCount: 1, Required: true},
			},
		},
		"wan2.1-t2v-plus": {
			Name:           "wan2.1-t2v-plus",
			Description:    "通义万相 文生视频模型，支持从文本描述生成高质量视频内容。",
			HelpLink:       "https://help.aliyun.com/zh/model-studio/text-to-video",
			Resolutions:    []string{"480P", "720P", "1080P"},
			DefaultRes:     "720P",
			Ratio:          &FieldConfig{Visible: true, Options: []string{"16:9", "9:16", "1:1", "4:3", "3:4"}, Default: "16:9"},
			DurationRange:  DurationRange{Min: 5, Max: 10, Step: 1, IsRange: true},
			HasWatermark:   false,
			HasSeed:        true,
			AudioSetting:   &FieldConfig{Visible: false},
			PromptExtend:   &FieldConfig{Visible: true, Default: "true"},
			Audio:          &FieldConfig{Visible: false},
			ShotType:       &FieldConfig{Visible: false},
			NegativePrompt: &FieldConfig{Visible: true},
			MediaTypes:     []MediaTypeConfig{},
		},
		"wan2.1-flf2v-plus": {
			Name:           "wan2.1-flf2v-plus",
			Description:    "通义万相 首尾帧控制视频生成模型，通过指定首帧和尾帧图片生成过渡视频。",
			HelpLink:       "https://help.aliyun.com/zh/model-studio/text-to-video",
			Resolutions:    []string{"480P", "720P", "1080P"},
			DefaultRes:     "720P",
			Ratio:          &FieldConfig{Visible: true, Options: []string{"16:9", "9:16", "1:1"}, Default: "16:9"},
			DurationRange:  DurationRange{Min: 5, Max: 10, Step: 1, IsRange: true},
			HasWatermark:   false,
			HasSeed:        true,
			AudioSetting:   &FieldConfig{Visible: false},
			PromptExtend:   &FieldConfig{Visible: true, Default: "true"},
			Audio:          &FieldConfig{Visible: false},
			ShotType:       &FieldConfig{Visible: false},
			NegativePrompt: &FieldConfig{Visible: true},
			MediaTypes: []MediaTypeConfig{
				{Type: "img_url", Label: "参考图片", AcceptTypes: "image/*", Extensions: []string{".jpg", ".jpeg", ".png", ".webp"}, MaxCount: 1, Required: true},
			},
		},
		"wan2.1-i2v-turbo": {
			Name:           "wan2.1-i2v-turbo",
			Description:    "通义万相 图生视频Turbo模型，快速将图片转为视频。",
			HelpLink:       "https://help.aliyun.com/zh/model-studio/text-to-video",
			Resolutions:    []string{"480P", "720P"},
			DefaultRes:     "720P",
			Ratio:          &FieldConfig{Visible: true, Options: []string{"16:9", "9:16", "1:1"}, Default: "16:9"},
			DurationRange:  DurationRange{Min: 5, Max: 5, Step: 1, IsRange: false, Discrete: []int{5}},
			HasWatermark:   false,
			HasSeed:        true,
			AudioSetting:   &FieldConfig{Visible: false},
			PromptExtend:   &FieldConfig{Visible: true, Default: "true"},
			Audio:          &FieldConfig{Visible: false},
			ShotType:       &FieldConfig{Visible: false},
			NegativePrompt: &FieldConfig{Visible: true},
			MediaTypes: []MediaTypeConfig{
				{Type: "img_url", Label: "参考图片", AcceptTypes: "image/*", Extensions: []string{".jpg", ".jpeg", ".png", ".webp"}, MaxCount: 1, Required: true},
			},
		},
		"happyhorse-1.0-video-edit": {
			Name:           "happyhorse-1.0-video-edit",
			Description:    "视频编辑模型，支持通过文本prompt对视频内容进行编辑修改。可配合参考图片使用。",
			HelpLink:       "https://help.aliyun.com/zh/model-studio/video-edit",
			Resolutions:    []string{"480P", "720P", "1080P"},
			DefaultRes:     "720P",
			Ratio:          &FieldConfig{Visible: true, Options: []string{"16:9", "9:16", "1:1", "4:3", "3:4", "4:5", "5:4"}, Default: "16:9"},
			DurationRange:  DurationRange{Min: 5, Max: 30, Step: 1, IsRange: true},
			HasWatermark:   true,
			HasSeed:        true,
			AudioSetting:   &FieldConfig{Visible: true, Options: []string{"auto", "origin"}, Default: "auto"},
			PromptExtend:   &FieldConfig{Visible: true, Default: "true"},
			Audio:          &FieldConfig{Visible: true, Default: "false"},
			ShotType:       &FieldConfig{Visible: true, Options: []string{"single", "multi"}, Default: "single"},
			NegativePrompt: &FieldConfig{Visible: false},
			MediaTypes: []MediaTypeConfig{
				{Type: "video", Label: "输入视频", AcceptTypes: "video/*", Extensions: []string{".mp4", ".avi", ".mov", ".webm"}, MaxCount: 1, Required: true},
				{Type: "reference_image", Label: "参考图片", AcceptTypes: "image/*", Extensions: []string{".jpg", ".jpeg", ".png", ".webp"}, MaxCount: 3, Required: false},
				{Type: "audio", Label: "音频", AcceptTypes: "audio/*", Extensions: []string{".mp3", ".wav", ".aac", ".m4a"}, MaxCount: 1, Required: false},
			},
		},
		"wan2.1-vace-plus": {
			Name:           "wan2.1-vace-plus",
			Description:    "视频创作编辑模型，支持视频编辑、视频扩展、视频拼接等多种视频处理能力。",
			HelpLink:       "https://help.aliyun.com/zh/model-studio/video-edit",
			Resolutions:    []string{"480P", "720P", "1080P"},
			DefaultRes:     "720P",
			Ratio:          &FieldConfig{Visible: true, Options: []string{"16:9", "9:16", "1:1", "4:3", "3:4", "4:5", "5:4", "9:21", "21:9"}, Default: "16:9"},
			DurationRange:  DurationRange{Min: 5, Max: 60, Step: 5, IsRange: true},
			HasWatermark:   true,
			HasSeed:        true,
			AudioSetting:   &FieldConfig{Visible: true, Options: []string{"auto", "origin"}, Default: "auto"},
			PromptExtend:   &FieldConfig{Visible: true, Default: "true"},
			Audio:          &FieldConfig{Visible: false},
			ShotType:       &FieldConfig{Visible: true, Options: []string{"single", "multi"}, Default: "single"},
			NegativePrompt: &FieldConfig{Visible: true},
			MediaTypes: []MediaTypeConfig{
				{Type: "video", Label: "输入视频", AcceptTypes: "video/*", Extensions: []string{".mp4", ".avi", ".mov", ".webm"}, MaxCount: 1, Required: true},
				{Type: "ref_image_url", Label: "参考图片", AcceptTypes: "image/*", Extensions: []string{".jpg", ".jpeg", ".png", ".webp"}, MaxCount: 5, Required: false},
				{Type: "first_frame_url", Label: "首帧图片", AcceptTypes: "image/*", Extensions: []string{".jpg", ".jpeg", ".png", ".webp"}, MaxCount: 1, Required: false},
				{Type: "last_frame_url", Label: "尾帧图片", AcceptTypes: "image/*", Extensions: []string{".jpg", ".jpeg", ".png", ".webp"}, MaxCount: 1, Required: false},
				{Type: "audio", Label: "音频", AcceptTypes: "audio/*", Extensions: []string{".mp3", ".wav", ".aac", ".m4a"}, MaxCount: 1, Required: false},
			},
		},
	}
}

// loadModelsFromFile loads model definitions from a JSON file
func loadModelsFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var models map[string]ModelInfo
	if err := json.Unmarshal(data, &models); err != nil {
		return err
	}
	ModelMap = models
	return nil
}

// saveModelsToFile saves current model definitions to a JSON file
func saveModelsToFile(path string) error {
	data, err := json.MarshalIndent(ModelMap, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// ReloadModels reloads model definitions from the config file
func ReloadModels() error {
	if dataDir == "" {
		return nil
	}
	configPath := filepath.Join(dataDir, "models.json")
	return loadModelsFromFile(configPath)
}

// SaveModels saves current model definitions to the config file
func SaveModels() error {
	if dataDir == "" {
		return nil
	}
	configPath := filepath.Join(dataDir, "models.json")
	return saveModelsToFile(configPath)
}

// GetModelNames returns a sorted list of all model names
func GetModelNames() []string {
	names := make([]string, 0, len(ModelMap))
	for name := range ModelMap {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// GetModelInfo returns model info by name
func GetModelInfo(name string) (ModelInfo, bool) {
	info, ok := ModelMap[name]
	return info, ok
}