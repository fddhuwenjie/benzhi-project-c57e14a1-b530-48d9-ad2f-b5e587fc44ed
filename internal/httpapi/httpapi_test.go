package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"shengqiku/internal/application"
	"shengqiku/internal/store"
)

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	repo, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	app := application.New(repo)
	server := httptest.NewServer(New(app).Handler())
	t.Cleanup(func() { server.Close(); app.Close(); repo.Close() })
	return server
}
func TestCreateAndQuery(t *testing.T) {
	server := testServer(t)
	body := []byte(`{"case_version":0,"case_id":"api-case","language_code":"x","community_name":"社区","intended_use":"research","curator_id":"curator","consents":[{"consent_id":"c1","participant_code":"p1","allowed_purposes":["research"],"prohibited_purposes":[],"allowed_audiences":["researcher"],"geographic_limits":["*"],"sensitive_markers":[],"evidence_digest":"digest"}]}`)
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/cases", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "api-key")
	req.Header.Set("X-Actor-ID", "curator")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 201 {
		t.Fatalf("创建状态=%d", resp.StatusCode)
	}
	resp, err = http.Get(server.URL + "/api/v1/cases/api-case")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("查询状态=%d", resp.StatusCode)
	}
}
func TestStrictUnknownField(t *testing.T) {
	server := testServer(t)
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/cases", bytes.NewBufferString(`{"case_version":0,"unknown":true}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "bad-key")
	req.Header.Set("X-Actor-ID", "actor")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("未知字段状态=%d", resp.StatusCode)
	}
}
