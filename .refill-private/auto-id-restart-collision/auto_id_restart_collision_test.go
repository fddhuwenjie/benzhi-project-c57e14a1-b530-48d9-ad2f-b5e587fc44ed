package autoidrestartcollision

import (
	"testing"

	"shengqiku/internal/application"
	"shengqiku/internal/domain"
	"shengqiku/internal/store"
)

func TestAutoIDSurvivesServiceRestart(t *testing.T) {
	repo, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()

	in := application.CreateCase{
		LanguageCode:  "x-test",
		CommunityName: "测试社区",
		IntendedUse:   "research",
		CuratorID:     "curator",
		Consents: []domain.ParticipantConsent{{
			ConsentID: "consent-1", ParticipantCode: "speaker-1",
			AllowedPurposes: []string{"research"}, AllowedAudiences: []string{"researcher"},
			EvidenceDigest: "proof",
		}},
	}

	first := application.New(repo)
	v1, err := first.Create(application.Meta{IdempotencyKey: "create-1", ActorID: "curator"}, in)
	if err != nil {
		t.Fatal(err)
	}
	first.Close()

	second := application.New(repo)
	defer second.Close()
	v2, err := second.Create(application.Meta{IdempotencyKey: "create-2", ActorID: "curator"}, in)
	if err != nil {
		t.Fatalf("TestAutoIDSurvivesServiceRestart: 第二个自动编号创建失败：%v", err)
	}
	if v1.CaseID == v2.CaseID {
		t.Fatalf("TestAutoIDSurvivesServiceRestart: 重启后复用了自动编号 %q", v2.CaseID)
	}
}
