package evidence

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"shengqiku/internal/domain"
)

type AssetIssue struct {
	AssetID     string `json:"asset_id"`
	SpeakerCode string `json:"speaker_code,omitempty"`
	Code        string `json:"code"`
	Message     string `json:"message"`
}

type RegistrationReport struct {
	Issues []AssetIssue `json:"issues"`
}

func ValidateRegistration(c *domain.ReleaseCase, assets []domain.RecordingAsset) ([]domain.RecordingAsset, RegistrationReport) {
	report := RegistrationReport{}
	if len(assets) == 0 {
		report.Issues = append(report.Issues, AssetIssue{Code: "asset_missing", Message: "至少需要一份录音"})
		return nil, report
	}
	consentsBySpeaker := map[string][]domain.ParticipantConsent{}
	consentByID := map[string]domain.ParticipantConsent{}
	for _, x := range c.Consents {
		consentsBySpeaker[x.ParticipantCode] = append(consentsBySpeaker[x.ParticipantCode], x)
		consentByID[x.ConsentID] = x
	}
	ids, digests, names := map[string]bool{}, map[string]bool{}, map[string]bool{}
	out := append([]domain.RecordingAsset(nil), assets...)
	for i := range out {
		a := &out[i]
		a.AuthorizationMap = map[string]string{}
		add := func(code, msg, speaker string) {
			report.Issues = append(report.Issues, AssetIssue{AssetID: a.AssetID, SpeakerCode: speaker, Code: code, Message: msg})
		}
		if strings.TrimSpace(a.AssetID) == "" || strings.TrimSpace(a.ManifestName) == "" || strings.TrimSpace(a.ContentDigest) == "" || a.DurationMS <= 0 || len(a.SpeakerCodes) == 0 || len(a.ConsentIDs) == 0 {
			add("manifest_incomplete", "录音清单字段不完整", "")
		}
		if ids[a.AssetID] || digests[a.ContentDigest] {
			add("asset_duplicate", "录音标识或内容摘要重复", "")
		}
		ids[a.AssetID] = true
		digests[a.ContentDigest] = true
		if names[a.ManifestName] {
			add("manifest_name_duplicate", "批次内 manifest_name 重复", "")
		}
		names[a.ManifestName] = true
		captured, err := time.Parse("2006-01-02", a.CapturedOn)
		if err != nil {
			add("captured_on_invalid", "captured_on 必须为 YYYY-MM-DD", "")
		}
		for _, seg := range a.SensitiveSegments {
			if seg.StartMS < 0 || seg.EndMS <= seg.StartMS || seg.EndMS > a.DurationMS {
				add("sensitive_segment_out_of_bounds", fmt.Sprintf("敏感片段 %d-%d 越界", seg.StartMS, seg.EndMS), "")
			}
		}
		used := map[string]bool{}
		for _, speaker := range a.SpeakerCodes {
			matches := consentsBySpeaker[speaker]
			if len(matches) == 0 {
				add("speaker_unknown", "说话人没有同意记录", speaker)
				continue
			}
			if len(matches) > 1 {
				add("speaker_consent_ambiguous", "说话人对应多条同意记录", speaker)
				continue
			}
			x := matches[0]
			found := false
			for _, cid := range a.ConsentIDs {
				if cid == x.ConsentID {
					found = true
				}
			}
			if !found {
				add("speaker_consent_gap", "说话人未引用其本人同意记录", speaker)
				continue
			}
			if err == nil && x.ExpiresAt != nil && captured.After(*x.ExpiresAt) {
				add("consent_expired_on_capture", "采集日期晚于授权到期时间", speaker)
				continue
			}
			if err == nil && x.WithdrawnAt != nil && !captured.Before(*x.WithdrawnAt) {
				add("consent_withdrawn_on_capture", "采集日期不早于撤回时间", speaker)
				continue
			}
			a.AuthorizationMap[speaker] = x.ConsentID
			used[x.ConsentID] = true
		}
		for _, cid := range a.ConsentIDs {
			if _, ok := consentByID[cid]; !ok {
				add("consent_unknown", "录音引用未知同意记录", "")
			} else if !used[cid] {
				add("unrelated_consent", "录音引用了与说话人无关的同意记录", "")
			}
		}
	}
	sort.Slice(report.Issues, func(i, j int) bool {
		a, b := report.Issues[i], report.Issues[j]
		if a.AssetID != b.AssetID {
			return a.AssetID < b.AssetID
		}
		if a.SpeakerCode != b.SpeakerCode {
			return a.SpeakerCode < b.SpeakerCode
		}
		return a.Code < b.Code
	})
	return out, report
}
