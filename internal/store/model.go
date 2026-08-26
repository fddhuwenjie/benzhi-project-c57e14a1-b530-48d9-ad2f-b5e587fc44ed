package store

import (
	"encoding/json"

	"shengqiku/internal/domain"
)

type IdempotencyRecord struct {
	Key            string          `json:"key"`
	CaseID         string          `json:"case_id"`
	Fingerprint    string          `json:"fingerprint"`
	Status         int             `json:"status"`
	Response       json.RawMessage `json:"response"`
	ResponseDigest string          `json:"response_digest"`
	TokenDigest    string          `json:"token_digest,omitempty"`
}
type Snapshot struct {
	Case            *domain.ReleaseCase `json:"case"`
	LastEventDigest string              `json:"last_event_digest"`
}
type diskIndex struct {
	Idempotency map[string]IdempotencyRecord `json:"idempotency"`
	Tokens      map[string]string            `json:"tokens,omitempty"`
}
