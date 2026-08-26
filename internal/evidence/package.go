package evidence

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"sort"
	"time"

	"shengqiku/internal/domain"
)

const MaxPackageSize = 8 << 20

type ComponentCheck struct {
	Name   string `json:"name"`
	Count  int    `json:"count"`
	Digest string `json:"digest"`
	OK     bool   `json:"ok"`
}
type PackageReport struct {
	OK               bool             `json:"ok"`
	ArchiveDigest    string           `json:"archive_digest"`
	Components       []ComponentCheck `json:"components"`
	FailedComponents []string         `json:"failed_components,omitempty"`
}

func canonicalDigest(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:]), nil
}

type EvidencePackage struct {
	Format             string                       `json:"format"`
	CaseID             string                       `json:"case_id"`
	LanguageCode       string                       `json:"language_code"`
	CommunityName      string                       `json:"community_name"`
	IntendedUse        string                       `json:"intended_use"`
	GeneratedAt        time.Time                    `json:"generated_at"`
	Consents           []domain.ParticipantConsent  `json:"consents"`
	Assets             []domain.RecordingAsset      `json:"assets"`
	Redactions         []domain.RedactionDecision   `json:"redactions"`
	Policies           []domain.AccessPolicy        `json:"policies"`
	PolicyReportDigest string                       `json:"policy_report_digest"`
	PolicyReport       []domain.PolicyScenarioTrace `json:"policy_report"`
	Events             []domain.AuditEvent          `json:"events"`
}

