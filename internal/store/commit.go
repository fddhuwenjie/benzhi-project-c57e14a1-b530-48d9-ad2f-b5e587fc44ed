package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"

	"shengqiku/internal/domain"
)

func responseDigest(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// canonicalResponseDigest 对响应做规范序列化后再取摘要，
// 使得同一语义内容的响应在紧凑或缩进格式下都产生相同的摘要，
// 从而能在持久化（MarshalIndent 重新格式化 json.RawMessage）往返后仍然校验通过。
func canonicalResponseDigest(b []byte) string {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return responseDigest(b)
	}
	canonical, err := json.Marshal(v)
	if err != nil {
		return responseDigest(b)
	}
	return responseDigest(canonical)
}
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
	if err := appendFrame(r.log, event); err != nil {
		return err
	}
	c.CaseVersion = event.Sequence
	c.Events = append(c.Events, event)
	last := event.EventDigest
	if record.Key != "" {
		record.ResponseDigest = canonicalResponseDigest(record.Response)
		r.idem[record.Key] = record
	}
	if record.TokenDigest != "" {
		r.tokens[record.TokenDigest] = c.CaseID
	}
	if err := atomicJSON(filepath.Join(r.dir, "snapshots", c.CaseID+".json"), Snapshot{Case: c, LastEventDigest: last}); err != nil {
		return err
	}
	if err := atomicJSON(filepath.Join(r.dir, "idempotency.json"), diskIndex{Idempotency: r.idem, Tokens: r.tokens}); err != nil {
		return err
	}
	clone, err := domain.Clone(c)
	if err != nil {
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
	record.ResponseDigest = canonicalResponseDigest(b)
	r.idem[key] = record
	return atomicJSON(filepath.Join(r.dir, "idempotency.json"), diskIndex{Idempotency: r.idem, Tokens: r.tokens})
}
func (r *Repository) InjectFailure(err error) { r.mu.Lock(); defer r.mu.Unlock(); r.failNext = err }
