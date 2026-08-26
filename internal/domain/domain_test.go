package domain

import (
	"testing"
	"time"
)

func validCase(t *testing.T) *ReleaseCase {
	t.Helper()
	c, err := NewCase("case-1", "x-test", "测试社区", "research", "curator", []ParticipantConsent{{ConsentID: "c1", ParticipantCode: "p1", AllowedPurposes: []string{"research"}, ProhibitedPurposes: []string{"commercial"}, AllowedAudiences: []string{"researcher"}, EvidenceDigest: "digest"}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return c
}
func TestConsentGates(t *testing.T) {
	c := validCase(t)
	if err := c.FreezeConsent(); err != nil {
		t.Fatal(err)
	}
	if c.State != ConsentFrozen {
		t.Fatalf("状态=%s", c.State)
	}
	if err := c.FreezeConsent(); err == nil {
		t.Fatal("重复冻结应失败")
	}
}
func TestWithdrawnConsentBlocksFreeze(t *testing.T) {
	c := validCase(t)
	now := time.Now()
	c.Consents[0].WithdrawnAt = &now
	if err := c.FreezeConsent(); err == nil {
		t.Fatal("撤回冲突应阻止冻结")
	}
}
func TestRolesAndReviewConditions(t *testing.T) {
	c := validCase(t)
	c.State = EvidenceRegistered
	if err := c.DecideReview("curator", "approved", nil); err == nil {
		t.Fatal("相同角色应失败")
	}
	if err := c.DecideReview("reviewer", "approved", []ReviewCondition{{Code: "x", Description: "需要整改", Closed: false}}); err != nil {
		t.Fatal(err)
	}
	if c.State != ReviewRequired {
		t.Fatalf("未闭合条件应进入 review_required")
	}
}
func TestEventReplay(t *testing.T) {
	c := validCase(t)
	payload, err := Payload(map[string]any{"source": "test"}, c)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEvent(c.CaseID, 1, "case_created", "curator", time.Now(), payload, "")
	if err != nil {
		t.Fatal(err)
	}
	rebuilt, err := Rebuild([]AuditEvent{e})
	if err != nil {
		t.Fatal(err)
	}
	if rebuilt.CaseID != c.CaseID || rebuilt.CaseVersion != 1 {
		t.Fatalf("重建结果异常：%+v", rebuilt)
	}
}
