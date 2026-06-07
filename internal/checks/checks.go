package checks

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/yanqr213/envdoctor/internal/config"
)

type Status string

const (
	StatusOK   Status = "ok"
	StatusWarn Status = "warn"
	StatusFail Status = "fail"
)

type Result struct {
	Name    string `json:"name"`
	Target  string `json:"target"`
	Status  Status `json:"status"`
	Message string `json:"message"`
}

type Summary struct {
	OK    int `json:"ok"`
	Warn  int `json:"warn"`
	Fail  int `json:"fail"`
	Total int `json:"total"`
}

type Report struct {
	Summary Summary  `json:"summary"`
	Results []Result `json:"results"`
}

func Run(ctx context.Context, cfg config.Config) Report {
	var results []Result

	for _, tool := range cfg.Tools {
		results = append(results, Tool(tool))
	}
	for _, command := range cfg.Commands {
		results = append(results, Command(ctx, command))
	}
	for _, port := range cfg.Ports {
		results = append(results, Port(ctx, port))
	}
	for _, name := range cfg.EnvVars {
		results = append(results, EnvVar(name))
	}

	diskChecks := cfg.DiskChecks
	if len(diskChecks) == 0 && cfg.MinDiskGB > 0 {
		diskChecks = []config.DiskRule{{Path: ".", MinGB: cfg.MinDiskGB}}
	}
	for _, rule := range diskChecks {
		results = append(results, Disk(rule.Path, rule.MinGB))
	}

	return Report{Summary: summarize(results), Results: results}
}

func Tool(name string) Result {
	path, err := exec.LookPath(name)
	if err != nil {
		return Result{
			Name:    "tool",
			Target:  name,
			Status:  StatusFail,
			Message: "not found in PATH",
		}
	}

	return Result{
		Name:    "tool",
		Target:  name,
		Status:  StatusOK,
		Message: path,
	}
}

func Command(ctx context.Context, rule config.Command) Result {
	timeout := time.Duration(rule.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	if ctx == nil {
		ctx = context.Background()
	}
	cmdCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	label := rule.Name
	if label == "" {
		label = rule.Command
	}
	cmd := exec.CommandContext(cmdCtx, rule.Command, rule.Args...)
	if err := cmd.Run(); err != nil {
		if cmdCtx.Err() == context.DeadlineExceeded {
			return Result{
				Name:    "command",
				Target:  label,
				Status:  StatusFail,
				Message: fmt.Sprintf("timed out after %s", timeout),
			}
		}
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode := exitErr.ExitCode()
			if exitCode != rule.ExpectExitCode {
				return Result{
					Name:    "command",
					Target:  label,
					Status:  StatusFail,
					Message: fmt.Sprintf("exit code %d, expected %d", exitCode, rule.ExpectExitCode),
				}
			}
			return Result{
				Name:    "command",
				Target:  label,
				Status:  StatusOK,
				Message: fmt.Sprintf("exit code %d", exitCode),
			}
		}
		return Result{
			Name:    "command",
			Target:  label,
			Status:  StatusFail,
			Message: err.Error(),
		}
	}

	if rule.ExpectExitCode != 0 {
		return Result{
			Name:    "command",
			Target:  label,
			Status:  StatusFail,
			Message: fmt.Sprintf("exit code 0, expected %d", rule.ExpectExitCode),
		}
	}
	return Result{
		Name:    "command",
		Target:  label,
		Status:  StatusOK,
		Message: "exit code 0",
	}
}

func Port(ctx context.Context, port int) Result {
	target := fmt.Sprintf("127.0.0.1:%d", port)
	conn, err := dial(ctx, target)
	if err == nil {
		_ = conn.Close()
		return Result{
			Name:    "port",
			Target:  target,
			Status:  StatusWarn,
			Message: "port is already in use",
		}
	}

	return Result{
		Name:    "port",
		Target:  target,
		Status:  StatusOK,
		Message: "port is available",
	}
}

func EnvVar(name string) Result {
	value, ok := os.LookupEnv(name)
	if !ok || value == "" {
		return Result{
			Name:    "env",
			Target:  name,
			Status:  StatusFail,
			Message: "environment variable is missing or empty",
		}
	}

	return Result{
		Name:    "env",
		Target:  name,
		Status:  StatusOK,
		Message: "set",
	}
}

func Disk(path string, minGB int64) Result {
	if path == "" {
		path = "."
	}
	if minGB <= 0 {
		minGB = 1
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return Result{
			Name:    "disk",
			Target:  path,
			Status:  StatusFail,
			Message: err.Error(),
		}
	}

	freeBytes, err := FreeBytes(abs)
	if err != nil {
		return Result{
			Name:    "disk",
			Target:  abs,
			Status:  StatusFail,
			Message: err.Error(),
		}
	}

	freeGB := freeBytes / gb
	if freeBytes < uint64(minGB)*gb {
		return Result{
			Name:    "disk",
			Target:  abs,
			Status:  StatusWarn,
			Message: fmt.Sprintf("%d GB free, expected at least %d GB", freeGB, minGB),
		}
	}

	return Result{
		Name:    "disk",
		Target:  abs,
		Status:  StatusOK,
		Message: fmt.Sprintf("%d GB free", freeGB),
	}
}

func summarize(results []Result) Summary {
	var summary Summary
	for _, result := range results {
		summary.Total++
		switch result.Status {
		case StatusOK:
			summary.OK++
		case StatusWarn:
			summary.Warn++
		case StatusFail:
			summary.Fail++
		}
	}
	return summary
}

func dial(ctx context.Context, target string) (net.Conn, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	dialer := net.Dialer{Timeout: 300 * time.Millisecond}
	return dialer.DialContext(ctx, "tcp", target)
}

func IsWindows() bool {
	return runtime.GOOS == "windows"
}
