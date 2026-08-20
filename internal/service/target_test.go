package service_test

import (
	"testing"
	"time"
	"example.com/backupmesh/internal/service"
)

func TestScrubAdmissionAtomicWithJournal(t *testing.T) {
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	svc.CloseJournal()
	t.Run("closed-journal-returns-error", func(t *testing.T) {
		if err := svc.RecordScrub("target-atomic", 1, []string{"c1"}); err == nil {
			t.Fatal("closed journal must fail")
		}
	})
	t.Run("failed-append-leaves-no-record", func(t *testing.T) {
		if _, ok := svc.ScrubRecord("target-atomic"); ok {
			t.Fatal("scrub record must not exist after a failed journal append")
		}
	})
}
