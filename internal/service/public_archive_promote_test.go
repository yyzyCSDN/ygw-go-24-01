package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/backupmesh/internal/archive"
	"example.com/backupmesh/internal/model"
	"example.com/backupmesh/internal/service"
)

// TestPromoteChunkMissingSourceIsNotSilent covers the reported regression:
// promoting a digest that was never staged on the hot tier must surface the
// missing-source error as-is and must not create a ghost cold-tier record.
func TestPromoteChunkMissingSourceIsNotSilent(t *testing.T) {
	now := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})

	// A snapshot with no staged chunk, so its digest is unknown to the tier store.
	snapshot := model.Snapshot{ID: "snap-ghost", Generation: 1, State: model.SnapshotPublished}

	err := svc.PromoteChunk("never-staged-digest", snapshot)
	if !errors.Is(err, archive.ErrMissingSource) {
		t.Fatalf("err = %v, want ErrMissingSource propagated as-is", err)
	}
	if tier, ok := svc.ArchiveTier("never-staged-digest"); ok {
		t.Fatalf("ghost record created on %s tier; want no record", tier)
	}
	if cold := svc.ColdChunks(); len(cold) != 0 {
		t.Fatalf("cold chunks = %v, want empty", cold)
	}
}

// TestPromoteChunkFromTrackedSourceStillSucceeds guards the happy path so the
// fix does not make legitimate promotions fail.
func TestPromoteChunkFromTrackedSourceStillSucceeds(t *testing.T) {
	now := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})

	handle, err := svc.BeginCapture(context.Background(), "snap-ok", "node-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.StageChunk(handle, 1, []byte("payload")); err != nil {
		t.Fatal(err)
	}
	snapshot, err := svc.CommitCapture(handle, "", true, map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	digest := snapshot.Chunks[0].Digest

	if err := svc.PromoteChunk(digest, snapshot); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if tier, _ := svc.ArchiveTier(digest); tier != archive.TierCold {
		t.Fatalf("tier = %s, want cold", tier)
	}
}
