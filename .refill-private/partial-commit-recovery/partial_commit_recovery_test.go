package partialcommitrecovery

import (
	"os"
	"path/filepath"
	"testing"

	"shengqiku/internal/application"
	"shengqiku/internal/domain"
	"shengqiku/internal/store"
)

func TestFailedCommitDoesNotReappearAfterRestart(t *testing.T) {
	dir := t.TempDir()
	repo, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	app := application.New(repo)

	snapshots := filepath.Join(dir, "snapshots")
	if err := os.Remove(snapshots); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(snapshots, []byte("block directory recreation"), 0600); err != nil {
		t.Fatal(err)
	}
	in := application.CreateCase{
		CaseID: "ghost-case", LanguageCode: "x-test", CommunityName: "测试社区", IntendedUse: "research", CuratorID: "curator",
		Consents: []domain.ParticipantConsent{{ConsentID: "c1", ParticipantCode: "p1", AllowedPurposes: []string{"research"}, AllowedAudiences: []string{"researcher"}, EvidenceDigest: "digest"}},
	}
	if _, err := app.Create(application.Meta{IdempotencyKey: "ghost-key", ActorID: "curator"}, in); err == nil {
		t.Fatal("快照落盘被阻断时创建应返回错误")
	}
	app.Close()
	if err := repo.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(snapshots); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(snapshots, 0700); err != nil {
		t.Fatal(err)
	}

	repo, err = store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if _, err := repo.Get("ghost-case"); err == nil {
		t.Fatal("已向调用方报告失败的创建在重启后从事件日志复活")
	}
}
