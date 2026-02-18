package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type App struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Command string `json:"command"`
	Port    int    `json:"port,omitempty"` // Preferred port (0 = auto-assign each run)
}

type Config struct {
	Apps map[string]App `json:"apps"`
}

func getConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	teaDir := filepath.Join(configDir, "tea")
	if err := os.MkdirAll(teaDir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(teaDir, "apps.json"), nil
}

func LoadConfig() (*Config, error) {
	path, err := getConfigPath()
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return &Config{Apps: make(map[string]App)}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if cfg.Apps == nil {
		cfg.Apps = make(map[string]App)
	}

	return &cfg, nil
}

func SaveConfig(cfg *Config) error {
	path, err := getConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func (c *Config) AddApp(name, path, command string, port int) {
	c.Apps[name] = App{
		Name:    name,
		Path:    path,
		Command: command,
		Port:    port,
	}
}

func (c *Config) GetApp(name string) (App, bool) {
	app, ok := c.Apps[name]
	return app, ok
}

func (c *Config) RemoveApp(name string) {
	delete(c.Apps, name)
}

func (c *Config) FindAppByPath(path string) (App, bool) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return App{}, false
	}
	for _, app := range c.Apps {
		if app.Path == absPath {
			return app, true
		}
	}
	return App{}, false
}
