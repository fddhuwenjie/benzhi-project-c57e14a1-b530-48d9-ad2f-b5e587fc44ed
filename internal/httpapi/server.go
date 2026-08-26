package httpapi

import (
	"net/http"
	"strings"

	"shengqiku/internal/application"
)

type Server struct {
	app *application.Service
	mux *http.ServeMux
}

func New(app *application.Service) *Server {
	s := &Server{app: app, mux: http.NewServeMux()}
	s.routes()
	return s
}
func (s *Server) Handler() http.Handler { return requestID(s.mux) }
func (s *Server) routes() {
	s.mux.HandleFunc("GET /ready", s.Ready)
	s.mux.HandleFunc("POST /api/v1/cases", s.CreateCase)
	s.mux.HandleFunc("GET /api/v1/cases/{case_id}", s.GetCase)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/consent/freeze", s.FreezeConsent)
	s.mux.HandleFunc("PUT /api/v1/cases/{case_id}/consents/{consent_id}", s.UpsertConsent)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/consents/{consent_id}/withdraw", s.WithdrawConsent)
	s.mux.HandleFunc("DELETE /api/v1/cases/{case_id}/consents/{consent_id}", s.DeleteConsent)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/evidence", s.RegisterEvidence)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/review", s.SubmitReview)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/review/conditions/{condition_code}/evidence", s.SubmitConditionEvidence)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/review/conditions/{condition_code}/confirm", s.ReviewConditionEvidence)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/redactions/preflight", s.PreflightRedactions)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/redactions/verify", s.VerifyRedactions)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/policies/validate", s.ValidatePolicies)
	s.mux.HandleFunc("GET /api/v1/cases/{case_id}/policies/report", s.GetPolicyReport)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/issue", s.IssueCase)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/issue/remediations/{item_code}", s.SubmitIssuanceRemediation)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/issue/remediations/{item_code}/confirm", s.ReviewIssuanceRemediation)
	s.mux.HandleFunc("POST /api/v1/cases/{case_id}/archive", s.ArchiveCase)
	s.mux.HandleFunc("GET /api/v1/cases/{case_id}/integrity", s.GetIntegrity)
	s.mux.HandleFunc("GET /api/v1/cases/{case_id}/package", s.GetPackage)
}
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		}
		next.ServeHTTP(w, r)
	})
}
