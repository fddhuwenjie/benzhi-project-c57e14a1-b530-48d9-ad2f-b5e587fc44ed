package httpapi

import (
	"net/http"
	"time"

	"shengqiku/internal/application"
	"shengqiku/internal/domain"
)

func appMeta(m applicationMeta) application.Meta {
	return application.Meta{IdempotencyKey: m.Key, ActorID: m.Actor, CaseVersion: m.Version}
}
func (s *Server) CreateCase(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion   uint64                      `json:"case_version"`
		CaseID        string                      `json:"case_id"`
		LanguageCode  string                      `json:"language_code"`
		CommunityName string                      `json:"community_name"`
		IntendedUse   string                      `json:"intended_use"`
		CuratorID     string                      `json:"curator_id"`
		Consents      []domain.ParticipantConsent `json:"consents"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	in := application.CreateCase{CaseID: body.CaseID, LanguageCode: body.LanguageCode, CommunityName: body.CommunityName, IntendedUse: body.IntendedUse, CuratorID: body.CuratorID, Consents: body.Consents}
	v, err := s.app.CreateContext(r.Context(), appMeta(meta(r, body.CaseVersion)), in)
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 201, v)
}
func (s *Server) FreezeConsent(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion uint64 `json:"case_version"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.FreezeConsent(r.PathValue("case_id"), appMeta(meta(r, body.CaseVersion)))
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) UpsertConsent(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion uint64                    `json:"case_version"`
		Consent     domain.ParticipantConsent `json:"consent"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.UpsertConsent(r.PathValue("case_id"), r.PathValue("consent_id"), appMeta(meta(r, body.CaseVersion)), application.ConsentInput{Consent: body.Consent})
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) WithdrawConsent(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion uint64    `json:"case_version"`
		WithdrawnAt time.Time `json:"withdrawn_at"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.WithdrawConsent(r.PathValue("case_id"), r.PathValue("consent_id"), appMeta(meta(r, body.CaseVersion)), application.WithdrawConsentInput{WithdrawnAt: body.WithdrawnAt})
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) DeleteConsent(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion uint64 `json:"case_version"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.DeleteConsent(r.PathValue("case_id"), r.PathValue("consent_id"), appMeta(meta(r, body.CaseVersion)))
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) RegisterEvidence(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion uint64                  `json:"case_version"`
		Assets      []domain.RecordingAsset `json:"assets"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.RegisterEvidence(r.PathValue("case_id"), appMeta(meta(r, body.CaseVersion)), application.RegisterEvidence{Assets: body.Assets})
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) SubmitReview(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion uint64                   `json:"case_version"`
		Decision    string                   `json:"decision"`
		Conditions  []domain.ReviewCondition `json:"conditions"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.Review(r.PathValue("case_id"), appMeta(meta(r, body.CaseVersion)), application.ReviewInput{Decision: body.Decision, Conditions: body.Conditions})
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) SubmitConditionEvidence(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion    uint64 `json:"case_version"`
		Description    string `json:"description"`
		EvidenceDigest string `json:"evidence_digest"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.SubmitConditionEvidence(r.PathValue("case_id"), r.PathValue("condition_code"), appMeta(meta(r, body.CaseVersion)), application.ConditionEvidenceInput{Description: body.Description, EvidenceDigest: body.EvidenceDigest})
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) ReviewConditionEvidence(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion  uint64 `json:"case_version"`
		SubmissionID string `json:"submission_id"`
		Approve      bool   `json:"approve"`
		Note         string `json:"note,omitempty"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.ReviewConditionEvidence(r.PathValue("case_id"), r.PathValue("condition_code"), appMeta(meta(r, body.CaseVersion)), application.ConditionReviewInput{SubmissionID: body.SubmissionID, Approve: body.Approve, Note: body.Note})
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) PreflightRedactions(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion uint64                     `json:"case_version"`
		Decisions   []domain.RedactionDecision `json:"decisions"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.PreflightRedactions(r.PathValue("case_id"), appMeta(meta(r, body.CaseVersion)), application.RedactionInput{Decisions: body.Decisions})
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) VerifyRedactions(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion uint64                     `json:"case_version"`
		Decisions   []domain.RedactionDecision `json:"decisions"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.VerifyRedactions(r.PathValue("case_id"), appMeta(meta(r, body.CaseVersion)), application.RedactionInput{Decisions: body.Decisions})
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) ValidatePolicies(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion  uint64                `json:"case_version"`
		Policies     []domain.AccessPolicy `json:"policies"`
		EmbargoUntil *time.Time            `json:"embargo_until,omitempty"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.ValidatePolicies(r.PathValue("case_id"), appMeta(meta(r, body.CaseVersion)), application.PolicyInput{Policies: body.Policies, EmbargoUntil: body.EmbargoUntil})
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) IssueCase(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion      uint64   `json:"case_version"`
		CandidateDigest  string   `json:"candidate_digest"`
		Token            string   `json:"token"`
		Approve          bool     `json:"approve"`
		RemediationItems []string `json:"remediation_items,omitempty"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.Issue(r.PathValue("case_id"), appMeta(meta(r, body.CaseVersion)), application.IssueInput{CandidateDigest: body.CandidateDigest, Token: body.Token, Approve: body.Approve, RemediationItems: body.RemediationItems})
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) SubmitIssuanceRemediation(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion      uint64 `json:"case_version"`
		Disposition      string `json:"disposition"`
		EvidenceDigest   string `json:"evidence_digest"`
		AffectsCandidate bool   `json:"affects_candidate,omitempty"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.SubmitIssuanceRemediation(r.PathValue("case_id"), r.PathValue("item_code"), appMeta(meta(r, body.CaseVersion)), application.IssuanceRemediationInput{Disposition: body.Disposition, EvidenceDigest: body.EvidenceDigest, AffectsCandidate: body.AffectsCandidate})
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) ReviewIssuanceRemediation(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion uint64 `json:"case_version"`
		Approve     bool   `json:"approve"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.ReviewIssuanceRemediation(r.PathValue("case_id"), r.PathValue("item_code"), appMeta(meta(r, body.CaseVersion)), application.IssuanceRemediationReviewInput{Approve: body.Approve})
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) ArchiveCase(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseVersion uint64 `json:"case_version"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		problem(w, err)
		return
	}
	v, err := s.app.Archive(r.PathValue("case_id"), appMeta(meta(r, body.CaseVersion)))
	if err != nil {
		problem(w, err)
		return
	}
	writeJSON(w, 200, v)
}
