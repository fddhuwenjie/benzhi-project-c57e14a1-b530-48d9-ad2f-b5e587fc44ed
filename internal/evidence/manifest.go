package evidence

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"

	"shengqiku/internal/domain"
)

type CandidateManifest struct {
	CaseID     string   `json:"case_id"`
	Version    uint64   `json:"version"`
	Assets     []string `json:"assets"`
	Policies   []string `json:"policies"`
	Redactions []string `json:"redactions"`
}

func Candidate(c *domain.ReleaseCase, policies []domain.AccessPolicy, redactions []domain.RedactionDecision) (CandidateManifest, string, error) {
	return CandidateWithReport(c, policies, redactions, c.PolicyReportDigest)
}
func CandidateWithReport(c *domain.ReleaseCase, policies []domain.AccessPolicy, redactions []domain.RedactionDecision, reportDigest string) (CandidateManifest, string, error) {
	m := CandidateManifest{CaseID: c.CaseID, Version: c.CaseVersion + 1}
	for _, a := range c.Assets {
		m.Assets = append(m.Assets, a.AssetID+":"+a.ContentDigest)
	}
	for _, p := range policies {
		m.Policies = append(m.Policies, p.PolicyID)
	}
	orderedPolicies := append([]domain.AccessPolicy(nil), policies...)
	sort.Slice(orderedPolicies, func(i, j int) bool { return orderedPolicies[i].PolicyID < orderedPolicies[j].PolicyID })
	policyJSON, err := json.Marshal(orderedPolicies)
	if err != nil {
		return m, "", err
	}
	policySum := sha256.Sum256(policyJSON)
	m.Policies = append(m.Policies, "rules:"+hex.EncodeToString(policySum[:]))
	for _, d := range redactions {
		m.Redactions = append(m.Redactions, d.DecisionID)
	}
	if reportDigest != "" {
		m.Policies = append(m.Policies, "report:"+reportDigest)
	}
	sort.Strings(m.Assets)
	sort.Strings(m.Policies)
	sort.Strings(m.Redactions)
	b, err := json.Marshal(m)
	if err != nil {
		return m, "", err
	}
	s := sha256.Sum256(b)
	return m, hex.EncodeToString(s[:]), nil
}
