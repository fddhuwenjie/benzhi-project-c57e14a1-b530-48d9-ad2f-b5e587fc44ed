package domain

import "time"

func (c *ReleaseCase) AcceptPolicies(policies []AccessPolicy, embargo *time.Time, digest, reportDigest string, report []PolicyScenarioTrace) error {
	if c.State != RedactionVerified {
		return Fail("invalid_state", "只有 redaction_verified 个案可生成发布候选")
	}
	if len(policies) == 0 || digest == "" {
		return Fail("policy_missing", "访问规则和候选清单摘要均为必填")
	}
	c.Policies = policies
	c.EmbargoUntil = embargo
	c.CandidateDigest = digest
	c.PolicyReportDigest = reportDigest
	c.PolicyReport = report
	c.State = ReleaseCandidate
	return nil
}
