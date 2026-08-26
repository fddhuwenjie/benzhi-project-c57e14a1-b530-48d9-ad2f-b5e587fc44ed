package evidence

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"shengqiku/internal/domain"
)

type ScenarioResult = domain.PolicyScenarioTrace

func matching(p domain.AccessPolicy, purpose, audience, region string, at time.Time) bool {
	return (p.Purpose == purpose || p.Purpose == "*") && (p.Audience == audience || p.Audience == "*") && (p.Region == region || p.Region == "*") && !at.Before(p.ValidFrom) && (p.ValidUntil == nil || !at.After(*p.ValidUntil))
}
func evaluate(policies []domain.AccessPolicy, purpose, audience, region string, at time.Time) (string, *domain.AccessPolicy, []string) {
	var hits []domain.AccessPolicy
	for _, p := range policies {
		if matching(p, purpose, audience, region, at) {
			hits = append(hits, p)
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Priority != hits[j].Priority {
			return hits[i].Priority > hits[j].Priority
		}
		return hits[i].PolicyID < hits[j].PolicyID
	})
	if len(hits) == 0 {
		return "deny", nil, nil
	}
	top := hits[0]
	ids := []string{top.PolicyID}
	conflict := false
	for _, p := range hits[1:] {
		if p.Priority != top.Priority {
			break
		}
		ids = append(ids, p.PolicyID)
		if p.Effect != top.Effect {
			conflict = true
		}
	}
	if conflict {
		return "conflict", &top, ids
	}
	return top.Effect, &top, nil
}
func trace(name, purpose, audience, region, expected string, policies []domain.AccessPolicy, at time.Time) domain.PolicyScenarioTrace {
	effect, hit, conflicts := evaluate(policies, purpose, audience, region, at)
	r := domain.PolicyScenarioTrace{Name: name, Purpose: purpose, Audience: audience, Region: region, EvaluatedAt: at.UTC(), Effect: effect, Passed: effect == expected, ConflictIDs: conflicts}
	if hit == nil {
		r.Reason = "没有规则命中，按默认规则拒绝"
	} else {
		r.PolicyID = hit.PolicyID
		r.Priority = hit.Priority
		r.Reason = "命中最高优先级访问规则"
	}
	if len(conflicts) > 0 {
		r.Reason = "同优先级规则产生相反效果"
		r.Passed = false
	}
	return r
}
func ValidatePolicies(c *domain.ReleaseCase, policies []domain.AccessPolicy, embargo *time.Time, now time.Time) ([]ScenarioResult, error) {
	if len(policies) == 0 {
		return nil, domain.Fail("policy_missing", "至少需要一条访问规则")
	}
	ids := map[string]bool{}
	for _, p := range policies {
		if p.PolicyID == "" || p.Purpose == "" || p.Audience == "" || p.Region == "" || p.CitationMode == "" {
			return nil, domain.Fail("policy_incomplete", "访问规则字段不完整")
		}
		if ids[p.PolicyID] {
			return nil, domain.Fail("policy_duplicate", "访问规则标识重复")
		}
		ids[p.PolicyID] = true
		if p.Effect != "allow" && p.Effect != "deny" {
			return nil, domain.Fail("policy_effect_invalid", "effect 必须为 allow 或 deny")
		}
		if p.ValidUntil != nil && p.ValidUntil.Before(p.ValidFrom) {
			return nil, domain.Fail("policy_time_invalid", "访问规则期限无效")
		}
	}
	if embargo != nil && embargo.Before(now) {
		return nil, domain.Fail("embargo_invalid", "禁运截止时间早于当前时间")
	}
	var results []ScenarioResult
	allowAt := now
	if embargo != nil && now.Before(*embargo) {
		allowAt = *embargo
	}
	for _, consent := range c.Consents {
		regions := consent.GeographicLimits
		if len(regions) == 0 {
			regions = []string{"*"}
		}
		for _, aud := range consent.AllowedAudiences {
			for _, region := range regions {
				results = append(results, trace("同意允许/"+consent.ParticipantCode+"/"+aud+"/"+region, c.IntendedUse, aud, region, "allow", policies, allowAt))
			}
			if len(consent.GeographicLimits) > 0 && !containsString(consent.GeographicLimits, "*") {
				results = append(results, trace("同意地域外拒绝/"+consent.ParticipantCode+"/"+aud, c.IntendedUse, aud, "outside-consent-region", "deny", policies, allowAt))
			}
		}
		for _, forbidden := range consent.ProhibitedPurposes {
			audiences := []string{"public"}
			for _, p := range policies {
				if p.Audience != "*" && !containsString(audiences, p.Audience) {
					audiences = append(audiences, p.Audience)
				}
			}
			for _, aud := range audiences {
				results = append(results, trace("同意禁止/"+consent.ParticipantCode+"/"+forbidden+"/"+aud, forbidden, aud, "*", "deny", policies, now))
			}
		}
		for _, p := range policies {
			if p.Effect != "allow" || (p.Purpose != c.IntendedUse && p.Purpose != "*") {
				continue
			}
			if p.Audience != "*" && !containsString(consent.AllowedAudiences, p.Audience) {
				results = append(results, domain.PolicyScenarioTrace{Name: "未授权用户类别/" + consent.ParticipantCode + "/" + p.PolicyID, Purpose: p.Purpose, Audience: p.Audience, Region: p.Region, EvaluatedAt: allowAt.UTC(), PolicyID: p.PolicyID, Priority: p.Priority, Effect: p.Effect, Reason: "允许规则超出参与者同意用户类别", Passed: false})
			}
			if p.Region != "*" && len(consent.GeographicLimits) > 0 && !containsString(consent.GeographicLimits, "*") && !containsString(consent.GeographicLimits, p.Region) {
				results = append(results, domain.PolicyScenarioTrace{Name: "未授权地域/" + consent.ParticipantCode + "/" + p.PolicyID, Purpose: p.Purpose, Audience: p.Audience, Region: p.Region, EvaluatedAt: allowAt.UTC(), PolicyID: p.PolicyID, Priority: p.Priority, Effect: p.Effect, Reason: "允许规则超出参与者同意地域", Passed: false})
			}
		}
	}
	for _, consent := range c.Consents {
		if consent.ExpiresAt != nil {
			for _, p := range policies {
				if p.Effect == "allow" && (p.Purpose == c.IntendedUse || p.Purpose == "*") && (p.ValidUntil == nil || p.ValidUntil.After(*consent.ExpiresAt)) {
					results = append(results, domain.PolicyScenarioTrace{Name: "授权期限边界/" + consent.ParticipantCode + "/" + p.PolicyID, Purpose: c.IntendedUse, Audience: p.Audience, Region: p.Region, EvaluatedAt: consent.ExpiresAt.UTC(), PolicyID: p.PolicyID, Priority: p.Priority, Effect: p.Effect, Reason: "允许规则超过参与者授权期限", Passed: false})
				}
			}
		}
	}
	results = append(results, trace("未知用途默认拒绝", "unknown-purpose", "unknown-audience", "unknown-region", "deny", policies, now))
	if embargo != nil && now.Before(*embargo) {
		for _, p := range policies {
			if p.Effect == "allow" && !p.ValidFrom.Before(*embargo) {
				continue
			}
			if p.Effect == "allow" {
				results = append(results, domain.PolicyScenarioTrace{Name: "禁运期提前允许/" + p.PolicyID, Purpose: p.Purpose, Audience: p.Audience, Region: p.Region, EvaluatedAt: now.UTC(), PolicyID: p.PolicyID, Priority: p.Priority, Effect: p.Effect, Reason: "允许规则在禁运截止前生效", Passed: false})
			}
		}
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Name < results[j].Name })
	fail := []ScenarioResult{}
	for _, r := range results {
		if !r.Passed {
			fail = append(fail, r)
		}
	}
	if len(fail) > 0 {
		return results, domain.FailDetails("policy_scenarios_failed", fmt.Sprintf("访问策略存在 %d 个失败场景", len(fail)), fail)
	}
	return results, nil
}
func containsString(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}
func PolicyReportDigest(results []ScenarioResult) (string, error) {
	b, err := json.Marshal(results)
	if err != nil {
		return "", err
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:]), nil
}
func ExplainResults(results []ScenarioResult) []string {
	out := make([]string, 0, len(results))
	for _, r := range results {
		out = append(out, fmt.Sprintf("%s:%s", r.Name, r.Effect))
	}
	return out
}
