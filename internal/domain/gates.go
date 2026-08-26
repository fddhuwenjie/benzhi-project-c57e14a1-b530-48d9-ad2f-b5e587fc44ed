package domain

func (c *ReleaseCase) AllowedActions() []string {
	switch c.State {
	case Draft:
		return []string{"upsert_consent", "withdraw_consent", "delete_consent", "freeze_consent"}
	case ConsentFrozen:
		return []string{"register_evidence"}
	case EvidenceRegistered, ReviewRequired:
		return []string{"review", "submit_condition_evidence", "review_condition_evidence"}
	case ReviewApproved:
		return []string{"preflight_redactions", "verify_redactions"}
	case RedactionVerified:
		return []string{"validate_policies"}
	case ReleaseCandidate:
		return []string{"issue", "submit_issuance_remediation", "review_issuance_remediation"}
	case Released:
		return []string{"archive"}
	default:
		return []string{}
	}
}
func (c *ReleaseCase) PendingGates() []string {
	switch c.State {
	case Draft:
		return []string{"同意基线完整且无撤回冲突"}
	case ConsentFrozen:
		return []string{"录音清单、摘要和同意覆盖完整"}
	case EvidenceRegistered, ReviewRequired:
		return []string{"独立伦理审查批准且条件闭合"}
	case ReviewApproved:
		return []string{"敏感片段脱敏覆盖验证"}
	case RedactionVerified:
		return []string{"访问规则场景验证"}
	case ReleaseCandidate:
		return []string{"独立保管员签发"}
	case Released:
		return []string{"确定性证据包复核与封存"}
	default:
		return []string{}
	}
}
