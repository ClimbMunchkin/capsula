package main

import (
	"gopkg.in/yaml.v3"
	"os"
)

type Config struct {
	WatchDir        string `yaml:"watch_dir"`
	Endpoint        string `yaml:"endpoint"`
	Model           string `yaml:"model"`
	Instruction     string `yaml:"instruction"`
	RemoveProcessed bool   `yaml:"remove_processed"`
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
