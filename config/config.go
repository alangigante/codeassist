package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	Model       string  `json:"model"`
	BaseURL     string  `json:"base_url"`
	Temperature float64 `json:"temperature"`
	TopP        float64 `json:"top_p"`
	TopK        int     `json:"top_k"`
	NumCtx      int     `json:"num_ctx"`
	NumPredict  int     `json:"num_predict"`
}

func Default() Config {
	return Config{
		Model:       "qwen2.5-coder:7b",
		BaseURL:     "http://localhost:11434",
		Temperature: 0.1,
		TopP:        0.9,
		TopK:        40,
		NumCtx:      8192,
		NumPredict:  4096,
	}
}

func configPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".codeassist", "config.json")
}

func Load() Config {
	cfg := Default()

	data, err := os.ReadFile(configPath())
	if err != nil {
		return cfg
	}

	_ = json.Unmarshal(data, &cfg)
	return cfg
}

func (c Config) Save() error {
	path := configPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
