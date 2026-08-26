package httpapi

import (
	"errors"
	"net/http"

	"shengqiku/internal/domain"
)

type problemBody struct {
	Code           string `json:"code"`
	Message        string `json:"message"`
	CurrentVersion uint64 `json:"current_version,omitempty"`
	Details        any    `json:"details,omitempty"`
}

func problem(w http.ResponseWriter, err error) {
	status := http.StatusUnprocessableEntity
	body := problemBody{Code: "request_invalid", Message: "请求未通过校验"}
	var p *domain.Problem
	if errors.As(err, &p) {
		body = problemBody{p.Code, p.Message, p.CurrentVersion, p.Details}
		switch p.Code {
		case "case_not_found":
			status = 404
		case "case_exists", "version_conflict", "idempotency_mismatch", "token_reused":
			status = 409
		case "idempotency_required", "actor_required":
			status = 400
		case "case_archived":
			status = 423
		}
	} else if err != nil {
		body.Message = err.Error()
		status = 400
	}
	writeJSON(w, status, body)
}
func meta(r *http.Request, version uint64) applicationMeta {
	return applicationMeta{Key: r.Header.Get("Idempotency-Key"), Actor: r.Header.Get("X-Actor-ID"), Version: version}
}

type applicationMeta struct {
	Key, Actor string
	Version    uint64
}
