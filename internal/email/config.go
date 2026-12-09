package email

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Password string `json:"password"`
	SMTPHost string `json:"smtp_host"`
	SMTPPort int    `json:"smtp_port"`
	From     string `json:"from"`
}

func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".email"
	}
	return filepath.Join(home, ".email")
}

func LoadConfig(path string) (Config, error) {
	if path == "" {
		path = DefaultConfigPath()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read email config %s: %w", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse email config: %w", err)
	}
	if cfg.From == "" || cfg.Password == "" || cfg.SMTPHost == "" || cfg.SMTPPort == 0 {
		return Config{}, fmt.Errorf("email config incomplete (from, password, smtp_host, smtp_port required)")
	}
	return cfg, nil
}
