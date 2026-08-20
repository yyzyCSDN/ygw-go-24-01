package service_test

import (
	"context"
	"testing"
	"time"
	"example.com/backupmesh/internal/service"
)

func TestArchivePromotionPropagatesError(t *testing.T) {
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	handle, err := svc.BeginCapture(context.Background(), "snap-p", "node-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.StageChunk(handle, 1, []byte("alpha")); err != nil {
		t.Fatal(err)
	}
	snapshot, err := svc.CommitCapture(handle, "", true, map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Chunks) == 0 {
		t.Fatal("snapshot has no chunks")
	}
	digest := snapshot.Chunks[0].Digest
	t.Run("missing-source-returns-error", func(t *testing.T) {
		if err := svc.PromoteChunk("chunk-missing", snapshot); err == nil {
			t.Fatal("promotion of a missing source must fail")
		}
	})
	t.Run("missing-source-leaves-no-tier", func(t *testing.T) {
		if tier, ok := svc.ArchiveTier("chunk-missing"); ok {
			t.Fatalf("missing chunk must not have a tier, got %s", tier)
		}
	})
	t.Run("tracked-chunk-promotes", func(t *testing.T) {
		if err := svc.PromoteChunk(digest, snapshot); err != nil {
			t.Fatal(err)
		}
		if tier, _ := svc.ArchiveTier(digest); tier != "cold" {
			t.Fatalf("tier = %s", tier)
		}
	})
}
