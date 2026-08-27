package cancelledupsert

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"shengqiku/internal/application"
	"shengqiku/internal/domain"
	"shengqiku/internal/httpapi"
	"shengqiku/internal/store"
)

func TestCancelledUpsertDoesNotMutateCase(t *testing.T) {
	repo, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	app := application.New(repo)
	defer app.Close()
	consent := domain.ParticipantConsent{
		ConsentID:        "consent-1",
		ParticipantCode:  "speaker-1",
		AllowedPurposes:  []string{"research"},
		AllowedAudiences: []string{"researcher"},
		EvidenceDigest:   "digest-original",
	}
	if _, err = app.Create(application.Meta{IdempotencyKey: "create-key", ActorID: "curator"}, application.CreateCase{
		CaseID: "case-cancel-upsert", LanguageCode: "qaa", CommunityName: "社区", IntendedUse: "research", CuratorID: "curator", Consents: []domain.ParticipantConsent{consent},
	}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	body, _ := json.Marshal(map[string]any{"case_version": 1, "consent": domain.ParticipantConsent{
		ConsentID: "consent-1", ParticipantCode: "speaker-1", AllowedPurposes: []string{"research"}, AllowedAudiences: []string{"researcher"}, EvidenceDigest: "digest-cancelled",
	}})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/cases/case-cancel-upsert/consents/consent-1", bytes.NewReader(body)).WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "upsert-key")
	req.Header.Set("X-Actor-ID", "curator")
	resp := httptest.NewRecorder()
	httpapi.New(app).Handler().ServeHTTP(resp, req)
	c, err := repo.Get("case-cancel-upsert")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Consents[0].EvidenceDigest; got != "digest-original" {
		t.Fatalf("TestCancelledUpsertDoesNotMutateCase: cancelled request committed consent digest %q", got)
	}
}
