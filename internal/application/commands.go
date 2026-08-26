package application

import (
	"time"

	"shengqiku/internal/domain"
)

type Meta struct {
	IdempotencyKey string
	ActorID        string
	CaseVersion    uint64
}
type CreateCase struct {
	CaseID        string                      `json:"case_id"`
	LanguageCode  string                      `json:"language_code"`
	CommunityName string                      `json:"community_name"`
	IntendedUse   string                      `json:"intended_use"`
	CuratorID     string                      `json:"curator_id"`
	Consents      []domain.ParticipantConsent `json:"consents"`
}
type RegisterEvidence struct {
	Assets []domain.RecordingAsset `json:"assets"`
}
type ReviewInput struct {
	Decision   string                   `json:"decision"`
	Conditions []domain.ReviewCondition `json:"conditions"`
}
type ConsentInput struct {
	Consent domain.ParticipantConsent `json:"consent"`
}
type WithdrawConsentInput struct {
	WithdrawnAt time.Time `json:"withdrawn_at"`
}
type ConditionEvidenceInput struct {
	Description    string `json:"description"`
	EvidenceDigest string `json:"evidence_digest"`
}
type ConditionReviewInput struct {
	SubmissionID string `json:"submission_id"`
	Approve      bool   `json:"approve"`
	Note         string `json:"note,omitempty"`
}
type RedactionInput struct {
	Decisions []domain.RedactionDecision `json:"decisions"`
}
type PolicyInput struct {
	Policies     []domain.AccessPolicy `json:"policies"`
	EmbargoUntil *time.Time            `json:"embargo_until,omitempty"`
}
type IssueInput struct {
	CandidateDigest  string   `json:"candidate_digest"`
	Token            string   `json:"token"`
	Approve          bool     `json:"approve"`
	RemediationItems []string `json:"remediation_items,omitempty"`
}
type IssuanceRemediationInput struct {
	Disposition      string `json:"disposition"`
	EvidenceDigest   string `json:"evidence_digest"`
	AffectsCandidate bool   `json:"affects_candidate,omitempty"`
}
type IssuanceRemediationReviewInput struct {
	Approve bool `json:"approve"`
}
