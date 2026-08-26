package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

type AuditEvent struct {
	EventID        string          `json:"event_id"`
	CaseID         string          `json:"case_id"`
	Sequence       uint64          `json:"sequence"`
	EventType      string          `json:"event_type"`
	ActorID        string          `json:"actor_id"`
	OccurredAt     time.Time       `json:"occurred_at"`
	Payload        json.RawMessage `json:"payload"`
	PreviousDigest string          `json:"previous_digest"`
	EventDigest    string          `json:"event_digest"`
}

func NewEvent(caseID string, seq uint64, kind, actor string, at time.Time, payload any, previous string) (AuditEvent, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return AuditEvent{}, err
	}
	e := AuditEvent{EventID: fmt.Sprintf("%s-%06d", caseID, seq), CaseID: caseID, Sequence: seq, EventType: kind, ActorID: actor, OccurredAt: at.UTC(), Payload: b, PreviousDigest: previous}
	e.EventDigest = e.CalculateDigest()
	return e, nil
}
func (e AuditEvent) CalculateDigest() string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%d\x00%s\x00%s\x00%s\x00", e.CaseID, e.Sequence, e.EventType, e.ActorID, e.OccurredAt.UTC().Format(time.RFC3339Nano))
	h.Write(e.Payload)
	h.Write([]byte(e.PreviousDigest))
	return hex.EncodeToString(h.Sum(nil))
}
