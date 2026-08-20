package service_test

import (
	"context"
	"testing"
	"time"

	"example.com/backupmesh/internal/service"
)

func TestExportSealPublic(t *testing.T) {
	now := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	generation, err := svc.BeginExport("snap-e")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SealExport(context.Background(), "snap-e", generation, "hash-1"); err != nil {
		t.Fatal(err)
	}
	plan, ok := svc.ExportPlan("snap-e")
	if !ok || plan.ManifestHash != "hash-1" {
		t.Fatalf("plan = %+v ok=%v", plan, ok)
	}
}

func TestAttestationChainPublic(t *testing.T) {
	now := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	svc.AppendAttestation("snap-a", "d1")
	svc.AppendAttestation("snap-a", "d2")
	if !svc.VerifyAttestations("snap-a") {
		t.Fatal("attestation chain should verify")
	}
	if len(svc.Attestations("snap-a")) != 2 {
		t.Fatalf("attestations = %d", len(svc.Attestations("snap-a")))
	}
}

func TestArchiveTierPublic(t *testing.T) {
	now := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	handle, err := svc.BeginCapture(context.Background(), "snap-t", "node-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.StageChunk(handle, 1, []byte("alpha")); err != nil {
		t.Fatal(err)
	}
	snapshot, err := svc.CommitCapture(handle, "", true, map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Chunks) == 0 {
		t.Fatal("snapshot has no chunks")
	}
	digest := snapshot.Chunks[0].Digest
	if err := svc.PromoteChunk(digest, snapshot); err != nil {
		t.Fatal(err)
	}
	if tier, _ := svc.ArchiveTier(digest); tier != "cold" {
		t.Fatalf("tier = %s", tier)
	}
}

func TestScrubRecordPublic(t *testing.T) {
	now := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	if err := svc.RecordScrub("target-a", 1, []string{"c1"}); err != nil {
		t.Fatal(err)
	}
	record, ok := svc.ScrubRecord("target-a")
	if !ok || len(record.Corrupted) != 1 {
		t.Fatalf("record = %+v ok=%v", record, ok)
	}
	if digests := svc.CorruptedDigests(); len(digests) != 1 || digests[0] != "c1" {
		t.Fatalf("corrupted = %v", digests)
	}
}

func TestScrubRecordJournalClosedLeavesNoGhost(t *testing.T) {
	now := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	svc.CloseJournal()
	if err := svc.RecordScrub("target-a", 1, []string{"c1"}); err == nil {
		t.Fatal("expected error when journal is closed")
	}
	// No ghost record should remain: neither the scrub record nor its
	// corrupted digests were ever persisted, so memory must not advertise them.
	if _, ok := svc.ScrubRecord("target-a"); ok {
		t.Fatal("ghost scrub record remained in memory after journal failure")
	}
	if digests := svc.CorruptedDigests(); len(digests) != 0 {
		t.Fatalf("ghost corrupted digests remained in memory: %v", digests)
	}
	// The rejected append must not have entered the journal either.
	if entries := svc.JournalEntries(); len(entries) != 0 {
		t.Fatalf("journal has entries after rejected append: %v", entries)
	}
	// After reopening the journal the pass can be recorded normally.
	svc.OpenJournal()
	if err := svc.RecordScrub("target-a", 1, []string{"c1"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := svc.ScrubRecord("target-a"); !ok {
		t.Fatal("scrub record missing after successful journal append")
	}
}

func TestSyncpointPublic(t *testing.T) {
	now := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	svc := service.New(4, fixedClock{now: now})
	if err := svc.AdvanceSyncpoint("target-s", 10, 1); err != nil {
		t.Fatal(err)
	}
	point, ok := svc.Syncpoint("target-s")
	if !ok || point.Offset != 10 {
		t.Fatalf("point = %+v ok=%v", point, ok)
	}
}
