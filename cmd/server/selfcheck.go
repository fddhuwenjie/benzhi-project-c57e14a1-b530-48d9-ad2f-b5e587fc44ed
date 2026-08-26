package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type selfView struct {
	CaseID          string `json:"case_id"`
	State           string `json:"state"`
	CaseVersion     uint64 `json:"case_version"`
	CandidateDigest string `json:"candidate_digest"`
	ArchiveDigest   string `json:"archive_digest"`
}

func post(ctx context.Context, client *http.Client, url, key, actor string, body any) (selfView, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return selfView{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return selfView{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	req.Header.Set("X-Actor-ID", actor)
	resp, err := client.Do(req)
	if err != nil {
		return selfView{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return selfView{}, fmt.Errorf("%s 返回 %d：%s", url, resp.StatusCode, string(raw))
	}
	var v selfView
	if err = json.Unmarshal(raw, &v); err != nil {
		return v, err
	}
	return v, nil
}
func runSelfCheck(ctx context.Context, base string) error {
	client := &http.Client{Timeout: 5 * time.Second}
	now := time.Now().UTC()
	create := map[string]any{"case_version": 0, "case_id": "self-check-case", "language_code": "x-endangered", "community_name": "自检社区", "intended_use": "linguistic-research", "curator_id": "curator-a", "consents": []any{map[string]any{"consent_id": "consent-1", "participant_code": "speaker-a", "allowed_purposes": []string{"linguistic-research"}, "prohibited_purposes": []string{"commercial"}, "allowed_audiences": []string{"researcher"}, "geographic_limits": []string{"*"}, "sensitive_markers": []string{"ritual"}, "evidence_digest": "sha256:consent-proof"}}}
	v, err := post(ctx, client, base+"/api/v1/cases", "self-01", "curator-a", create)
	if err != nil {
		return err
	}
	v, err = post(ctx, client, base+"/api/v1/cases/"+v.CaseID+"/consent/freeze", "self-02", "curator-a", map[string]any{"case_version": v.CaseVersion})
	if err != nil {
		return err
	}
	asset := map[string]any{"asset_id": "asset-1", "manifest_name": "session-001.wav", "content_digest": "sha256:audio", "duration_ms": 60000, "captured_on": "2025-03-01", "speaker_codes": []string{"speaker-a"}, "consent_ids": []string{"consent-1"}, "sensitive_segments": []any{map[string]any{"start_ms": 10000, "end_ms": 12000, "marker": "ritual"}}, "registered_at": time.Time{}}
	v, err = post(ctx, client, base+"/api/v1/cases/"+v.CaseID+"/evidence", "self-03", "curator-a", map[string]any{"case_version": v.CaseVersion, "assets": []any{asset}})
	if err != nil {
		return err
	}
	v, err = post(ctx, client, base+"/api/v1/cases/"+v.CaseID+"/review", "self-04", "reviewer-b", map[string]any{"case_version": v.CaseVersion, "decision": "approved", "conditions": []any{}})
	if err != nil {
		return err
	}
	redaction := map[string]any{"decision_id": "redact-1", "asset_id": "asset-1", "start_ms": 10000, "end_ms": 12000, "action": "mute", "reason_code": "cultural-sensitive", "decided_by": "curator-a"}
	v, err = post(ctx, client, base+"/api/v1/cases/"+v.CaseID+"/redactions/verify", "self-05", "curator-a", map[string]any{"case_version": v.CaseVersion, "decisions": []any{redaction}})
	if err != nil {
		return err
	}
	policy := map[string]any{"policy_id": "policy-allow-research", "purpose": "linguistic-research", "audience": "researcher", "region": "*", "valid_from": now.Add(-time.Hour), "citation_mode": "community-attribution", "effect": "allow", "priority": 100}
	v, err = post(ctx, client, base+"/api/v1/cases/"+v.CaseID+"/policies/validate", "self-06", "curator-a", map[string]any{"case_version": v.CaseVersion, "policies": []any{policy}})
	if err != nil {
		return err
	}
	v, err = post(ctx, client, base+"/api/v1/cases/"+v.CaseID+"/issue", "self-07", "custodian-c", map[string]any{"case_version": v.CaseVersion, "candidate_digest": v.CandidateDigest, "token": "one-time-self-check-token", "approve": true})
	if err != nil {
		return err
	}
	v, err = post(ctx, client, base+"/api/v1/cases/"+v.CaseID+"/archive", "self-08", "custodian-c", map[string]any{"case_version": v.CaseVersion})
	if err != nil {
		return err
	}
	if v.State != "archived" || v.ArchiveDigest == "" {
		return fmt.Errorf("自检未到达 archived")
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/cases/"+v.CaseID+"/integrity", nil)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("完整性查询返回 %d", resp.StatusCode)
	}
	var integrity struct {
		Integrity struct {
			OK bool `json:"ok"`
		} `json:"integrity"`
		Package struct {
			OK         bool  `json:"ok"`
			Components []any `json:"components"`
		} `json:"package"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&integrity); err != nil || !integrity.Integrity.OK || !integrity.Package.OK || len(integrity.Package.Components) != 5 {
		return fmt.Errorf("完整性分项复核未通过")
	}
	packageURL := base + "/api/v1/cases/" + v.CaseID + "/package"
	packageReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, packageURL, nil)
	packageResp, err := client.Do(packageReq)
	if err != nil {
		return err
	}
	packageResp.Body.Close()
	if packageResp.StatusCode != 200 || packageResp.Header.Get("X-Archive-Digest") != v.ArchiveDigest {
		return fmt.Errorf("证据包读取复核失败")
	}
	cacheReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, packageURL, nil)
	cacheReq.Header.Set("If-None-Match", v.ArchiveDigest)
	cacheResp, err := client.Do(cacheReq)
	if err != nil {
		return err
	}
	cacheResp.Body.Close()
	if cacheResp.StatusCode != http.StatusNotModified {
		return fmt.Errorf("证据包未变化响应失败：%d", cacheResp.StatusCode)
	}
	fmt.Printf("声契库自检通过：%s，版本 %d，封存摘要 %s\n", v.State, v.CaseVersion, v.ArchiveDigest)
	return nil
}
