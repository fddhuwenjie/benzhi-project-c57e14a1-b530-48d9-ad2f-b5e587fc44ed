package application

import (
	"context"
	"time"

	"shengqiku/internal/domain"
	"shengqiku/internal/evidence"
)

func (s *Service) FreezeConsent(id string, meta Meta) (CaseView, error) {
	return s.mutate(id, "consent_frozen", meta, struct{}{}, func(c *domain.ReleaseCase) error {
		if err := c.RequireCurator(meta.ActorID); err != nil {
			return err
		}
		return c.FreezeConsent()
	})
}
func (s *Service) UpsertConsent(id, consentID string, meta Meta, in ConsentInput) (CaseView, error) {
	return s.UpsertConsentContext(context.Background(), id, consentID, meta, in)
}
func (s *Service) UpsertConsentContext(ctx context.Context, id, consentID string, meta Meta, in ConsentInput) (CaseView, error) {
	return s.mutateContext(ctx, id, "consent_upserted", meta, in, func(c *domain.ReleaseCase) error {
		if err := c.RequireCurator(meta.ActorID); err != nil {
			return err
		}
		return c.UpsertConsent(consentID, in.Consent)
	})
}
func (s *Service) WithdrawConsent(id, consentID string, meta Meta, in WithdrawConsentInput) (CaseView, error) {
	return s.mutate(id, "consent_withdrawn", meta, in, func(c *domain.ReleaseCase) error {
		if err := c.RequireCurator(meta.ActorID); err != nil {
			return err
		}
		if in.WithdrawnAt.After(s.clock()) {
			return domain.Fail("withdrawal_time_invalid", "撤回时间不能晚于当前时间")
		}
		return c.WithdrawConsent(consentID, in.WithdrawnAt)
	})
}
func (s *Service) DeleteConsent(id, consentID string, meta Meta) (CaseView, error) {
	return s.mutate(id, "consent_deleted", meta, map[string]string{"consent_id": consentID}, func(c *domain.ReleaseCase) error {
		if err := c.RequireCurator(meta.ActorID); err != nil {
			return err
		}
		return c.DeleteConsent(consentID)
	})
}
func (s *Service) RegisterEvidence(id string, meta Meta, in RegisterEvidence) (CaseView, error) {
	return s.mutate(id, "evidence_registered", meta, in, func(c *domain.ReleaseCase) error {
		if err := c.RequireCurator(meta.ActorID); err != nil {
			return err
		}
		normalized, report := evidence.ValidateRegistration(c, in.Assets)
		if len(report.Issues) > 0 {
			return domain.FailDetails("evidence_validation_failed", "录音证据存在授权或清单问题", report)
		}
		return c.AcceptEvidence(normalized, s.clock())
	})
}
func (s *Service) Review(id string, meta Meta, in ReviewInput) (CaseView, error) {
	return s.mutate(id, "review_decided", meta, in, func(c *domain.ReleaseCase) error { return c.DecideReview(meta.ActorID, in.Decision, in.Conditions) })
}
func (s *Service) SubmitConditionEvidence(id, code string, meta Meta, in ConditionEvidenceInput) (CaseView, error) {
	return s.mutate(id, "review_condition_evidence_submitted", meta, in, func(c *domain.ReleaseCase) error {
		return c.SubmitConditionEvidence(meta.ActorID, code, in.Description, in.EvidenceDigest, s.clock())
	})
}
func (s *Service) ReviewConditionEvidence(id, code string, meta Meta, in ConditionReviewInput) (CaseView, error) {
	return s.mutate(id, "review_condition_evidence_reviewed", meta, in, func(c *domain.ReleaseCase) error {
		return c.ReviewConditionEvidence(meta.ActorID, code, in.SubmissionID, in.Approve, in.Note, s.clock())
	})
}

type RedactionPreflightView struct {
	CaseID      string                   `json:"case_id"`
	CaseVersion uint64                   `json:"case_version"`
	State       domain.State             `json:"state"`
	Report      evidence.RedactionReport `json:"report"`
}

