package service_test

import (
	"testing"
	"time"
	"example.com/backupmesh/internal/service"
)

func TestSyncpointJournalNewGeneration(t *testing.T) {
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	if err := svc.AdvanceSyncpoint("target-j", 10, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.AdvanceSyncpoint("target-j", 20, 2); err != nil {
		t.Fatal(err)
	}
	t.Run("syncpoint-entry-present", func(t *testing.T) {
		found := false
		for _, entry := range svc.JournalEntries() {
			if entry.Kind == "syncpoint" && entry.SnapshotID == "target-j" {
				found = true
			}
		}
		if !found {
			t.Fatal("syncpoint journal entry missing")
		}
	})
	t.Run("latest-entry-new-generation", func(t *testing.T) {
		var latest uint64
		for _, entry := range svc.JournalEntries() {
			if entry.Kind == "syncpoint" && entry.SnapshotID == "target-j" {
				latest = entry.Generation
			}
		}
		if latest != 2 {
			t.Fatalf("latest journal generation = %d, want 2", latest)
		}
	})
}
