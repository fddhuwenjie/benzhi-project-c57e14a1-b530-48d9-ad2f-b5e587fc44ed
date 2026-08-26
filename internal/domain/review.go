package domain

import (
	"fmt"
	"strings"
	"time"
)

func (c *ReleaseCase) DecideReview(reviewer, decision string, conditions []ReviewCondition) error {
	if c.State != EvidenceRegistered && c.State != ReviewRequired {
		return Fail("invalid_state", "当前阶段不可提交伦理决定")
	}
	if reviewer == "" || reviewer == c.CuratorID {
		return Fail("role_conflict", "伦理审查人与资料整理人必须职责分离")
	}
	if c.EthicsReviewerID != "" && reviewer != c.EthicsReviewerID {
		return Fail("reviewer_mismatch", "伦理决定只能由原伦理审查人继续处理")
	}
	if c.EthicsReviewerID != "" && len(c.ReviewConditions) > 0 {
		return Fail("review_conditions_locked", "既有伦理条件必须通过整改证据逐项闭合")
	}
	if decision != "approved" && decision != "rejected" {
		return Fail("review_decision_invalid", "伦理结论必须为 approved 或 rejected")
	}
	seen := map[string]bool{}
	for i := range conditions {
		conditions[i].Code = strings.TrimSpace(conditions[i].Code)
		conditions[i].Description = strings.TrimSpace(conditions[i].Description)
		if conditions[i].Code == "" || conditions[i].Description == "" {
			return Fail("review_condition_incomplete", "伦理条件 code 和说明均不能为空")
		}
		if seen[conditions[i].Code] {
			return Fail("review_condition_duplicate", "伦理条件 code 重复：%s", conditions[i].Code)
		}
		seen[conditions[i].Code] = true
		if conditions[i].Closed {
			return Fail("condition_direct_close_forbidden", "伦理条件不能由提交请求直接闭合")
		}
	}
	c.EthicsReviewerID = reviewer
	c.ReviewDecision = decision
	c.ReviewConditions = conditions
	if decision == "approved" && len(conditions) == 0 {
		c.State = ReviewApproved
	} else {
		c.State = ReviewRequired
	}
	return nil
}

func (c *ReleaseCase) SubmitConditionEvidence(actor, code, description, digest string, at time.Time) error {
	if c.State != ReviewRequired {
		return Fail("invalid_state", "只有 review_required 个案可提交整改证据")
	}
	if err := c.RequireCurator(actor); err != nil {
		return err
	}
	if strings.TrimSpace(description) == "" || strings.TrimSpace(digest) == "" {
		return Fail("remediation_evidence_empty", "整改说明和证据摘要均不能为空")
	}
	for i := range c.ReviewConditions {
		if c.ReviewConditions[i].Code == code {
			if c.ReviewConditions[i].Closed {
				return Fail("condition_closed", "伦理条件已经闭合")
			}
			e := ConditionEvidence{SubmissionID: fmt.Sprintf("%s-%d", code, len(c.ReviewConditions[i].Evidence)+1), Description: description, EvidenceDigest: digest, SubmittedBy: actor, SubmittedAt: at.UTC(), Status: "pending"}
			c.ReviewConditions[i].Evidence = append(c.ReviewConditions[i].Evidence, e)
			return nil
		}
	}
	return Fail("condition_unknown", "伦理条件不存在：%s", code)
}

func (c *ReleaseCase) ReviewConditionEvidence(actor, code, submissionID string, approve bool, note string, at time.Time) error {
	if c.State != ReviewRequired {
		return Fail("invalid_state", "只有 review_required 个案可复核整改证据")
	}
	if actor == "" || actor != c.EthicsReviewerID {
		return Fail("reviewer_mismatch", "只有原伦理审查人可复核整改证据")
	}
	for i := range c.ReviewConditions {
		if c.ReviewConditions[i].Code == code {
			if submissionID == "" {
				for j := len(c.ReviewConditions[i].Evidence) - 1; j >= 0; j-- {
					if c.ReviewConditions[i].Evidence[j].Status == "pending" {
						submissionID = c.ReviewConditions[i].Evidence[j].SubmissionID
						break
					}
				}
			}
			for j := range c.ReviewConditions[i].Evidence {
				e := &c.ReviewConditions[i].Evidence[j]
				if e.SubmissionID == submissionID {
					if e.Status != "pending" {
						return Fail("evidence_already_reviewed", "整改证据已经复核")
					}
					now := at.UTC()
					e.ReviewedAt = &now
					e.ReviewedBy = actor
					e.ReviewNote = note
					if approve {
						e.Status = "confirmed"
						c.ReviewConditions[i].Closed = true
					} else {
						e.Status = "returned"
					}
					if c.ReviewDecision == "approved" {
						all := true
						for _, x := range c.ReviewConditions {
							if !x.Closed {
								all = false
							}
						}
						if all {
							c.State = ReviewApproved
						}
					}
					return nil
				}
			}
			return Fail("condition_evidence_missing", "指定条件没有该整改证据")
		}
	}
	return Fail("condition_unknown", "伦理条件不存在：%s", code)
}
