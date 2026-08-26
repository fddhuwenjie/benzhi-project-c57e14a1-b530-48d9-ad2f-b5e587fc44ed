package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

func TokenDigest(token string) string {
	s := sha256.Sum256([]byte(token))
	return hex.EncodeToString(s[:])
}
func (c *ReleaseCase) Issue(custodian, token, candidateDigest string, approve bool, items []string, at time.Time) error {
	if c.State != ReleaseCandidate {
		return Fail("invalid_state", "只有 release_candidate 个案可签发")
	}
	if custodian == "" || custodian == c.CuratorID || custodian == c.EthicsReviewerID {
		return Fail("role_conflict", "保管员必须独立于整理和伦理审查")
	}
	if candidateDigest != c.CandidateDigest {
		return Fail("candidate_mismatch", "候选清单摘要与当前版本不符")
	}
	if token == "" {
		return Fail("token_missing", "一次性签发令牌不能为空")
	}
	if n := len(c.IssuanceRounds); n > 0 && c.IssuanceRounds[n-1].Result == "rejected" {
		if custodian != c.IssuanceRounds[n-1].CustodianID {
			return Fail("custodian_mismatch", "新的签发尝试必须由原独立保管员执行")
		}
		for _, x := range c.IssuanceRounds[n-1].Remediations {
			if x.Status != "confirmed" {
				return Fail("issuance_remediation_pending", "签发整改项尚未全部复核")
			}
		}
	}
	round := IssuanceRound{Round: len(c.IssuanceRounds) + 1, CustodianID: custodian, CandidateDigest: candidateDigest, TokenDigest: TokenDigest(token), CreatedAt: at.UTC()}
	if !approve {
		if len(items) == 0 {
			return Fail("remediation_required", "驳回签发必须提交至少一项整改项")
		}
		for i, item := range items {
			item = strings.TrimSpace(item)
			if item == "" {
				return Fail("remediation_required", "整改项不能为空")
			}
			round.Remediations = append(round.Remediations, IssuanceRemediation{Code: fmt.Sprintf("item-%d", i+1), Description: item, Status: "pending"})
		}
		round.Result = "rejected"
		c.CustodianID = custodian
		c.ReleaseTokenDigest = round.TokenDigest
		c.IssuanceRounds = append(c.IssuanceRounds, round)
		return nil
	}
	round.Result = "approved"
	c.CustodianID = custodian
	c.ReleaseTokenDigest = round.TokenDigest
	c.IssuanceRounds = append(c.IssuanceRounds, round)
	c.State = Released
	return nil
}
func (c *ReleaseCase) SubmitIssuanceRemediation(actor, code, disposition, digest string, affects bool, at time.Time) error {
	if c.State != ReleaseCandidate {
		return Fail("invalid_state", "只有 release_candidate 个案可提交签发整改")
	}
	if err := c.RequireCurator(actor); err != nil {
		return err
	}
	if strings.TrimSpace(disposition) == "" || strings.TrimSpace(digest) == "" {
		return Fail("remediation_evidence_empty", "处置说明和证据摘要均不能为空")
	}
	if len(c.IssuanceRounds) == 0 {
		return Fail("issuance_round_missing", "没有待整改的签发轮次")
	}
	round := &c.IssuanceRounds[len(c.IssuanceRounds)-1]
	if round.Result != "rejected" {
		return Fail("issuance_round_missing", "没有待整改的签发轮次")
	}
	for i := range round.Remediations {
		if round.Remediations[i].Code == code {
			if round.Remediations[i].Status == "confirmed" {
				return Fail("remediation_confirmed", "整改项已经确认")
			}
			now := at.UTC()
			x := &round.Remediations[i]
			x.Disposition = disposition
			x.EvidenceDigest = digest
			x.AffectsCandidate = affects || remediationChangesCandidate(x.Description)
			x.SubmittedAt = &now
			x.Status = "review_pending"
			return nil
		}
	}
	return Fail("remediation_unknown", "签发整改项不存在")
}
func remediationChangesCandidate(description string) bool {
	lower := strings.ToLower(description)
	for _, word := range []string{"清单", "录音", "脱敏", "策略", "manifest", "redaction", "policy"} {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}
func (c *ReleaseCase) IssuanceRemediationAffectsCandidate(code string) bool {
	if len(c.IssuanceRounds) == 0 {
		return false
	}
	for _, x := range c.IssuanceRounds[len(c.IssuanceRounds)-1].Remediations {
		if x.Code == code {
			return x.AffectsCandidate
		}
	}
	return false
}
func (c *ReleaseCase) ReviewIssuanceRemediation(actor, code string, approve bool, at time.Time) error {
	if c.State != ReleaseCandidate {
		return Fail("invalid_state", "只有 release_candidate 个案可复核签发整改")
	}
	if len(c.IssuanceRounds) == 0 {
		return Fail("issuance_round_missing", "没有待复核的签发轮次")
	}
	round := &c.IssuanceRounds[len(c.IssuanceRounds)-1]
	if actor == "" || actor != round.CustodianID {
		return Fail("custodian_mismatch", "只有原独立保管员可复核整改")
	}
	for i := range round.Remediations {
		if round.Remediations[i].Code == code {
			x := &round.Remediations[i]
			if x.Status != "review_pending" {
				return Fail("remediation_not_reviewable", "整改项尚无可复核证据")
			}
			now := at.UTC()
			x.ReviewedAt = &now
			if approve {
				x.Status = "confirmed"
			} else {
				x.Status = "returned"
			}
			return nil
		}
	}
	return Fail("remediation_unknown", "签发整改项不存在")
}
func (c *ReleaseCase) Archive(digest string) error {
	if c.State != Released {
		return Fail("invalid_state", "只有 released 个案可封存")
	}
	if digest == "" {
		return Fail("archive_digest_missing", "证据包摘要不能为空")
	}
	c.ArchiveDigest = digest
	c.State = Archived
	return nil
}
