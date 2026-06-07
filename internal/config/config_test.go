package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReturnsDefaultsWhenConfigMissing(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(cfg.Tools) != 4 || cfg.Tools[0] != "git" {
		t.Fatalf("unexpected default tools: %#v", cfg.Tools)
	}
	if cfg.MinDiskGB != 5 {
		t.Fatalf("unexpected default min disk: %d", cfg.MinDiskGB)
	}
}

func TestLoadOverridesDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "envdoctor.json")
	body := `{
		"tools": ["git"],
		"commands": [{"name": "go version", "command": "go", "args": ["version"], "timeoutSeconds": 3}],
		"ports": [5432],
		"envVars": ["PATH", "GOPATH"],
		"minDiskGB": 2,
		"diskChecks": [{"path": ".", "minGB": 1}]
	}`
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(cfg.Tools) != 1 || cfg.Tools[0] != "git" {
		t.Fatalf("tools were not overridden: %#v", cfg.Tools)
	}
	if len(cfg.Commands) != 1 || cfg.Commands[0].Command != "go" {
		t.Fatalf("commands were not overridden: %#v", cfg.Commands)
	}
	if len(cfg.Ports) != 1 || cfg.Ports[0] != 5432 {
		t.Fatalf("ports were not overridden: %#v", cfg.Ports)
	}
	if len(cfg.EnvVars) != 2 || cfg.EnvVars[1] != "GOPATH" {
		t.Fatalf("env vars were not overridden: %#v", cfg.EnvVars)
	}
	if cfg.MinDiskGB != 2 {
		t.Fatalf("min disk was not overridden: %d", cfg.MinDiskGB)
	}
	if len(cfg.DiskChecks) != 1 || cfg.DiskChecks[0].Path != "." {
		t.Fatalf("disk checks were not overridden: %#v", cfg.DiskChecks)
	}
}

func TestLoadValidatesInvalidPort(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "envdoctor.json")
	if err := os.WriteFile(path, []byte(`{"ports": [70000]}`), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("expected invalid port to fail validation")
	}
}

func TestLoadSkipDefaultUsesOnlyExplicitConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "envdoctor.json")
	if err := os.WriteFile(path, []byte(`{"skipDefault": true, "envVars": ["PATH"]}`), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(cfg.Tools) != 0 || len(cfg.Ports) != 0 || cfg.MinDiskGB != 0 {
		t.Fatalf("defaults were not skipped: %#v", cfg)
	}
	if len(cfg.EnvVars) != 1 || cfg.EnvVars[0] != "PATH" {
		t.Fatalf("explicit env vars were not retained: %#v", cfg.EnvVars)
	}
}
