package livelogintegrity

import (
	"os"
	"path/filepath"
	"testing"

	"shengqiku/internal/application"
	"shengqiku/internal/store"
)

func TestIntegrityDetectsLiveEventLogTampering(t *testing.T) {
	dir := t.TempDir()
	repo, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	app := application.New(repo)
	defer app.Close()

	_, err = app.Create(
		application.Meta{IdempotencyKey: "create-1", ActorID: "curator"},
		application.CreateCase{CaseID: "case-1", LanguageCode: "x-test", CommunityName: "社区", IntendedUse: "research", CuratorID: "curator"},
	)
	if err != nil {
		t.Fatal(err)
	}

	f, err := os.OpenFile(filepath.Join(dir, "events.bin"), os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.WriteAt([]byte("X"), 10); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}

	view, err := app.Integrity("case-1")
	if err == nil && view.Integrity.OK {
		t.Fatal("TestIntegrityDetectsLiveEventLogTampering: 持久事件日志已损坏但完整性检查仍报告 OK")
	}
}
