package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Google      GoogleConfig      `yaml:"google"`
	Taskwarrior TaskwarriorConfig `yaml:"taskwarrior"`
	Sync        SyncConfig        `yaml:"sync"`
}

type GoogleConfig struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	TaskListID   string `yaml:"task_list_id"`
}

type TaskwarriorConfig struct {
	DataLocation string   `yaml:"data_location"`
	TaskBin      string   `yaml:"task_bin"`
	Filter       []string `yaml:"filter"`
}

type SyncConfig struct {
	ConflictStrategy     string `yaml:"conflict_strategy"`
	SyncCompleted        bool   `yaml:"sync_completed"`
	MaxCompletedAgeDays  int    `yaml:"max_completed_age_days"`
	DeletedTasksBehavior string `yaml:"deleted_tasks_behavior"`
}

func DefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		Google: GoogleConfig{
			TaskListID: "@default",
		},
		Taskwarrior: TaskwarriorConfig{
			DataLocation: filepath.Join(home, ".task"),
			TaskBin:      "task",
			Filter:       []string{"+remind"},
		},
		Sync: SyncConfig{
			ConflictStrategy:     "last_write_wins",
			SyncCompleted:        true,
			MaxCompletedAgeDays:  30,
			DeletedTasksBehavior: "delete",
		},
	}
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return cfg, nil
}

func (c *Config) Save(path string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create config dir: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

func ConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "tw-gsync", "config.yaml"), nil
}
