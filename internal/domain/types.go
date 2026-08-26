package domain

import "time"

type State string

const (
	Draft              State = "draft"
	ConsentFrozen      State = "consent_frozen"
	EvidenceRegistered State = "evidence_registered"
	ReviewRequired     State = "review_required"
	ReviewApproved     State = "review_approved"
	RedactionVerified  State = "redaction_verified"
	ReleaseCandidate   State = "release_candidate"
	Released           State = "released"
	Archived           State = "archived"
)

type ParticipantConsent struct {
	ConsentID          string     `json:"consent_id"`
	ParticipantCode    string     `json:"participant_code"`
	AllowedPurposes    []string   `json:"allowed_purposes"`
	ProhibitedPurposes []string   `json:"prohibited_purposes"`
	AllowedAudiences   []string   `json:"allowed_audiences"`
	GeographicLimits   []string   `json:"geographic_limits"`
	ExpiresAt          *time.Time `json:"expires_at,omitempty"`
	WithdrawnAt        *time.Time `json:"withdrawn_at,omitempty"`
	SensitiveMarkers   []string   `json:"sensitive_markers"`
	EvidenceDigest     string     `json:"evidence_digest"`
}

type Segment struct {
	StartMS int64  `json:"start_ms"`
	EndMS   int64  `json:"end_ms"`
	Marker  string `json:"marker"`
}

type RecordingAsset struct {
	AssetID           string            `json:"asset_id"`
	ManifestName      string            `json:"manifest_name"`
	ContentDigest     string            `json:"content_digest"`
	DurationMS        int64             `json:"duration_ms"`
	CapturedOn        string            `json:"captured_on"`
	SpeakerCodes      []string          `json:"speaker_codes"`
	ConsentIDs        []string          `json:"consent_ids"`
	SensitiveSegments []Segment         `json:"sensitive_segments"`
	RegisteredAt      time.Time         `json:"registered_at"`
	AuthorizationMap  map[string]string `json:"authorization_map,omitempty"`
}

type RedactionDecision struct {
	DecisionID string     `json:"decision_id"`
	AssetID    string     `json:"asset_id"`
	StartMS    int64      `json:"start_ms"`
	EndMS      int64      `json:"end_ms"`
	Action     string     `json:"action"`
	ReasonCode string     `json:"reason_code"`
	DecidedBy  string     `json:"decided_by"`
	VerifiedAt *time.Time `json:"verified_at,omitempty"`
}

type AccessPolicy struct {
	PolicyID     string     `json:"policy_id"`
	Purpose      string     `json:"purpose"`
	Audience     string     `json:"audience"`
	Region       string     `json:"region"`
	ValidFrom    time.Time  `json:"valid_from"`
	ValidUntil   *time.Time `json:"valid_until,omitempty"`
	CitationMode string     `json:"citation_mode"`
	Effect       string     `json:"effect"`
	Priority     int        `json:"priority"`
}

type ReviewCondition struct {
	Code        string              `json:"code"`
	Description string              `json:"description"`
	Closed      bool                `json:"closed"`
	Evidence    []ConditionEvidence `json:"evidence,omitempty"`
}

type ConditionEvidence struct {
	SubmissionID   string     `json:"submission_id"`
	Description    string     `json:"description"`
	EvidenceDigest string     `json:"evidence_digest"`
	SubmittedBy    string     `json:"submitted_by"`
	SubmittedAt    time.Time  `json:"submitted_at"`
	Status         string     `json:"status"`
	ReviewedBy     string     `json:"reviewed_by,omitempty"`
	ReviewedAt     *time.Time `json:"reviewed_at,omitempty"`
	ReviewNote     string     `json:"review_note,omitempty"`
}

type PolicyScenarioTrace struct {
	Name        string    `json:"name"`
	Purpose     string    `json:"purpose"`
	Audience    string    `json:"audience"`
	Region      string    `json:"region"`
	EvaluatedAt time.Time `json:"evaluated_at"`
	PolicyID    string    `json:"policy_id,omitempty"`
	Priority    int       `json:"priority,omitempty"`
	Effect      string    `json:"effect"`
	Reason      string    `json:"reason"`
	Passed      bool      `json:"passed"`
	ConflictIDs []string  `json:"conflict_policy_ids,omitempty"`
}

type IssuanceRemediation struct {
	Code             string     `json:"code"`
	Description      string     `json:"description"`
	Status           string     `json:"status"`
	Disposition      string     `json:"disposition,omitempty"`
	EvidenceDigest   string     `json:"evidence_digest,omitempty"`
	AffectsCandidate bool       `json:"affects_candidate,omitempty"`
	SubmittedAt      *time.Time `json:"submitted_at,omitempty"`
	ReviewedAt       *time.Time `json:"reviewed_at,omitempty"`
}

type IssuanceRound struct {
	Round           int                   `json:"round"`
	CustodianID     string                `json:"custodian_id"`
	CandidateDigest string                `json:"candidate_digest"`
	Result          string                `json:"result"`
	TokenDigest     string                `json:"token_digest"`
	CreatedAt       time.Time             `json:"created_at"`
	Remediations    []IssuanceRemediation `json:"remediations,omitempty"`
}
