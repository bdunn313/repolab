// Package config manages repolab's persistent configuration stored at
// ~/.config/repolab/config.toml. It provides typed access to settings
// such as the labs directory, templates directory, and registered repos.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

const configFileName = "config"
const configFileType = "toml"

// RepoEntry is a registered repo in the config.
type RepoEntry struct {
	Path string `mapstructure:"path"`
}

// Config holds all repolab configuration.
type Config struct {
	LabsDir      string      `mapstructure:"labs_dir"`
	TemplatesDir string      `mapstructure:"templates_dir"`
	Repos        []RepoEntry `mapstructure:"repos"`
}

// Dir returns the config directory (~/.config/repolab).
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "repolab"), nil
}

// Load reads the config file, returning defaults if it doesn't exist yet.
func Load() (*Config, error) {
	cfgDir, err := Dir()
	if err != nil {
		return nil, err
	}
	return loadFrom(cfgDir)
}

// loadFrom is the testable core of Load, accepting an explicit config directory.
func loadFrom(cfgDir string) (*Config, error) {
	v := viper.New()
	v.SetConfigName(configFileName)
	v.SetConfigType(configFileType)
	v.AddConfigPath(cfgDir)

	home, _ := os.UserHomeDir()
	v.SetDefault("labs_dir", filepath.Join(home, "Labs"))
	v.SetDefault("templates_dir", filepath.Join(home, ".config", "repolab", "templates"))
	v.SetDefault("repos", []RepoEntry{})

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("reading config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	cfg.LabsDir = expandHome(cfg.LabsDir)
	cfg.TemplatesDir = expandHome(cfg.TemplatesDir)

	return &cfg, nil
}

// Save writes the config to disk.
func Save(cfg *Config) error {
	cfgDir, err := Dir()
	if err != nil {
		return err
	}
	return saveToDir(cfg, cfgDir)
}

// saveToDir is the testable core of Save, accepting an explicit config directory.
func saveToDir(cfg *Config, cfgDir string) error {
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		return err
	}

	v := viper.New()
	v.Set("labs_dir", cfg.LabsDir)
	v.Set("templates_dir", cfg.TemplatesDir)
	v.Set("repos", cfg.Repos)

	cfgPath := filepath.Join(cfgDir, configFileName+"."+configFileType)
	v.SetConfigFile(cfgPath)
	v.SetConfigType(configFileType)

	return v.WriteConfigAs(cfgPath)
}

// AddRepo appends a repo path to the registered repos list and saves the config.
func AddRepo(path string) error {
	cfg, err := Load()
	if err != nil {
		return err
	}
	cfg.Repos = append(cfg.Repos, RepoEntry{Path: path})
	return Save(cfg)
}

// RemoveRepo removes a repo by path from the registered repos list and saves the config.
func RemoveRepo(path string) error {
	cfg, err := Load()
	if err != nil {
		return err
	}
	filtered := []RepoEntry{}
	for _, r := range cfg.Repos {
		if r.Path != path {
			filtered = append(filtered, r)
		}
	}
	cfg.Repos = filtered
	return Save(cfg)
}

func expandHome(path string) string {
	if path == "" {
		return path
	}
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return path
}
