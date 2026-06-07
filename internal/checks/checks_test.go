package checks

import (
	"context"
	"net"
	"os"
	"strconv"
	"testing"

	"github.com/yanqr213/envdoctor/internal/config"
)

func TestMain(m *testing.M) {
	if os.Getenv("ENVDOCTOR_TEST_COMMAND") == "1" {
		code, _ := strconv.Atoi(os.Getenv("ENVDOCTOR_TEST_EXIT_CODE"))
		os.Exit(code)
	}
	os.Exit(m.Run())
}

func TestEnvVarDetectsMissingAndPresent(t *testing.T) {
	name := "ENVDOCTOR_TEST_VALUE"
	os.Unsetenv(name)

	missing := EnvVar(name)
	if missing.Status != StatusFail {
		t.Fatalf("expected missing env var to fail, got %#v", missing)
	}

	t.Setenv(name, "ok")
	present := EnvVar(name)
	if present.Status != StatusOK {
		t.Fatalf("expected present env var to pass, got %#v", present)
	}
}

func TestPortDetectsUsedPort(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	port := listener.Addr().(*net.TCPAddr).Port
	result := Port(context.Background(), port)
	if result.Status != StatusWarn {
		t.Fatalf("expected used port to warn, got %#v", result)
	}
}

func TestCommandChecksExpectedExitCode(t *testing.T) {
	result := Command(context.Background(), config.Command{
		Name:           "expected failure",
		Command:        os.Args[0],
		Args:           []string{"-test.run=TestMain"},
		ExpectExitCode: 7,
		TimeoutSeconds: 5,
	})
	if result.Status != StatusFail {
		t.Fatalf("expected missing helper environment to fail, got %#v", result)
	}

	t.Setenv("ENVDOCTOR_TEST_COMMAND", "1")
	t.Setenv("ENVDOCTOR_TEST_EXIT_CODE", "7")
	result = Command(context.Background(), config.Command{
		Name:           "expected failure",
		Command:        os.Args[0],
		Args:           []string{"-test.run=TestMain"},
		ExpectExitCode: 7,
		TimeoutSeconds: 5,
	})
	if result.Status != StatusOK {
		t.Fatalf("expected matching exit code to pass, got %#v", result)
	}
}

func TestRunBuildsSummary(t *testing.T) {
	cfg := config.Config{
		Tools:     []string{},
		Ports:     []int{},
		EnvVars:   []string{},
		MinDiskGB: 1,
	}

	report := Run(context.Background(), cfg)
	if report.Summary.Total != 1 {
		t.Fatalf("expected one disk check, got %#v", report.Summary)
	}
	if report.Summary.OK+report.Summary.Warn+report.Summary.Fail != report.Summary.Total {
		t.Fatalf("summary does not add up: %#v", report.Summary)
	}
}