func (s *Service) PreflightRedactions(id string, meta Meta, in RedactionInput) (out RedactionPreflightView, err error) {
	s.coord.do(id, func() {
		if meta.IdempotencyKey == "" {
			err = domain.Fail("idempotency_required", "缺少 Idempotency-Key")
			return
		}
		if meta.ActorID == "" {
			err = domain.Fail("actor_required", "缺少 X-Actor-ID")
			return
		}
		var c *domain.ReleaseCase
		c, err = s.repo.Get(id)
		if err != nil {
			return
		}
		if err = c.CheckVersion(meta.CaseVersion); err != nil {
			return
		}
		if c.State != domain.ReviewApproved {
			err = domain.Fail("invalid_state", "只有 review_approved 个案可预检脱敏")
			return
		}
		out = RedactionPreflightView{CaseID: id, CaseVersion: c.CaseVersion, State: c.State, Report: evidence.DiagnoseRedactions(c, in.Decisions)}
	})
	return
}
func (s *Service) VerifyRedactions(id string, meta Meta, in RedactionInput) (CaseView, error) {
	return s.mutate(id, "redaction_verified", meta, in, func(c *domain.ReleaseCase) error {
		if err := c.RequireCurator(meta.ActorID); err != nil {
			return err
		}
		report := evidence.DiagnoseRedactions(c, in.Decisions)
		if len(report.Issues) > 0 {
			return domain.FailDetails("redaction_diagnostics_failed", "脱敏覆盖诊断未通过", report)
		}
		now := s.clock().UTC()
		for i := range report.Normalized {
			report.Normalized[i].VerifiedAt = &now
		}
		return c.AcceptRedactions(report.Normalized)
	})
}
func (s *Service) ValidatePolicies(id string, meta Meta, in PolicyInput) (CaseView, error) {
	return s.mutate(id, "release_candidate_created", meta, in, func(c *domain.ReleaseCase) error {
		if err := c.RequireCurator(meta.ActorID); err != nil {
			return err
		}
		results, err := evidence.ValidatePolicies(c, in.Policies, in.EmbargoUntil, s.clock())
		if err != nil {
			return err
		}
		reportDigest, err := evidence.PolicyReportDigest(results)
		if err != nil {
			return err
		}
		_, digest, err := evidence.CandidateWithReport(c, in.Policies, c.Redactions, reportDigest)
		if err != nil {
			return err
		}
		return c.AcceptPolicies(in.Policies, in.EmbargoUntil, digest, reportDigest, results)
	})
}
func (s *Service) Issue(id string, meta Meta, in IssueInput) (CaseView, error) {
	operation := "case_issued"
	if !in.Approve {
		operation = "issuance_rejected"
	}
	return s.mutate(id, operation, meta, in, func(c *domain.ReleaseCase) error {
		return c.Issue(meta.ActorID, in.Token, in.CandidateDigest, in.Approve, in.RemediationItems, s.clock())
	})
}
func (s *Service) SubmitIssuanceRemediation(id, code string, meta Meta, in IssuanceRemediationInput) (CaseView, error) {
	return s.mutate(id, "issuance_remediation_submitted", meta, in, func(c *domain.ReleaseCase) error {
		if err := c.SubmitIssuanceRemediation(meta.ActorID, code, in.Disposition, in.EvidenceDigest, in.AffectsCandidate, s.clock()); err != nil {
			return err
		}
		if c.IssuanceRemediationAffectsCandidate(code) {
			_, digest, err := evidence.Candidate(c, c.Policies, c.Redactions)
			if err != nil {
				return err
			}
			c.CandidateDigest = digest
		}
		return nil
	})
}
func (s *Service) ReviewIssuanceRemediation(id, code string, meta Meta, in IssuanceRemediationReviewInput) (CaseView, error) {
	return s.mutate(id, "issuance_remediation_reviewed", meta, in, func(c *domain.ReleaseCase) error {
		return c.ReviewIssuanceRemediation(meta.ActorID, code, in.Approve, s.clock())
	})
}
func (s *Service) Archive(id string, meta Meta) (CaseView, error) {
	var packageData []byte
	var packageDigest string
	view, err := s.mutate(id, "case_archived", meta, struct{}{}, func(c *domain.ReleaseCase) error {
		data, digest, err := evidence.BuildPackage(c, time.Unix(0, 0).UTC())
		if err != nil {
			return err
		}
		if err = evidence.VerifyPackage(data, digest); err != nil {
			return err
		}
		packageData, packageDigest = data, digest
		return c.Archive(digest)
	})
	if err != nil {
		return CaseView{}, err
	}
	if len(packageData) > 0 {
		if err := s.repo.SavePackage(id, packageData, packageDigest); err != nil {
			return CaseView{}, err
		}
	}
	return view, nil
}
