package service_test

import (
	"context"
	"testing"
	"time"
	"example.com/backupmesh/internal/service"
)

func TestArchivePromotionFencesExport(t *testing.T) {
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	handle, err := svc.BeginCapture(context.Background(), "snap-f", "node-a", time.Minute)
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
	if _, err := svc.BeginExport("snap-f"); err != nil {
		t.Fatal(err)
	}
	t.Run("active-export-blocks-promotion", func(t *testing.T) {
		if err := svc.PromoteChunk(digest, snapshot); err == nil {
			t.Fatal("promotion must fail while the snapshot is being exported")
		}
	})
	t.Run("chunk-stays-hot-during-export", func(t *testing.T) {
		if tier, _ := svc.ArchiveTier(digest); tier != "hot" {
			t.Fatalf("tier = %s, want hot while export is active", tier)
		}
	})
}
