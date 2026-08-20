package service_test

import (
	"testing"
	"time"
	"example.com/backupmesh/internal/attest"
	"example.com/backupmesh/internal/service"
)

func TestAttestationChainVerifiesAll(t *testing.T) {
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	head := svc.AppendAttestation("snap-v", "d1")
	tampered := attest.Entry{
		SnapshotID: "snap-v",
		Sequence:   head.Sequence + 1,
		Digest:     "d2",
		RecordedAt: now,
		Previous:   head.Hash,
		Hash:       "0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f",
	}
	tail := attest.Entry{
		SnapshotID: "snap-v",
		Sequence:   head.Sequence + 2,
		Digest:     "d3",
		RecordedAt: now,
		Previous:   tampered.Hash,
		Hash:       "1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f1f",
	}
	if err := svc.RestoreAttestations([]attest.Entry{tampered, tail}); err != nil {
		t.Fatal(err)
	}
	t.Run("tampered-middle-rejected", func(t *testing.T) {
		if svc.VerifyAttestations("snap-v") {
			t.Fatal("tampered middle link must fail verification")
		}
	})
}
