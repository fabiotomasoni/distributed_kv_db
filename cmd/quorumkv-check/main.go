// quorumkv-check reads synthetic M12 evidence only; it never opens data roots.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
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
	if fs.Parse(args) != nil || fs.NArg() != 0 || *path == "" {
		fmt.Fprintln(errOut, "invalid_checker_arguments")
		return 2
	}
	f, err := os.Open(*path)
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
	m, err := faultsim.ReadManifest(raw)
	if err != nil {
		fmt.Fprintln(errOut, "invalid_manifest")
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	report, replayErr := safetycheck.Replay(ctx, m)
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
