package generatedididempotency

import (
	"testing"

	"shengqiku/internal/application"
	"shengqiku/internal/domain"
	"shengqiku/internal/store"
)

func TestGeneratedIDRetryReusesOriginalResult(t *testing.T) {
	repo, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	app := application.New(repo)
	defer app.Close()

	in := application.CreateCase{
		LanguageCode: "x-test", CommunityName: "测试社区", IntendedUse: "research", CuratorID: "curator",
		Consents: []domain.ParticipantConsent{{ConsentID: "c1", ParticipantCode: "p1", AllowedPurposes: []string{"research"}, AllowedAudiences: []string{"researcher"}, EvidenceDigest: "digest"}},
	}
	meta := application.Meta{IdempotencyKey: "same-create-key", ActorID: "curator"}
	first, err := app.Create(meta, in)
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.Create(meta, in)
	if err != nil {
		t.Fatalf("相同空 case_id 请求未复用首次结果: %v", err)
	}
	if second.CaseID != first.CaseID || second.CaseVersion != first.CaseVersion {
		t.Fatalf("幂等重试产生不同结果: first=%+v second=%+v", first, second)
	}
}
