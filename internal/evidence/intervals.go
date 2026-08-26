package evidence

import (
	"fmt"
	"sort"

	"shengqiku/internal/domain"
)

type RedactionIssue struct {
	AssetID    string `json:"asset_id"`
	DecisionID string `json:"decision_id,omitempty"`
	Code       string `json:"code"`
	StartMS    int64  `json:"start_ms"`
	EndMS      int64  `json:"end_ms"`
	Marker     string `json:"marker,omitempty"`
	Message    string `json:"message"`
}
type RedactionReport struct {
	Normalized []domain.RedactionDecision `json:"normalized_decisions"`
	Issues     []RedactionIssue           `json:"issues"`
}

func DiagnoseRedactions(c *domain.ReleaseCase, decisions []domain.RedactionDecision) RedactionReport {
	r := RedactionReport{}
	seen := map[string]bool{}
	valid := map[string][]domain.RedactionDecision{}
	for _, d := range decisions {
		issue := func(code, msg string) {
			r.Issues = append(r.Issues, RedactionIssue{AssetID: d.AssetID, DecisionID: d.DecisionID, Code: code, StartMS: d.StartMS, EndMS: d.EndMS, Message: msg})
		}
		a := c.FindAsset(d.AssetID)
		if d.DecisionID == "" || d.DecidedBy == "" || d.ReasonCode == "" {
			issue("redaction_incomplete", "脱敏决定字段不完整")
		}
		if seen[d.DecisionID] {
			issue("redaction_duplicate", "脱敏决定标识重复")
		}
		seen[d.DecisionID] = true
		if a == nil {
			issue("asset_unknown", "脱敏决定引用未知录音")
			continue
		}
		if d.EndMS == d.StartMS {
			issue("interval_zero_length", "脱敏区间不能为零长度")
			continue
		}
		if d.StartMS < 0 || d.EndMS < d.StartMS || d.EndMS > a.DurationMS {
			issue("interval_out_of_bounds", "脱敏区间越界")
			continue
		}
		if d.Action != "mute" && d.Action != "voice_shift" && d.Action != "replace_label" && d.Action != "restrict_asset" {
			issue("redaction_action_invalid", "不支持的脱敏动作")
			continue
		}
		valid[d.AssetID] = append(valid[d.AssetID], d)
	}
	for _, a := range c.Assets {
		list := valid[a.AssetID]
		sort.Slice(list, func(i, j int) bool {
			if list[i].StartMS != list[j].StartMS {
				return list[i].StartMS < list[j].StartMS
			}
			if list[i].EndMS != list[j].EndMS {
				return list[i].EndMS < list[j].EndMS
			}
			return list[i].DecisionID < list[j].DecisionID
		})
		for i := 0; i < len(list); i++ {
			for j := i + 1; j < len(list) && list[j].StartMS < list[i].EndMS; j++ {
				if list[i].Action != list[j].Action {
					r.Issues = append(r.Issues, RedactionIssue{AssetID: a.AssetID, DecisionID: list[j].DecisionID, Code: "redaction_overlap", StartMS: max64(list[i].StartMS, list[j].StartMS), EndMS: min64(list[i].EndMS, list[j].EndMS), Message: "异动作脱敏区间重叠"})
				}
			}
		}
		merged := []domain.RedactionDecision{}
		for _, d := range list {
			n := len(merged)
			if n > 0 && merged[n-1].Action == d.Action && d.StartMS <= merged[n-1].EndMS {
				if d.EndMS > merged[n-1].EndMS {
					merged[n-1].EndMS = d.EndMS
				}
				continue
			}
			merged = append(merged, d)
		}
		r.Normalized = append(r.Normalized, merged...)
		for _, s := range a.SensitiveSegments {
			cursor := s.StartMS
			for _, d := range merged {
				if d.EndMS <= cursor || d.StartMS >= s.EndMS {
					continue
				}
				if d.StartMS > cursor {
					r.Issues = append(r.Issues, RedactionIssue{AssetID: a.AssetID, Code: "sensitive_uncovered", StartMS: cursor, EndMS: min64(d.StartMS, s.EndMS), Marker: s.Marker, Message: "敏感片段存在未覆盖区间"})
				}
				if d.EndMS > cursor {
					cursor = d.EndMS
				}
				if cursor >= s.EndMS {
					break
				}
			}
			if cursor < s.EndMS {
				r.Issues = append(r.Issues, RedactionIssue{AssetID: a.AssetID, Code: "sensitive_uncovered", StartMS: cursor, EndMS: s.EndMS, Marker: s.Marker, Message: "敏感片段存在未覆盖区间"})
			}
		}
	}
	sort.Slice(r.Normalized, func(i, j int) bool {
		a, b := r.Normalized[i], r.Normalized[j]
		if a.AssetID != b.AssetID {
			return a.AssetID < b.AssetID
		}
		if a.StartMS != b.StartMS {
			return a.StartMS < b.StartMS
		}
		if a.EndMS != b.EndMS {
			return a.EndMS < b.EndMS
		}
		return a.DecisionID < b.DecisionID
	})
	sort.Slice(r.Issues, func(i, j int) bool {
		a, b := r.Issues[i], r.Issues[j]
		if a.AssetID != b.AssetID {
			return a.AssetID < b.AssetID
		}
		if a.StartMS != b.StartMS {
			return a.StartMS < b.StartMS
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.DecisionID < b.DecisionID
	})
	return r
}
func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
func ValidateRedactions(c *domain.ReleaseCase, decisions []domain.RedactionDecision) error {
	r := DiagnoseRedactions(c, decisions)
	if len(r.Issues) > 0 {
		return domain.FailDetails("redaction_diagnostics_failed", fmt.Sprintf("脱敏覆盖存在 %d 项问题", len(r.Issues)), r)
	}
	return nil
}
