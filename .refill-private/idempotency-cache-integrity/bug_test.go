package idempotency_cache_integrity_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"shengqiku/internal/application"
	"shengqiku/internal/domain"
	"shengqiku/internal/store"
)

func TestTamperedIdempotencyResponseIsNotReplayed(t *testing.T) {
	dir := t.TempDir()
	repo, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	app := application.New(repo)
	consent := domain.ParticipantConsent{
		ConsentID:        "consent-1",
		ParticipantCode:  "speaker-1",
		AllowedPurposes:  []string{"research"},
		AllowedAudiences: []string{"researcher"},
		EvidenceDigest:   "evidence-1",
	}
	input := application.CreateCase{
		CaseID: "cache-case", LanguageCode: "qaa", CommunityName: "社区",
		IntendedUse: "research", CuratorID: "curator", Consents: []domain.ParticipantConsent{consent},
	}
	meta := application.Meta{IdempotencyKey: "idem-key", ActorID: "curator"}
	if _, err = app.Create(meta, input); err != nil {
		t.Fatal(err)
	}
	app.Close()
	if err = repo.Close(); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "idempotency.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var disk map[string]any
	if err = json.Unmarshal(b, &disk); err != nil {
		t.Fatal(err)
	}
	entries, ok := disk["idempotency"].(map[string]any)
	if !ok {
		t.Fatal("幂等索引结构缺失")
	}
	record, ok := entries["idem-key"].(map[string]any)
	if !ok {
		t.Fatal("幂等记录缺失")
	}
	record["response"] = map[string]any{"case_id": "cache-case", "state": "archived", "case_version": 999, "events": []any{}}
	if b, err = json.Marshal(disk); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}

	repo, err = store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	app = application.New(repo)
	defer app.Close()
	if _, ok := repo.LookupIdempotency("idem-key"); !ok {
		t.Fatal("重启后幂等记录不存在")
	}
	got, err := app.Create(meta, input)
	if err == nil {
		t.Fatalf("篡改响应被重放：state=%s version=%d", got.State, got.CaseVersion)
	}
	var p *domain.Problem
	if !errors.As(err, &p) || p.Code != "case_exists" {
		t.Fatalf("篡改幂等记录后的错误=%v", err)
	}
}
