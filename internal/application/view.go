package application

import (
	"shengqiku/internal/domain"
	"shengqiku/internal/evidence"
	"shengqiku/internal/store"
	"time"
)

type EventSummary struct {
	Sequence uint64 `json:"sequence"`
	Type     string `json:"type"`
	ActorID  string `json:"actor_id"`
	Digest   string `json:"digest"`
}
type CaseView struct {
	CaseID           string           `json:"case_id"`
	State            domain.State     `json:"state"`
	CaseVersion      uint64           `json:"case_version"`
	AllowedActions   []string         `json:"allowed_actions"`
	PendingGates     []string         `json:"pending_gates"`
	CandidateDigest  string           `json:"candidate_digest,omitempty"`
	ArchiveDigest    string           `json:"archive_digest,omitempty"`
	Events           []EventSummary   `json:"events"`
	ConsentSummary   ConsentSummary   `json:"consent_summary"`
	AssetCoverage    []AssetCoverage  `json:"asset_coverage,omitempty"`
	ConditionSummary ConditionSummary `json:"condition_summary"`
	PolicyReport     PolicyReportView `json:"policy_report"`
	IssuanceSummary  IssuanceSummary  `json:"issuance_summary"`
}
type ConsentSummary struct {
	Count              int                 `json:"count"`
	WithdrawnOrExpired []string            `json:"withdrawn_or_expired,omitempty"`
	MissingFields      map[string][]string `json:"missing_fields,omitempty"`
}
type AssetCoverage struct {
	AssetID         string `json:"asset_id"`
	SpeakerCount    int    `json:"speaker_count"`
	AuthorizedCount int    `json:"authorized_count"`
}
type ConditionSummary struct {
	PendingRemediation      []string `json:"pending_remediation"`
	PendingReview           []string `json:"pending_review"`
	Closed                  []string `json:"closed"`
	PendingRemediationCount int      `json:"pending_remediation_count"`
	PendingReviewCount      int      `json:"pending_review_count"`
	ClosedCount             int      `json:"closed_count"`
}
type PolicyReportView struct {
	Digest    string                       `json:"digest,omitempty"`
	Passed    int                          `json:"passed"`
	Denied    int                          `json:"denied"`
	Scenarios []domain.PolicyScenarioTrace `json:"scenarios,omitempty"`
}
type IssuanceSummary struct {
	PendingRemediation      []string `json:"pending_remediation"`
	PendingReview           []string `json:"pending_review"`
	CandidateDigest         string   `json:"current_candidate_digest,omitempty"`
	PendingRemediationCount int      `json:"pending_remediation_count"`
	PendingReviewCount      int      `json:"pending_review_count"`
}

func viewOf(c *domain.ReleaseCase) CaseView {
	v := CaseView{CaseID: c.CaseID, State: c.State, CaseVersion: c.CaseVersion, AllowedActions: c.AllowedActions(), PendingGates: c.PendingGates(), CandidateDigest: c.CandidateDigest, ArchiveDigest: c.ArchiveDigest}
	v.ConsentSummary.Count = len(c.Consents)
	v.ConsentSummary.MissingFields = map[string][]string{}
	now := time.Now().UTC()
	for _, x := range c.Consents {
		if x.WithdrawnAt != nil || (x.ExpiresAt != nil && x.ExpiresAt.Before(now)) {
			v.ConsentSummary.WithdrawnOrExpired = append(v.ConsentSummary.WithdrawnOrExpired, x.ConsentID)
		}
		var missing []string
		if x.ParticipantCode == "" {
			missing = append(missing, "participant_code")
		}
		if len(x.AllowedPurposes) == 0 {
			missing = append(missing, "allowed_purposes")
		}
		if len(x.AllowedAudiences) == 0 {
			missing = append(missing, "allowed_audiences")
		}
		if x.EvidenceDigest == "" {
			missing = append(missing, "evidence_digest")
		}
		if len(missing) > 0 {
			v.ConsentSummary.MissingFields[x.ConsentID] = missing
		}
	}
	for _, a := range c.Assets {
		v.AssetCoverage = append(v.AssetCoverage, AssetCoverage{AssetID: a.AssetID, SpeakerCount: len(a.SpeakerCodes), AuthorizedCount: len(a.AuthorizationMap)})
	}
	for _, x := range c.ReviewConditions {
		if x.Closed {
			v.ConditionSummary.Closed = append(v.ConditionSummary.Closed, x.Code)
			continue
		}
		pending := false
		for _, e := range x.Evidence {
			if e.Status == "pending" {
				pending = true
			}
		}
		if pending {
			v.ConditionSummary.PendingReview = append(v.ConditionSummary.PendingReview, x.Code)
		} else {
			v.ConditionSummary.PendingRemediation = append(v.ConditionSummary.PendingRemediation, x.Code)
		}
	}
	v.ConditionSummary.PendingRemediationCount = len(v.ConditionSummary.PendingRemediation)
	v.ConditionSummary.PendingReviewCount = len(v.ConditionSummary.PendingReview)
	v.ConditionSummary.ClosedCount = len(v.ConditionSummary.Closed)
	v.PolicyReport.Digest = c.PolicyReportDigest
	v.PolicyReport.Scenarios = c.PolicyReport
	for _, x := range c.PolicyReport {
		if x.Passed {
			v.PolicyReport.Passed++
		}
		if x.Effect == "deny" {
			v.PolicyReport.Denied++
		}
	}
	v.IssuanceSummary.CandidateDigest = c.CandidateDigest
	if len(c.IssuanceRounds) > 0 {
		for _, x := range c.IssuanceRounds[len(c.IssuanceRounds)-1].Remediations {
			if x.Status == "pending" || x.Status == "returned" {
				v.IssuanceSummary.PendingRemediation = append(v.IssuanceSummary.PendingRemediation, x.Code)
			} else if x.Status == "review_pending" {
				v.IssuanceSummary.PendingReview = append(v.IssuanceSummary.PendingReview, x.Code)
			}
		}
	}
	v.IssuanceSummary.PendingRemediationCount = len(v.IssuanceSummary.PendingRemediation)
	v.IssuanceSummary.PendingReviewCount = len(v.IssuanceSummary.PendingReview)
	for _, e := range c.Events {
		v.Events = append(v.Events, EventSummary{e.Sequence, e.EventType, e.ActorID, e.EventDigest})
	}
	return v
}

type IntegrityView struct {
	Case      CaseView               `json:"case"`
	Integrity store.Integrity        `json:"integrity"`
	Package   evidence.PackageReport `json:"package"`
}
