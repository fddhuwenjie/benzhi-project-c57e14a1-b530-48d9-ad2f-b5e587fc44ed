package archivepackageatomicity

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"shengqiku/internal/application"
	"shengqiku/internal/domain"
	"shengqiku/internal/store"
)

func TestArchiveFailureDoesNotCommitArchivedState(t *testing.T) {
	dir := t.TempDir()
	repo, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	c := &domain.ReleaseCase{CaseID: "archive-case", LanguageCode: "x-test", CommunityName: "测试社区", IntendedUse: "research", CuratorID: "curator", CustodianID: "custodian", CreatedAt: now, State: domain.Released}
	payload, err := domain.Payload(map[string]string{"setup": "released"}, c)
	if err != nil {
		t.Fatal(err)
	}
	event, err := domain.NewEvent(c.CaseID, 1, "case_issued", "custodian", now, payload, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Commit(c, event, store.IdempotencyRecord{}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "packages"), []byte("block package directory"), 0600); err != nil {
		t.Fatal(err)
	}

	app := application.New(repo)
	defer app.Close()
	meta := application.Meta{IdempotencyKey: "archive-key", ActorID: "custodian", CaseVersion: 1}
	if _, err := app.Archive(c.CaseID, meta); err == nil {
		t.Fatal("证据包目录不可用时封存应返回错误")
	}
	view, err := app.Get(c.CaseID)
	if err != nil {
		t.Fatal(err)
	}
	if view.State != domain.Released || view.ArchiveDigest != "" {
		t.Fatalf("证据包保存失败后个案已不可逆地进入 archived: state=%s digest=%s", view.State, view.ArchiveDigest)
	}
}
