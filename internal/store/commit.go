package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"shengqiku/internal/domain"
)

func responseDigest(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
func (r *Repository) LookupIdempotency(key string) (IdempotencyRecord, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.idem[key]
	return v, ok
}
func (r *Repository) Commit(c *domain.ReleaseCase, event domain.AuditEvent, record IdempotencyRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failNext != nil {
		err := r.failNext
		r.failNext = nil
		return err
	}
	current := r.cases[c.CaseID]
	expected := uint64(1)
	if current != nil {
		expected = current.CaseVersion + 1
	}
	if event.Sequence != expected {
		return fmt.Errorf("提交事件序号错误")
	}
	if record.TokenDigest != "" {
		if _, used := r.tokens[record.TokenDigest]; used {
			return domain.Fail("token_reused", "一次性签发令牌已经核销")
		}
	}
	// Record the log offset before appending so we can roll back the event frame
	// if any subsequent cross-file persistence step (snapshot or idempotency index) fails.
	before, err := r.log.Seek(0, os.SEEK_END)
	if err != nil {
		return err
	}
	if err := appendFrame(r.log, event); err != nil {
		return err
	}
	// Capture mutable state so we can restore it on partial-commit failure.
	prevVersion := c.CaseVersion
	prevEvents := c.Events
	var prevIdemRecord IdempotencyRecord
	var hadIdem bool
	if record.Key != "" {
		prevIdemRecord, hadIdem = r.idem[record.Key]
	}
	var prevTokenCase string
	var hadToken bool
	if record.TokenDigest != "" {
		prevTokenCase, hadToken = r.tokens[record.TokenDigest]
	}
	// rollback truncates the appended event frame, restores the file cursor, and
	// reverts all in-memory mutations so the repository state is consistent with
	// the pre-commit state.
	rollback := func() {
		if truncErr := r.log.Truncate(before); truncErr == nil {
			_, _ = r.log.Seek(before, os.SEEK_SET)
			_ = r.log.Sync()
		}
		c.CaseVersion = prevVersion
		c.Events = prevEvents
		if record.Key != "" {
			if hadIdem {
				r.idem[record.Key] = prevIdemRecord
			} else {
				delete(r.idem, record.Key)
			}
		}
		if record.TokenDigest != "" {
			if hadToken {
				r.tokens[record.TokenDigest] = prevTokenCase
			} else {
				delete(r.tokens, record.TokenDigest)
			}
		}
	}
	c.CaseVersion = event.Sequence
	c.Events = append(c.Events, event)
	last := event.EventDigest
	if record.Key != "" {
		record.ResponseDigest = responseDigest(record.Response)
		r.idem[record.Key] = record
	}
	if record.TokenDigest != "" {
		r.tokens[record.TokenDigest] = c.CaseID
	}
	if err := atomicJSON(filepath.Join(r.dir, "snapshots", c.CaseID+".json"), Snapshot{Case: c, LastEventDigest: last}); err != nil {
		rollback()
		return err
	}
	if err := atomicJSON(filepath.Join(r.dir, "idempotency.json"), diskIndex{Idempotency: r.idem, Tokens: r.tokens}); err != nil {
		rollback()
		return err
	}
	clone, err := domain.Clone(c)
	if err != nil {
		// At this point the event log, snapshot, and idempotency index have all been
		// durably persisted for this commit. The only failure is cloning the in-memory
		// case object, which does not affect durability. Leave the persisted state
		// intact; the next Open will rebuild from the event log/snapshot.
		return err
	}
	r.cases[c.CaseID] = clone
	return nil
}
func (r *Repository) StoreResponse(key string, status int, response any) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.idem[key]
	if !ok {
		return nil
	}
	b, err := json.Marshal(response)
	if err != nil {
		return err
	}
	record.Status = status
	record.Response = b
	record.ResponseDigest = responseDigest(b)
	r.idem[key] = record
	return atomicJSON(filepath.Join(r.dir, "idempotency.json"), diskIndex{Idempotency: r.idem, Tokens: r.tokens})
}
func (r *Repository) InjectFailure(err error) { r.mu.Lock(); defer r.mu.Unlock(); r.failNext = err }
