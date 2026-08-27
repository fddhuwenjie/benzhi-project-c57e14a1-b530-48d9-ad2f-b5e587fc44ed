package cancelled_create_context

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"shengqiku/internal/application"
	"shengqiku/internal/httpapi"
	"shengqiku/internal/store"
)

func TestCancelledRequestDoesNotCreateCase(t *testing.T) {
	repo, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	app := application.New(repo)
	t.Cleanup(func() {
		app.Close()
		_ = repo.Close()
	})

	body := []byte(`{"case_version":0,"case_id":"cancelled-case","language_code":"qaa","community_name":"社区","intended_use":"research","curator_id":"curator","consents":[{"consent_id":"consent-1","participant_code":"speaker-1","allowed_purposes":["research"],"prohibited_purposes":[],"allowed_audiences":["researcher"],"geographic_limits":["*"],"sensitive_markers":[],"evidence_digest":"digest-1"}]}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/cases", bytes.NewReader(body)).WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "cancelled-key")
	req.Header.Set("X-Actor-ID", "curator")
	rr := httptest.NewRecorder()
	httpapi.New(app).Handler().ServeHTTP(rr, req)

	_, getErr := repo.Get("cancelled-case")
	if rr.Code == http.StatusCreated || getErr == nil {
		t.Fatalf("已取消请求状态=%d，仓库存在=%t", rr.Code, getErr == nil)
	}
}
