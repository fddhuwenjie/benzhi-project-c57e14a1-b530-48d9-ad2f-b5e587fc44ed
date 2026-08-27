package snapshotstateintegrity

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"shengqiku/internal/domain"
	"shengqiku/internal/store"
)

func TestTamperedSnapshotIsNotTrustedAfterRestart(t *testing.T) {
	dir := t.TempDir()
	consent := domain.ParticipantConsent{
		ConsentID:        "consent-1",
		ParticipantCode:  "speaker-1",
		AllowedPurposes:  []string{"research"},
		AllowedAudiences: []string{"researcher"},
		EvidenceDigest:   "sha256:consent",
	}
	c, err := domain.NewCase("snapshot-case", "qaa", "社区", "research", "curator", []domain.ParticipantConsent{consent}, time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := domain.Payload(map[string]string{"kind": "create"}, c)
	if err != nil {
		t.Fatal(err)
	}
	event, err := domain.NewEvent(c.CaseID, 1, "case_created", "curator", time.Unix(0, 0).UTC(), payload, "")
	if err != nil {
		t.Fatal(err)
	}
	r, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Commit(c, event, store.IdempotencyRecord{Key: "create-key", Fingerprint: "fingerprint"}); err != nil {
		t.Fatal(err)
	}
	if err = r.Close(); err != nil {
		t.Fatal(err)
	}

	snapshotPath := filepath.Join(dir, "snapshots", "snapshot-case.json")
	raw, err := os.ReadFile(snapshotPath)
	if err != nil {
		t.Fatal(err)
	}
	var snapshot store.Snapshot
	if err = json.Unmarshal(raw, &snapshot); err != nil {
		t.Fatal(err)
	}
	snapshot.Case.State = domain.Archived
	snapshot.Case.ArchiveDigest = "forged-archive-digest"
	forged, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(snapshotPath, forged, 0600); err != nil {
		t.Fatal(err)
	}

	r, err = store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	got, err := r.Get("snapshot-case")
	if err != nil {
		t.Fatal(err)
	}
	if got.State != domain.Draft || got.ArchiveDigest != "" {
		t.Fatalf("篡改快照在重启后被信任：state=%s archive_digest=%q", got.State, got.ArchiveDigest)
	}
}
