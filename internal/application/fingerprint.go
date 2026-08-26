package application

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

func fingerprint(operation, caseID string, version uint64, input any) (string, error) {
	b, err := json.Marshal(struct {
		Operation string `json:"operation"`
		CaseID    string `json:"case_id"`
		Version   uint64 `json:"version"`
		Input     any    `json:"input"`
	}{operation, caseID, version, input})
	if err != nil {
		return "", err
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:]), nil
}
