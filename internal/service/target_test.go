package service_test

import (
	"context"
	"testing"
	"time"
	"example.com/backupmesh/internal/service"
)

func TestExportCancelledNoSeal(t *testing.T) {
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	generation, err := svc.BeginExport("snap-c")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	t.Run("cancelled-returns-error", func(t *testing.T) {
		if err := svc.SealExport(ctx, "snap-c", generation, "hash-c"); err == nil {
			t.Fatal("cancelled context must fail")
		}
	})
	t.Run("cancelled-does-not-seal", func(t *testing.T) {
		if _, ok := svc.ExportPlan("snap-c"); ok {
			t.Fatal("plan sealed despite cancelled context")
		}
	})
}
