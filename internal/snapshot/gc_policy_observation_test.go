//go:build darwin

package snapshot

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestGCReadinessRetentionUsesAcceptedPredicateReadOnly(t *testing.T) {
	b := gcFixture(t, 3)
	before := gcTree(t, b.path)
	p, e := InspectGC(gcContext(t), b.path, b.cfg, GCReferences{Known: false, Epoch: "readiness-only"})
	if e != nil {
		t.Fatal(e)
	}
	observation, e := ObserveGCRetention(gcContext(t), b.cfg, p)
	if e != nil {
		t.Fatal(e)
	}
	if observation.Active != "gen-3" || observation.Archive != "gen-2" || len(observation.Covered) != 2 {
		t.Fatal(observation)
	}
	if !reflect.DeepEqual(before, gcTree(t, b.path)) {
		t.Fatal("policy observation mutated files")
	}
	p.CurrentSHA256 = "edited"
	if _, e := ObserveGCRetention(gcContext(t), b.cfg, p); e == nil {
		t.Fatal("edited observation accepted")
	}
}
func TestGCReadinessRetentionUnknownMetadataPreservesAll(t *testing.T) {
	b := gcFixture(t, 3)
	if e := os.WriteFile(filepath.Join(b.path, "CURRENT.tmp"), []byte("incomplete"), 0600); e != nil {
		t.Fatal(e)
	}
	before := gcTree(t, b.path)
	p, e := InspectGC(gcContext(t), b.path, b.cfg, GCReferences{Known: false})
	if e != nil {
		t.Fatal(e)
	}
	out, e := ObserveGCRetention(gcContext(t), b.cfg, p)
	if e != nil || out.Archive != "" || len(out.Blockers) == 0 {
		t.Fatal(out, e)
	}
	if !reflect.DeepEqual(before, gcTree(t, b.path)) {
		t.Fatal("unknown metadata changed")
	}
}

func TestGCReadinessValidUnpublishedManifestAlsoBlocks(t *testing.T) {
	b := gcFixture(t, 3)
	current := readBytes(t, filepath.Join(b.path, "CURRENT"))
	if e := os.WriteFile(filepath.Join(b.path, "CURRENT.tmp"), current, 0600); e != nil {
		t.Fatal(e)
	}
	before := gcTree(t, b.path)
	plan, e := InspectGC(gcContext(t), b.path, b.cfg, GCReferences{Known: false})
	if e != nil {
		t.Fatal(e)
	}
	out, e := ObserveGCRetention(gcContext(t), b.cfg, plan)
	if e != nil || out.Archive != "" || len(out.Blockers) != 1 || out.Blockers[0] != "unpublished_intent_preserve" {
		t.Fatal(out, e)
	}
	if !reflect.DeepEqual(before, gcTree(t, b.path)) {
		t.Fatal("unpublished intent changed")
	}
}
