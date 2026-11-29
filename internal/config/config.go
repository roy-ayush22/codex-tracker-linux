package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type Config struct {
	RefreshSeconds       int       `json:"refreshSeconds"`
	NotificationsEnabled bool      `json:"notificationsEnabled"`
	Thresholds           []float64 `json:"thresholds"`
}

func Defaults() Config {
	return Config{RefreshSeconds: 60, NotificationsEnabled: false, Thresholds: []float64{75, 90, 95}}
}
func Load() Config {
	c := Defaults()
	root := os.Getenv("XDG_CONFIG_HOME")
	if root == "" {
		h, e := os.UserHomeDir()
		if e != nil {
			return c
		}
		root = filepath.Join(h, ".config")
	}
	b, e := os.ReadFile(filepath.Join(root, "codex-usage-monitor", "config.json"))
	if e != nil {
		return c
	}
	_ = json.Unmarshal(b, &c)
	if c.RefreshSeconds < 15 || c.RefreshSeconds > 3600 {
		c.RefreshSeconds = 60
	}
	if c.Thresholds == nil {
		c.Thresholds = Defaults().Thresholds
	}
	return c
}
func (c Config) Interval() time.Duration { return time.Duration(c.RefreshSeconds) * time.Second }
