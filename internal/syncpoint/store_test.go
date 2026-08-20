package syncpoint

import (
	"errors"
	"testing"
	"time"
)

// TestAdvanceBatchMultipleTargets reproduces the deadlock that occurred when a
// batch contained more than one target: AdvanceBatch held the store lock and
// then re-acquired it for every target after the first, which deadlocks
// forever because sync.Mutex is not reentrant. The batch must return rather
// than hang, and every target must be recorded.
func TestAdvanceBatchMultipleTargets(t *testing.T) {
	now := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	store := New()

	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := store.AdvanceBatch([]AdvanceRequest{
			{Target: "t-a", Offset: 10, Generation: 1},
			{Target: "t-b", Offset: 20, Generation: 1},
			{Target: "t-c", Offset: 30, Generation: 1},
		}, now); err != nil {
			t.Errorf("AdvanceBatch: %v", err)
			return
		}
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("AdvanceBatch deadlocked on a multi-target batch")
	}

	for _, target := range []string{"t-a", "t-b", "t-c"} {
		point, ok := store.Point(target)
		if !ok {
			t.Fatalf("target %s not recorded", target)
		}
		if point.Target != target {
			t.Fatalf("target = %s, want %s", point.Target, target)
		}
	}
	if size := store.BatchSize(); size != 3 {
		t.Fatalf("BatchSize = %d, want 3", size)
	}
}

// TestAdvanceBatchStaleAbort ensures a stale checkpoint aborts the batch with
// ErrStaleCheckpoint rather than silently overwriting the newer point.
func TestAdvanceBatchStaleAbort(t *testing.T) {
	now := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	store := New()

	if err := store.Advance("t-a", 100, 5, now); err != nil {
		t.Fatal(err)
	}

	err := store.AdvanceBatch([]AdvanceRequest{
		{Target: "t-a", Offset: 50, Generation: 5}, // stale offset
		{Target: "t-b", Offset: 20, Generation: 1},
	}, now)
	if !errors.Is(err, ErrStaleCheckpoint) {
		t.Fatalf("err = %v, want ErrStaleCheckpoint", err)
	}

	// The newer checkpoint must be preserved.
	point, _ := store.Point("t-a")
	if point.Offset != 100 {
		t.Fatalf("t-a offset = %d, want 100", point.Offset)
	}
}
