package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/yanqr213/envdoctor/internal/checks"
	"github.com/yanqr213/envdoctor/internal/config"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	var jsonOutput bool
	var configPath string
	var failOnWarn bool
	var showVersion bool

	flags := flag.NewFlagSet("envdoctor", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	flags.BoolVar(&jsonOutput, "json", false, "output machine-readable JSON")
	flags.StringVar(&configPath, "config", "envdoctor.json", "path to envdoctor config")
	flags.BoolVar(&failOnWarn, "fail-on-warn", false, "exit 1 when warnings are present")
	flags.BoolVar(&showVersion, "version", false, "print version and exit")
	if err := flags.Parse(args); err != nil {
		return 2
	}

	if showVersion {
		fmt.Fprintf(os.Stdout, "envdoctor %s\n", version)
		return 0
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "envdoctor: load config: %v\n", err)
		return 2
	}

	report := checks.Run(context.Background(), cfg)
	if jsonOutput {
		if err := writeJSON(report); err != nil {
			fmt.Fprintf(os.Stderr, "envdoctor: write json: %v\n", err)
			return 2
		}
	} else {
		writeHuman(report)
	}

	if report.Summary.Fail > 0 || (failOnWarn && report.Summary.Warn > 0) {
		return 1
	}
	return 0
}

func writeJSON(report checks.Report) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}

func writeHuman(report checks.Report) {
	fmt.Println("envdoctor report")
	fmt.Println(strings.Repeat("-", 16))
	for _, result := range report.Results {
		fmt.Printf("%-5s %-6s %-24s %s\n", symbol(result.Status), result.Name, result.Target, result.Message)
	}
	fmt.Println(strings.Repeat("-", 16))
	fmt.Printf("ok: %d  warn: %d  fail: %d  total: %d\n",
		report.Summary.OK,
		report.Summary.Warn,
		report.Summary.Fail,
		report.Summary.Total,
	)
}

func symbol(status checks.Status) string {
	switch status {
	case checks.StatusOK:
		return "OK"
	case checks.StatusWarn:
		return "WARN"
	case checks.StatusFail:
		return "FAIL"
	default:
		return "?"
	}
}
