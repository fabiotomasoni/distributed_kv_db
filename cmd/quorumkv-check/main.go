// quorumkv-check reads synthetic M12 evidence only; it never opens data roots.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/fabiotomasoni/distributed_kv_db/internal/checktrace"
	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
	"github.com/fabiotomasoni/distributed_kv_db/internal/safetycheck"
	"io"
	"os"
	"time"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// Exit 0=PASS, 1=FAIL, 2=invalid input, 3=INCONCLUSIVE (including replay failure).
func run(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("quorumkv-check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	path := fs.String("replay", "", "saved synthetic M12 manifest")
	execution := fs.String("execution", "", "versioned diagnostic event trace")
	detailed := fs.Bool("detailed", false, "regenerate diagnostic events during M12 replay")
	if fs.Parse(args) != nil || fs.NArg() != 0 || (*path == "") == (*execution == "") || *execution != "" && *detailed {
		fmt.Fprintln(errOut, "invalid_checker_arguments")
		return 2
	}
	input := *path
	if *execution != "" {
		input = *execution
	}
	f, err := os.Open(input)
	if err != nil {
		fmt.Fprintln(errOut, "input_failed")
		return 2
	}
	raw, err := io.ReadAll(io.LimitReader(f, faultsim.MaxEvidence+1))
	closeErr := f.Close()
	if err != nil || closeErr != nil || len(raw) > faultsim.MaxEvidence {
		fmt.Fprintln(errOut, "input_limit")
		return 2
	}
	if *execution != "" {
		trace, err := checktrace.Read(raw)
		if err != nil {
			fmt.Fprintln(errOut, "invalid_execution_trace")
			return 2
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		report := safetycheck.CheckExecution(ctx, trace)
		if json.NewEncoder(out).Encode(report) != nil {
			return 2
		}
		switch report.Status {
		case safetycheck.Pass:
			return 0
		case safetycheck.Fail:
			return 1
		default:
			return 3
		}
	}
	m, err := faultsim.ReadManifest(raw)
	if err != nil {
		fmt.Fprintln(errOut, "invalid_manifest")
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var report safetycheck.Report
	var replayErr error
	if *detailed {
		report, replayErr = safetycheck.ReplayDetailed(ctx, m)
	} else {
		report, replayErr = safetycheck.Replay(ctx, m)
	}
	if err = json.NewEncoder(out).Encode(report); err != nil {
		return 2
	}
	if report.Status == safetycheck.Fail {
		return 1
	}
	if replayErr != nil {
		fmt.Fprintln(errOut, "replay_incomplete")
		return 3
	}
	switch report.Status {
	case safetycheck.Fail:
		return 1
	case safetycheck.Pass:
		return 0
	default:
		return 3
	}
}
