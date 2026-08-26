package httpapi

import (
	"net/http"
	"shengqiku/internal/domain"
	"strings"
)

func (s *Server) Ready(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"ready": true, "service": "声契库"})
}
func (s *Server) GetCase(w http.ResponseWriter, r *http.Request) {
	v, err := s.app.Get(r.PathValue("case_id"))
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) GetIntegrity(w http.ResponseWriter, r *http.Request) {
	v, err := s.app.Integrity(r.PathValue("case_id"))
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) GetPolicyReport(w http.ResponseWriter, r *http.Request) {
	v, err := s.app.Get(r.PathValue("case_id"))
	if err != nil {
		problem(w, err)
		return
	}
	if v.State != "release_candidate" && v.State != "released" && v.State != "archived" {
		problem(w, domain.Fail("report_unavailable", "当前个案尚无访问策略报告"))
		return
	}
	writeJSON(w, 200, v.PolicyReport)
}
func (s *Server) GetPackage(w http.ResponseWriter, r *http.Request) {
	data, digest, _, err := s.app.ReadPackage(r.PathValue("case_id"))
	if err != nil {
		problem(w, err)
		return
	}
	w.Header().Set("ETag", `"`+digest+`"`)
	w.Header().Set("X-Archive-Digest", digest)
	if strings.Trim(r.Header.Get("If-None-Match"), `"`) == digest {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(200)
	_, _ = w.Write(data)
}
