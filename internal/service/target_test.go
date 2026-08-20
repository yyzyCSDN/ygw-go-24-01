package service_test

import (
	"testing"
	"time"
	"example.com/backupmesh/internal/service"
	"example.com/backupmesh/internal/syncpoint"
)

func TestSyncpointMultiTargetNoDeadlock(t *testing.T) {
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	requests := []syncpoint.AdvanceRequest{
		{Target: "target-s1", Offset: 10, Generation: 1},
		{Target: "target-s2", Offset: 20, Generation: 1},
	}
	done := make(chan error, 1)
	go func() {
		done <- svc.AdvanceSyncpoints(requests)
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("AdvanceSyncpoints deadlocked on the second target")
	}
	t.Run("both-targets-advanced", func(t *testing.T) {
		for _, target := range []string{"target-s1", "target-s2"} {
			if _, ok := svc.Syncpoint(target); !ok {
				t.Fatalf("target %s not advanced", target)
			}
		}
	})
}
