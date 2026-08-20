package archive

import (
	"errors"
	"testing"
	"time"

	"example.com/backupmesh/internal/model"
)

func TestPromoteMissingSourceLeavesTierUntouched(t *testing.T) {
	store := NewTierStore()
	snapshot := model.Snapshot{ID: "snap-x", Generation: 1}

	err := store.Promote("ghost-digest", snapshot, snapshot, true, time.Time{})
	if !errors.Is(err, ErrMissingSource) {
		t.Fatalf("err = %v, want ErrMissingSource", err)
	}

	// No source record must have been fabricated on either tier.
	if tier, ok := store.Tier("ghost-digest"); ok {
		t.Fatalf("ghost record created on %s tier; tier=%s", tier, tier)
	}
	if cold := store.Snapshot(); len(cold) != 0 {
		t.Fatalf("cold tier = %v, want empty", cold)
	}
}

func TestPromoteHotToColdRequiresTrackedSource(t *testing.T) {
	store := NewTierStore()
	store.Track("tracked-digest")
	snapshot := model.Snapshot{ID: "snap-y", Generation: 1}

	if err := store.Promote("tracked-digest", snapshot, snapshot, true, time.Time{}); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if tier, ok := store.Tier("tracked-digest"); !ok || tier != TierCold {
		t.Fatalf("tier = %s ok=%v, want cold", tier, ok)
	}
}

func TestPromoteConflictStillReported(t *testing.T) {
	store := NewTierStore()
	store.Track("d")
	current := model.Snapshot{ID: "snap-z", Generation: 1}
	stale := model.Snapshot{ID: "snap-z", Generation: 2}

	err := store.Promote("d", stale, current, true, time.Time{})
	if !errors.Is(err, ErrPromotionConflict) {
		t.Fatalf("err = %v, want ErrPromotionConflict", err)
	}
	if tier, ok := store.Tier("d"); !ok || tier != TierHot {
		t.Fatalf("tier = %s ok=%v, want hot unchanged", tier, ok)
	}
}
