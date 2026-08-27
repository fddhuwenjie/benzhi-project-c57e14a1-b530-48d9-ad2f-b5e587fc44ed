package stale_package_cache_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"shengqiku/internal/application"
	"shengqiku/internal/domain"
	"shengqiku/internal/evidence"
	"shengqiku/internal/store"
)

func TestDeletedPackageIsNotServedFromCache(t *testing.T) {
	dir := t.TempDir()
	repo, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()

	c, err := domain.NewCase("case-cache", "x-endangered", "测试社区", "research", "curator-a", nil, time.Unix(1, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	c.State = domain.Released
	createdPayload, err := domain.Payload(struct{}{}, c)
	if err != nil {
		t.Fatal(err)
	}
	createdEvent, err := domain.NewEvent(c.CaseID, 1, "case_created", "curator-a", time.Unix(1, 0).UTC(), createdPayload, "")
	if err != nil {
		t.Fatal(err)
	}
	if err = repo.Commit(c, createdEvent, store.IdempotencyRecord{}); err != nil {
		t.Fatal(err)
	}
	packageData, packageDigest, err := evidence.BuildPackage(c, time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Archive(packageDigest); err != nil {
		t.Fatal(err)
	}
	payload, err := domain.Payload(struct{}{}, c)
	if err != nil {
		t.Fatal(err)
	}
	event, err := domain.NewEvent(c.CaseID, 2, "case_archived", "custodian-a", time.Unix(2, 0).UTC(), payload, createdEvent.EventDigest)
	if err != nil {
		t.Fatal(err)
	}
	if err = repo.Commit(c, event, store.IdempotencyRecord{}); err != nil {
		t.Fatal(err)
	}
	if err = repo.SavePackage(c.CaseID, packageData, packageDigest); err != nil {
		t.Fatal(err)
	}

	service := application.New(repo)
	defer service.Close()
	if _, _, _, err = service.ReadPackage(c.CaseID); err != nil {
		t.Fatalf("首次读取证据包失败：%v", err)
	}
	if err = os.Remove(filepath.Join(dir, "packages", c.CaseID+".json")); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err = service.ReadPackage(c.CaseID); err == nil {
		t.Fatal("磁盘证据包删除后仍从过期缓存返回成功")
	}
}
