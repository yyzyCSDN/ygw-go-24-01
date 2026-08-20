package service_test

import (
	"testing"
	"time"
	"example.com/backupmesh/internal/service"
)

func TestAttestationAppendNoAlias(t *testing.T) {
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	svc.AppendAttestation("snap-a", "d1")
	svc.AppendAttestation("snap-b", "other")
	svc.AppendAttestation("snap-a", "d2")
	t.Run("entries-complete", func(t *testing.T) {
		entries := svc.Attestations("snap-a")
		if len(entries) != 2 {
			t.Fatalf("entries = %d, want 2", len(entries))
		}
	})
	t.Run("retained-list-not-mutated", func(t *testing.T) {
		first := svc.Attestations("snap-a")
		svc.AppendAttestation("snap-b", "other2")
		_ = svc.Attestations("snap-b")
		if len(first) != 2 || first[0].Digest != "d1" || first[1].Digest != "d2" {
			t.Fatalf("retained list mutated by later append/read: %+v", first)
		}
	})
}
