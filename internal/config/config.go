package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
)

type Config struct {
	Tools       []string   `json:"tools"`
	Commands    []Command `json:"commands"`
	Ports       []int      `json:"ports"`
	EnvVars     []string   `json:"envVars"`
	DiskChecks  []DiskRule `json:"diskChecks"`
	MinDiskGB   int64      `json:"minDiskGB"`
	SkipDefault bool       `json:"skipDefault"`
}

type Command struct {
	Name           string   `json:"name"`
	Command        string   `json:"command"`
	Args           []string `json:"args"`
	ExpectExitCode int      `json:"expectExitCode"`
	TimeoutSeconds int      `json:"timeoutSeconds"`
}

type DiskRule struct {
	Path  string `json:"path"`
	MinGB int64  `json:"minGB"`
}

func Default() Config {
	homeVar := "HOME"
	if runtime.GOOS == "windows" {
		homeVar = "USERPROFILE"
	}

	return Config{
		Tools:     []string{"git", "node", "python", "docker"},
		Ports:     []int{3000, 5000, 8000, 8080},
		EnvVars:   []string{"PATH", homeVar},
		MinDiskGB: 5,
	}
}

func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		path = "envdoctor.json"
	}

	fileCfg, err := read(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, err
	}

	if fileCfg.SkipDefault {
		cfg = Config{}
	}
	merge(&cfg, fileCfg)
	if err := Validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func read(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func merge(base *Config, override Config) {
	if override.Tools != nil {
		base.Tools = override.Tools
	}
	if override.Commands != nil {
		base.Commands = override.Commands
	}
	if override.Ports != nil {
		base.Ports = override.Ports
	}
	if override.EnvVars != nil {
		base.EnvVars = override.EnvVars
	}
	if override.DiskChecks != nil {
		base.DiskChecks = override.DiskChecks
	}
	if override.MinDiskGB > 0 {
		base.MinDiskGB = override.MinDiskGB
	}
	base.SkipDefault = override.SkipDefault
}

func Validate(cfg Config) error {
	for i, tool := range cfg.Tools {
		if strings.TrimSpace(tool) == "" {
			return fmt.Errorf("tools[%d] must not be empty", i)
		}
	}
	for i, command := range cfg.Commands {
		if strings.TrimSpace(command.Command) == "" {
			return fmt.Errorf("commands[%d].command must not be empty", i)
		}
		if command.TimeoutSeconds < 0 {
			return fmt.Errorf("commands[%d].timeoutSeconds must not be negative", i)
		}
	}
	for i, port := range cfg.Ports {
		if port < 1 || port > 65535 {
			return fmt.Errorf("ports[%d] must be between 1 and 65535", i)
		}
	}
	for i, name := range cfg.EnvVars {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("envVars[%d] must not be empty", i)
		}
	}
	if cfg.MinDiskGB < 0 {
		return errors.New("minDiskGB must not be negative")
	}
	for i, rule := range cfg.DiskChecks {
		if strings.TrimSpace(rule.Path) == "" {
			return fmt.Errorf("diskChecks[%d].path must not be empty", i)
		}
		if rule.MinGB < 0 {
			return fmt.Errorf("diskChecks[%d].minGB must not be negative", i)
		}
	}
	return nil
}
