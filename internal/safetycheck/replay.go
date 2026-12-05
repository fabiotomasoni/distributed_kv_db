package safetycheck

import (
	"context"
	"encoding/json"
	"github.com/fabiotomasoni/distributed_kv_db/internal/faultsim"
)

// Replay regenerates state observations from the existing M12 manifest and
// verifies its original trace before labeling evidence complete. Regenerated
// observations are explicitly replay-derived, not historical raw measurements.
func Replay(ctx context.Context, m faultsim.Manifest) (Report, error) {
	e := Evidence{ReplayID: m.SHA}
	used := 0
	_, err := faultsim.ReplayObserved(ctx, m, func(o faultsim.Observation) error {
		raw, err := json.Marshal(o)
		if err != nil {
			return err
		}
		used += len(raw)
		if used > faultsim.MaxEvidence-1024 || len(e.Frames) >= 10000 {
			return faultsim.ErrLimit
		}
		e.Frames = append(e.Frames, o)
		return nil
	})
	e.Complete = err == nil
	return Check(ctx, e), err
}
