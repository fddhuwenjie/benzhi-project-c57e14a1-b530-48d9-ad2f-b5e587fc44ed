package domain

import "encoding/json"

// MutationPayload 同时保存命令证据与执行后的最小聚合状态，使事件日志在快照丢失时仍可独立重建。
type MutationPayload struct {
	Request json.RawMessage `json:"request"`
	Result  ReplayState     `json:"result"`
}

type ReplayState struct {
	CaseID             string                `json:"case_id"`
	LanguageCode       string                `json:"language_code"`
	CommunityName      string                `json:"community_name"`
	IntendedUse        string                `json:"intended_use"`
	State              State                 `json:"state"`
	CuratorID          string                `json:"curator_id"`
	EthicsReviewerID   string                `json:"ethics_reviewer_id,omitempty"`
	CustodianID        string                `json:"custodian_id,omitempty"`
	CreatedAt          string                `json:"created_at"`
	ArchiveDigest      string                `json:"archive_digest,omitempty"`
	Consents           []ParticipantConsent  `json:"consents"`
	Assets             []RecordingAsset      `json:"assets"`
	ReviewDecision     string                `json:"review_decision,omitempty"`
	ReviewConditions   []ReviewCondition     `json:"review_conditions"`
	Redactions         []RedactionDecision   `json:"redactions"`
	Policies           []AccessPolicy        `json:"policies"`
	EmbargoUntil       string                `json:"embargo_until,omitempty"`
	CandidateDigest    string                `json:"candidate_digest,omitempty"`
	PolicyReportDigest string                `json:"policy_report_digest,omitempty"`
	PolicyReport       []PolicyScenarioTrace `json:"policy_report,omitempty"`
	IssuanceRounds     []IssuanceRound       `json:"issuance_rounds,omitempty"`
	ReleaseTokenDigest string                `json:"release_token_digest,omitempty"`
}

func Payload(request any, c *ReleaseCase) (MutationPayload, error) {
	b, err := json.Marshal(request)
	if err != nil {
		return MutationPayload{}, err
	}
	state := ReplayState{CaseID: c.CaseID, LanguageCode: c.LanguageCode, CommunityName: c.CommunityName, IntendedUse: c.IntendedUse, State: c.State, CuratorID: c.CuratorID, EthicsReviewerID: c.EthicsReviewerID, CustodianID: c.CustodianID, CreatedAt: c.CreatedAt.UTC().Format("2006-01-02T15:04:05.999999999Z07:00"), ArchiveDigest: c.ArchiveDigest, Consents: c.Consents, Assets: c.Assets, ReviewDecision: c.ReviewDecision, ReviewConditions: c.ReviewConditions, Redactions: c.Redactions, Policies: c.Policies, CandidateDigest: c.CandidateDigest, PolicyReportDigest: c.PolicyReportDigest, PolicyReport: c.PolicyReport, IssuanceRounds: c.IssuanceRounds, ReleaseTokenDigest: c.ReleaseTokenDigest}
	if c.EmbargoUntil != nil {
		state.EmbargoUntil = c.EmbargoUntil.UTC().Format("2006-01-02T15:04:05.999999999Z07:00")
	}
	return MutationPayload{Request: b, Result: state}, nil
}
