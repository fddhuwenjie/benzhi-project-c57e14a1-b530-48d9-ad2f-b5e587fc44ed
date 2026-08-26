package domain

import (
	"strings"
	"time"
)

func contains(ss []string, value string) bool {
	for _, s := range ss {
		if s == value {
			return true
		}
	}
	return false
}

func ValidateConsentSet(consents []ParticipantConsent, purpose string) error {
	if len(consents) == 0 {
		return Fail("consent_missing", "至少需要一条参与者同意记录")
	}
	seen := map[string]bool{}
	for _, x := range consents {
		if strings.TrimSpace(x.ConsentID) == "" || strings.TrimSpace(x.ParticipantCode) == "" || x.EvidenceDigest == "" {
			return Fail("consent_incomplete", "同意记录缺少标识、参与者代号或证据摘要")
		}
		if seen[x.ConsentID] {
			return Fail("consent_duplicate", "同意标识重复：%s", x.ConsentID)
		}
		seen[x.ConsentID] = true
		if len(x.AllowedPurposes) == 0 {
			return Fail("consent_incomplete", "参与者 %s 未声明允许用途", x.ParticipantCode)
		}
		for _, allowed := range x.AllowedPurposes {
			if contains(x.ProhibitedPurposes, allowed) {
				return Fail("consent_purpose_conflict", "同意 %s 的允许与禁用用途冲突：%s", x.ConsentID, allowed)
			}
		}
		if x.ExpiresAt != nil && x.WithdrawnAt != nil && x.WithdrawnAt.After(*x.ExpiresAt) {
			return Fail("consent_time_invalid", "同意 %s 的撤回时间晚于到期时间", x.ConsentID)
		}
		if x.WithdrawnAt != nil {
			return Fail("consent_withdrawn", "参与者 %s 已撤回同意", x.ParticipantCode)
		}
		if x.ExpiresAt != nil && !x.ExpiresAt.After(time.Now().UTC()) {
			return Fail("consent_expired", "参与者 %s 的同意已经到期", x.ParticipantCode)
		}
		if contains(x.ProhibitedPurposes, purpose) || !contains(x.AllowedPurposes, purpose) {
			return Fail("purpose_not_consented", "拟定用途不在参与者 %s 的同意范围内", x.ParticipantCode)
		}
		if len(x.AllowedAudiences) == 0 {
			return Fail("audience_missing", "参与者 %s 未声明允许用户类别", x.ParticipantCode)
		}
	}
	return nil
}

func validateConsentRecord(consents []ParticipantConsent, purpose string) error {
	seen := map[string]bool{}
	for _, c := range consents {
		if strings.TrimSpace(c.ConsentID) == "" || strings.TrimSpace(c.ParticipantCode) == "" || strings.TrimSpace(c.EvidenceDigest) == "" || len(c.AllowedPurposes) == 0 || len(c.AllowedAudiences) == 0 {
			return Fail("consent_incomplete", "同意记录缺少标识、参与者代号、用途、用户类别或证据摘要")
		}
		if seen[c.ConsentID] {
			return Fail("consent_duplicate", "同意标识重复：%s", c.ConsentID)
		}
		seen[c.ConsentID] = true
		for _, p := range c.AllowedPurposes {
			if contains(c.ProhibitedPurposes, p) {
				return Fail("consent_purpose_conflict", "同意 %s 的允许与禁用用途冲突：%s", c.ConsentID, p)
			}
		}
		if c.ExpiresAt != nil && c.WithdrawnAt != nil && c.WithdrawnAt.After(*c.ExpiresAt) {
			return Fail("consent_time_invalid", "同意 %s 的撤回时间晚于到期时间", c.ConsentID)
		}
	}
	_ = purpose
	return nil
}

func (c *ReleaseCase) UpsertConsent(id string, consent ParticipantConsent) error {
	if c.State != Draft {
		return Fail("invalid_state", "只有 draft 个案可维护同意记录")
	}
	if id == "" || consent.ConsentID != id {
		return Fail("consent_id_mismatch", "路径 consent_id 与请求记录不一致")
	}
	if consent.WithdrawnAt != nil {
		return Fail("consent_withdrawal_requires_operation", "请使用撤回操作登记撤回状态")
	}
	for i := range c.Consents {
		if c.Consents[i].ConsentID != id {
			continue
		}
		if c.Consents[i].WithdrawnAt != nil {
			return Fail("consent_withdrawn_conflict", "已撤回同意记录不能替换")
		}
		next := append([]ParticipantConsent(nil), c.Consents...)
		next[i] = consent
		if err := validateConsentRecord(next, c.IntendedUse); err != nil {
			return err
		}
		c.Consents = next
		return nil
	}
	next := append(append([]ParticipantConsent(nil), c.Consents...), consent)
	if err := validateConsentRecord(next, c.IntendedUse); err != nil {
		return err
	}
	c.Consents = next
	return nil
}

func (c *ReleaseCase) WithdrawConsent(id string, at time.Time) error {
	if c.State != Draft {
		return Fail("invalid_state", "只有 draft 个案可维护同意记录")
	}
	if at.IsZero() {
		return Fail("withdrawal_time_invalid", "撤回时间不能为空")
	}
	for i := range c.Consents {
		if c.Consents[i].ConsentID != id {
			continue
		}
		if c.Consents[i].WithdrawnAt != nil {
			return Fail("consent_withdrawn_conflict", "同意记录已经撤回")
		}
		if c.Consents[i].ExpiresAt != nil && at.After(*c.Consents[i].ExpiresAt) {
			return Fail("withdrawal_time_invalid", "撤回时间不能晚于授权到期时间")
		}
		t := at.UTC()
		c.Consents[i].WithdrawnAt = &t
		return nil
	}
	return Fail("consent_not_found", "同意记录不存在")
}

func (c *ReleaseCase) DeleteConsent(id string) error {
	if c.State != Draft {
		return Fail("invalid_state", "只有 draft 个案可维护同意记录")
	}
	for i := range c.Consents {
		if c.Consents[i].ConsentID != id {
			continue
		}
		if c.Consents[i].WithdrawnAt != nil {
			return Fail("consent_withdrawn_conflict", "已撤回同意记录必须保留授权历史")
		}
		if len(c.Consents) <= 1 {
			return Fail("last_consent", "不能删除个案最后一条同意记录")
		}
		c.Consents = append(c.Consents[:i], c.Consents[i+1:]...)
		return nil
	}
	return Fail("consent_not_found", "同意记录不存在")
}
func (c *ReleaseCase) FreezeConsent() error {
	if c.State != Draft {
		return Fail("invalid_state", "只有 draft 个案可冻结同意基线")
	}
	if err := ValidateConsentSet(c.Consents, c.IntendedUse); err != nil {
		return err
	}
	c.State = ConsentFrozen
	return nil
}
