package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"shengqiku/internal/domain"
)

func commitOne(t *testing.T, r *Repository) {
	t.Helper()
	c, err := domain.NewCase("case-store", "x", "社区", "research", "curator", []domain.ParticipantConsent{{ConsentID: "c", ParticipantCode: "p", AllowedPurposes: []string{"research"}, AllowedAudiences: []string{"researcher"}, EvidenceDigest: "d"}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := domain.Payload(map[string]string{"test": "store"}, c)
	if err != nil {
		t.Fatal(err)
	}
	e, err := domain.NewEvent(c.CaseID, 1, "case_created", "curator", time.Now(), payload, "")
	if err != nil {
		t.Fatal(err)
	}
	response, _ := json.Marshal(map[string]any{"case_id": c.CaseID})
	if err = r.Commit(c, e, IdempotencyRecord{Key: "key", Fingerprint: "fp", Response: response}); err != nil {
		t.Fatal(err)
	}
}
func TestRepositoryRecoveryWithoutSnapshot(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	commitOne(t, r)
	if err = r.Close(); err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(filepath.Join(dir, "snapshots", "case-store.json")); err != nil {
		t.Fatal(err)
	}
	r, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	c, err := r.Get("case-store")
	if err != nil {
		t.Fatal(err)
	}
	if c.CaseVersion != 1 {
		t.Fatalf("重放版本=%d", c.CaseVersion)
	}
}
func TestTruncatedTailRecovery(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	commitOne(t, r)
	size, err := r.EventLogSize()
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Close(); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(dir, "events.bin"), os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte{0, 0, 0, 20, 0}); err != nil {
		t.Fatal(err)
	}
	f.Close()
	r, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	after, err := r.EventLogSize()
	if err != nil {
		t.Fatal(err)
	}
	if after != size {
		t.Fatalf("尾帧未截断：want %d got %d", size, after)
	}
}
