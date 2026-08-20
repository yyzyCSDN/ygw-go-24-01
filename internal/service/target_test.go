package service_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"example.com/backupmesh/internal/service"
)

func TestExportConcurrentFenceSafe(t *testing.T) {
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	generation, err := svc.BeginExport("snap-race")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("concurrent-seal-exactly-once", func(t *testing.T) {
		var wg sync.WaitGroup
		var sealed atomic.Int32
		for i := 0; i < 4; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := svc.SealExport(context.Background(), "snap-race", generation, "hash-r"); err == nil {
					sealed.Add(1)
				}
			}()
		}
		wg.Wait()
		if n := sealed.Load(); n != 1 {
			t.Fatalf("sealed count = %d, want exactly 1", n)
		}
	})
	t.Run("single-sealed-plan", func(t *testing.T) {
		count := 0
		for _, plan := range svc.ExportPlans() {
			if plan.SnapshotID == "snap-race" {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("sealed plans = %d, want 1", count)
		}
	})
}
