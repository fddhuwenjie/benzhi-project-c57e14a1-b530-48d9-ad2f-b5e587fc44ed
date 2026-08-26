package domain

func (c *ReleaseCase) AcceptRedactions(decisions []RedactionDecision) error {
	if c.State != ReviewApproved {
		return Fail("invalid_state", "只有 review_approved 个案可验证脱敏")
	}
	c.Redactions = decisions
	c.State = RedactionVerified
	return nil
}
