package domain

import "time"

type ReleaseCase struct {
	CaseID             string                `json:"case_id"`
	LanguageCode       string                `json:"language_code"`
	CommunityName      string                `json:"community_name"`
	IntendedUse        string                `json:"intended_use"`
	State              State                 `json:"state"`
	CaseVersion        uint64                `json:"case_version"`
	CuratorID          string                `json:"curator_id"`
	EthicsReviewerID   string                `json:"ethics_reviewer_id,omitempty"`
	CustodianID        string                `json:"custodian_id,omitempty"`
	CreatedAt          time.Time             `json:"created_at"`
	ArchiveDigest      string                `json:"archive_digest,omitempty"`
	Consents           []ParticipantConsent  `json:"consents"`
	Assets             []RecordingAsset      `json:"assets"`
	ReviewDecision     string                `json:"review_decision,omitempty"`
	ReviewConditions   []ReviewCondition     `json:"review_conditions"`
	Redactions         []RedactionDecision   `json:"redactions"`
	Policies           []AccessPolicy        `json:"policies"`
	EmbargoUntil       *time.Time            `json:"embargo_until,omitempty"`
	CandidateDigest    string                `json:"candidate_digest,omitempty"`
	PolicyReportDigest string                `json:"policy_report_digest,omitempty"`
	PolicyReport       []PolicyScenarioTrace `json:"policy_report,omitempty"`
	IssuanceRounds     []IssuanceRound       `json:"issuance_rounds,omitempty"`
	ReleaseTokenDigest string                `json:"release_token_digest,omitempty"`
	Events             []AuditEvent          `json:"events"`
}

func (c *ReleaseCase) RequireCurator(actor string) error {
	if actor == "" || actor != c.CuratorID {
		return Fail("curator_required", "只有个案资料整理人可执行此操作")
	}
	return nil
}

func NewCase(id, language, community, use, curator string, consents []ParticipantConsent, at time.Time) (*ReleaseCase, error) {
	if id == "" || language == "" || community == "" || use == "" || curator == "" {
		return nil, Fail("invalid_case", "个案标识、语种、社区、用途和资料整理人均为必填")
	}
	c := &ReleaseCase{CaseID: id, LanguageCode: language, CommunityName: community, IntendedUse: use, State: Draft, CuratorID: curator, CreatedAt: at.UTC(), Consents: consents}
	return c, nil
}
func (c *ReleaseCase) EnsureMutable() error {
	if c.State == Archived {
		return Fail("case_archived", "个案已封存，不能再变更")
	}
	return nil
}
func (c *ReleaseCase) CheckVersion(v uint64) error {
	if v != c.CaseVersion {
		return VersionProblem(c.CaseVersion)
	}
	return nil
}
func (c *ReleaseCase) FindConsent(id string) *ParticipantConsent {
	for i := range c.Consents {
		if c.Consents[i].ConsentID == id {
			return &c.Consents[i]
		}
	}
	return nil
}
func (c *ReleaseCase) FindAsset(id string) *RecordingAsset {
	for i := range c.Assets {
		if c.Assets[i].AssetID == id {
			return &c.Assets[i]
		}
	}
	return nil
}
