package domain

import (
	"encoding/json"
	"fmt"
	"time"
)

func VerifyEventChain(events []AuditEvent) error {
	prev := ""
	for i, e := range events {
		if e.Sequence != uint64(i+1) {
			return fmt.Errorf("事件序号不连续")
		}
		if e.PreviousDigest != prev {
			return fmt.Errorf("事件前序摘要不匹配")
		}
		if e.CalculateDigest() != e.EventDigest {
			return fmt.Errorf("事件摘要校验失败")
		}
		prev = e.EventDigest
	}
	return nil
}

func Rebuild(events []AuditEvent) (*ReleaseCase, error) {
	if len(events) == 0 {
		return nil, fmt.Errorf("不能从空事件序列重建个案")
	}
	if err := VerifyEventChain(events); err != nil {
		return nil, err
	}
	var current *ReleaseCase
	for i, event := range events {
		var payload MutationPayload
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return nil, fmt.Errorf("事件 %d 的重放载荷无效：%w", event.Sequence, err)
		}
		state := payload.Result
		created, err := time.Parse(time.RFC3339Nano, state.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("事件 %d 的创建时间无效", event.Sequence)
		}
		var embargo *time.Time
		if state.EmbargoUntil != "" {
			parsed, parseErr := time.Parse(time.RFC3339Nano, state.EmbargoUntil)
			if parseErr != nil {
				return nil, fmt.Errorf("事件 %d 的禁运时间无效", event.Sequence)
			}
			embargo = &parsed
		}
		current = &ReleaseCase{CaseID: state.CaseID, LanguageCode: state.LanguageCode, CommunityName: state.CommunityName, IntendedUse: state.IntendedUse, State: state.State, CaseVersion: event.Sequence, CuratorID: state.CuratorID, EthicsReviewerID: state.EthicsReviewerID, CustodianID: state.CustodianID, CreatedAt: created, ArchiveDigest: state.ArchiveDigest, Consents: state.Consents, Assets: state.Assets, ReviewDecision: state.ReviewDecision, ReviewConditions: state.ReviewConditions, Redactions: state.Redactions, Policies: state.Policies, EmbargoUntil: embargo, CandidateDigest: state.CandidateDigest, PolicyReportDigest: state.PolicyReportDigest, PolicyReport: state.PolicyReport, IssuanceRounds: state.IssuanceRounds, ReleaseTokenDigest: state.ReleaseTokenDigest, Events: append([]AuditEvent(nil), events[:i+1]...)}
	}
	return current, nil
}
func Clone(c *ReleaseCase) (*ReleaseCase, error) {
	b, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	var out ReleaseCase
	err = json.Unmarshal(b, &out)
	return &out, err
}
