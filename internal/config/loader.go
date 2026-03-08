package config

import (
	"os"

	"gopkg.in/yaml.v3"
	"github.com/Lucifer07/procman/internal/models"
)

type Config struct {
	Processes []ProcessConfig `yaml:"processes"`
}

type ProcessConfig struct {
	Name         string            `yaml:"name"`
	Command      string            `yaml:"command"`
	WorkingDir   string            `yaml:"working_dir"`
	AutoRestart  bool              `yaml:"autorestart"`
	MaxRestarts  int               `yaml:"max_restarts"`
	RestartDelay int               `yaml:"restart_delay"`
	Env          map[string]string `yaml:"env"`
	Group        string            `yaml:"group"`
}

func LoadFromFile(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (pc *ProcessConfig) ToProcess() *models.Process {
	return &models.Process{
		Name:         pc.Name,
		Command:      pc.Command,
		WorkingDir:   pc.WorkingDir,
		AutoRestart:  pc.AutoRestart,
		MaxRestarts:  pc.MaxRestarts,
		RestartDelay: pc.RestartDelay,
		Env:          pc.Env,
		Group:        pc.Group,
	}
}
