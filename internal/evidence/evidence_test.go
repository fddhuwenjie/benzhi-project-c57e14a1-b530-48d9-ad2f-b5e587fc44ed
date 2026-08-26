package evidence

import (
	"testing"
	"time"

	"shengqiku/internal/domain"
)

func evidenceCase() *domain.ReleaseCase {
	return &domain.ReleaseCase{CaseID: "case", IntendedUse: "research", State: domain.ReviewApproved, Consents: []domain.ParticipantConsent{{ConsentID: "c1", ParticipantCode: "p1", AllowedPurposes: []string{"research"}, ProhibitedPurposes: []string{"commercial"}, AllowedAudiences: []string{"researcher"}, GeographicLimits: []string{"*"}}}, Assets: []domain.RecordingAsset{{AssetID: "a1", DurationMS: 1000, ConsentIDs: []string{"c1"}, SensitiveSegments: []domain.Segment{{StartMS: 100, EndMS: 200, Marker: "name"}}}}}
}
func TestRedactionCoverage(t *testing.T) {
	c := evidenceCase()
	good := []domain.RedactionDecision{{DecisionID: "r1", AssetID: "a1", StartMS: 90, EndMS: 210, Action: "mute", ReasonCode: "sensitive", DecidedBy: "curator"}}
	if err := ValidateRedactions(c, good); err != nil {
		t.Fatal(err)
	}
	good[0].EndMS = 150
	if err := ValidateRedactions(c, good); err == nil {
		t.Fatal("未覆盖敏感片段应失败")
	}
}
func TestPolicyMatrix(t *testing.T) {
	c := evidenceCase()
	now := time.Now()
	policies := []domain.AccessPolicy{{PolicyID: "p1", Purpose: "research", Audience: "researcher", Region: "*", ValidFrom: now.Add(-time.Hour), CitationMode: "community", Effect: "allow", Priority: 10}}
	results, err := ValidatePolicies(c, policies, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if !r.Passed {
			t.Fatalf("场景失败：%+v", r)
		}
	}
}
func TestPackageDeterministic(t *testing.T) {
	c := evidenceCase()
	first, d1, err := BuildPackage(c, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	second, d2, err := BuildPackage(c, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) || d1 != d2 {
		t.Fatal("确定性包不稳定")
	}
	if err = VerifyPackage(first, d1); err != nil {
		t.Fatal(err)
	}
}
