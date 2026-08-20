package service_test

import (
	"testing"
	"time"
	"example.com/backupmesh/internal/service"
)

func TestScrubUnknownTargetNoPanic(t *testing.T) {
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	t.Run("unknown-target-no-panic", func(t *testing.T) {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("ScrubRecord panicked for an unknown target: %v", recovered)
			}
		}()
		_, ok := svc.ScrubRecord("never-scrubbed")
		if ok {
			t.Fatal("unknown target must not report a record")
		}
	})
	t.Run("known-target-ok", func(t *testing.T) {
		if err := svc.RecordScrub("target-a", 1, []string{"c1"}); err != nil {
			t.Fatal(err)
		}
		record, ok := svc.ScrubRecord("target-a")
		if !ok || len(record.Corrupted) != 1 {
			t.Fatalf("record = %+v ok=%v", record, ok)
		}
	})
}