func BuildPackage(c *domain.ReleaseCase, at time.Time) ([]byte, string, error) {
	p := EvidencePackage{Format: "shengqiku-evidence-v1", CaseID: c.CaseID, LanguageCode: c.LanguageCode, CommunityName: c.CommunityName, IntendedUse: c.IntendedUse, GeneratedAt: at.UTC(), Consents: append([]domain.ParticipantConsent(nil), c.Consents...), Assets: append([]domain.RecordingAsset(nil), c.Assets...), Redactions: append([]domain.RedactionDecision(nil), c.Redactions...), Policies: append([]domain.AccessPolicy(nil), c.Policies...), PolicyReportDigest: c.PolicyReportDigest, PolicyReport: append([]domain.PolicyScenarioTrace(nil), c.PolicyReport...), Events: append([]domain.AuditEvent(nil), c.Events...)}
	normalizePackageTimes(&p)
	sort.Slice(p.Consents, func(i, j int) bool { return p.Consents[i].ConsentID < p.Consents[j].ConsentID })
	sort.Slice(p.Assets, func(i, j int) bool { return p.Assets[i].AssetID < p.Assets[j].AssetID })
	sort.Slice(p.Redactions, func(i, j int) bool { return p.Redactions[i].DecisionID < p.Redactions[j].DecisionID })
	sort.Slice(p.Policies, func(i, j int) bool { return p.Policies[i].PolicyID < p.Policies[j].PolicyID })
	b, err := json.Marshal(p)
	if err != nil {
		return nil, "", err
	}
	s := sha256.Sum256(b)
	return b, hex.EncodeToString(s[:]), nil
}
func normalizePackageTimes(p *EvidencePackage) {
	for i := range p.Consents {
		if p.Consents[i].ExpiresAt != nil {
			t := p.Consents[i].ExpiresAt.UTC()
			p.Consents[i].ExpiresAt = &t
		}
		if p.Consents[i].WithdrawnAt != nil {
			t := p.Consents[i].WithdrawnAt.UTC()
			p.Consents[i].WithdrawnAt = &t
		}
	}
	for i := range p.Assets {
		p.Assets[i].RegisteredAt = p.Assets[i].RegisteredAt.UTC()
	}
	for i := range p.Redactions {
		if p.Redactions[i].VerifiedAt != nil {
			t := p.Redactions[i].VerifiedAt.UTC()
			p.Redactions[i].VerifiedAt = &t
		}
	}
	for i := range p.Policies {
		p.Policies[i].ValidFrom = p.Policies[i].ValidFrom.UTC()
		if p.Policies[i].ValidUntil != nil {
			t := p.Policies[i].ValidUntil.UTC()
			p.Policies[i].ValidUntil = &t
		}
	}
	for i := range p.PolicyReport {
		p.PolicyReport[i].EvaluatedAt = p.PolicyReport[i].EvaluatedAt.UTC()
	}
}
func VerifyPackage(data []byte, want string) error {
	_, err := VerifyPackageAgainst(data, want, nil)
	return err
}
func VerifyPackageAgainst(data []byte, want string, current *domain.ReleaseCase) (PackageReport, error) {
	report := PackageReport{ArchiveDigest: want}
	if len(data) > MaxPackageSize {
		return report, domain.Fail("package_too_large", "证据包超过允许大小")
	}
	var p EvidencePackage
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return report, domain.Fail("package_invalid", "证据包无法解析")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return report, domain.Fail("package_invalid", "证据包包含多余 JSON 内容")
	}
	if p.Format != "shengqiku-evidence-v1" {
		return report, domain.Fail("package_format", "证据包格式不受支持")
	}
	if err := domain.VerifyEventChain(p.Events); err != nil {
		return report, domain.Fail("event_chain_invalid", "证据包事件链无效")
	}
	if p.PolicyReportDigest != "" {
		d, err := PolicyReportDigest(p.PolicyReport)
		if err != nil || d != p.PolicyReportDigest {
			return report, domain.Fail("policy_report_digest_mismatch", "证据包访问策略报告摘要无效")
		}
	}
	policySection := struct {
		Policies     []domain.AccessPolicy        `json:"policies"`
		ReportDigest string                       `json:"report_digest"`
		Report       []domain.PolicyScenarioTrace `json:"report"`
	}{p.Policies, p.PolicyReportDigest, p.PolicyReport}
	sections := []struct {
		name     string
		actual   any
		expected any
		count    int
	}{
		{"consent_constraints", p.Consents, nil, len(p.Consents)}, {"recording_manifest", p.Assets, nil, len(p.Assets)}, {"redaction_mapping", p.Redactions, nil, len(p.Redactions)}, {"access_policies", policySection, nil, len(p.Policies)}, {"audit_events", p.Events, nil, len(p.Events)}}
	if current != nil {
		expected, _ := domain.Clone(current)
		expectedPackage := EvidencePackage{Consents: expected.Consents, Assets: expected.Assets, Redactions: expected.Redactions, Policies: expected.Policies, PolicyReportDigest: expected.PolicyReportDigest, PolicyReport: expected.PolicyReport}
		normalizePackageTimes(&expectedPackage)
		expected.Consents = expectedPackage.Consents
		expected.Assets = expectedPackage.Assets
		expected.Redactions = expectedPackage.Redactions
		expected.Policies = expectedPackage.Policies
		expected.PolicyReport = expectedPackage.PolicyReport
		sort.Slice(expected.Consents, func(i, j int) bool { return expected.Consents[i].ConsentID < expected.Consents[j].ConsentID })
		sort.Slice(expected.Assets, func(i, j int) bool { return expected.Assets[i].AssetID < expected.Assets[j].AssetID })
		sort.Slice(expected.Redactions, func(i, j int) bool { return expected.Redactions[i].DecisionID < expected.Redactions[j].DecisionID })
		sort.Slice(expected.Policies, func(i, j int) bool { return expected.Policies[i].PolicyID < expected.Policies[j].PolicyID })
		events := current.Events
		if len(events) > 0 && events[len(events)-1].EventType == "case_archived" {
			events = events[:len(events)-1]
		}
		sections[0].expected = expected.Consents
		sections[1].expected = expected.Assets
		sections[2].expected = expected.Redactions
		sections[3].expected = struct {
			Policies     []domain.AccessPolicy        `json:"policies"`
			ReportDigest string                       `json:"report_digest"`
			Report       []domain.PolicyScenarioTrace `json:"report"`
		}{expected.Policies, expected.PolicyReportDigest, expected.PolicyReport}
		sections[4].expected = events
	}
	for _, section := range sections {
		d, _ := canonicalDigest(section.actual)
		ok := true
		if section.expected != nil {
			wantSection, _ := canonicalDigest(section.expected)
			ok = d == wantSection
		}
		report.Components = append(report.Components, ComponentCheck{Name: section.name, Count: section.count, Digest: d, OK: ok})
		if !ok {
			report.FailedComponents = append(report.FailedComponents, section.name)
		}
	}
	s := sha256.Sum256(data)
	if hex.EncodeToString(s[:]) != want {
		report.FailedComponents = append(report.FailedComponents, "total")
		return report, domain.FailDetails("package_digest_mismatch", "证据包摘要复核失败", report)
	}
	if len(report.FailedComponents) > 0 {
		return report, domain.FailDetails("package_component_mismatch", "证据包分项复核失败", report)
	}
	report.OK = true
	return report, nil
}
