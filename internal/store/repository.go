package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"shengqiku/internal/domain"
)

type Repository struct {
	mu       sync.RWMutex
	dir      string
	log      *os.File
	cases    map[string]*domain.ReleaseCase
	idem     map[string]IdempotencyRecord
	tokens   map[string]string
	failNext error
}

func Open(dir string) (*Repository, error) {
	if err := os.MkdirAll(filepath.Join(dir, "snapshots"), 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, "events.bin"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	events, safe, err := readFrames(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	stat, _ := f.Stat()
	if stat.Size() != safe {
		if err = f.Truncate(safe); err != nil {
			f.Close()
			return nil, err
		}
		if _, err = f.Seek(safe, 0); err != nil {
			f.Close()
			return nil, err
		}
	}
	r := &Repository{dir: dir, log: f, cases: map[string]*domain.ReleaseCase{}, idem: map[string]IdempotencyRecord{}, tokens: map[string]string{}}
	if err = r.loadSnapshots(); err != nil {
		f.Close()
		return nil, err
	}
	if err = r.loadIndex(); err != nil {
		f.Close()
		return nil, err
	}
	if err = r.verifyEvents(events); err != nil {
		f.Close()
		return nil, err
	}
	return r, nil
}
func (r *Repository) loadSnapshots() error {
	matches, err := filepath.Glob(filepath.Join(r.dir, "snapshots", "*.json"))
	if err != nil {
		return err
	}
	for _, p := range matches {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var s Snapshot
		if err = json.Unmarshal(b, &s); err != nil {
			return err
		}
		if s.Case == nil {
			return errors.New("空快照")
		}
		r.cases[s.Case.CaseID] = s.Case
	}
	return nil
}
func (r *Repository) loadIndex() error {
	b, err := os.ReadFile(filepath.Join(r.dir, "idempotency.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var d diskIndex
	if err = json.Unmarshal(b, &d); err != nil {
		return err
	}
	if d.Idempotency != nil {
		r.idem = d.Idempotency
		for key, record := range r.idem {
			if len(record.Response) == 0 {
				continue
			}
			// 以持久化的 response_digest 为封条，按规范序列化校验 response 是否被篡改。
			// 使用规范摘要以容忍 MarshalIndent 的重新格式化；不一致则丢弃缓存响应，
			// 使其不会被重放，调用方将回退到基于真实状态的结果。
			if record.ResponseDigest != "" && record.ResponseDigest != canonicalResponseDigest(record.Response) {
				record.Response = nil
				r.idem[key] = record
			}
		}
	}
	if d.Tokens != nil {
		r.tokens = d.Tokens
	}
	return nil
}
func (r *Repository) verifyEvents(events []domain.AuditEvent) error {
	by := map[string][]domain.AuditEvent{}
	for _, e := range events {
		by[e.CaseID] = append(by[e.CaseID], e)
	}
	for id, list := range by {
		if err := domain.VerifyEventChain(list); err != nil {
			return err
		}
		rebuilt, err := domain.Rebuild(list)
		if err != nil {
			return err
		}
		if snapshot := r.cases[id]; snapshot != nil && snapshot.CaseVersion > uint64(len(list)) {
			return errors.New("快照版本领先于事件日志")
		}
		r.cases[id] = rebuilt
	}
	return nil
}
func (r *Repository) Close() error { r.mu.Lock(); defer r.mu.Unlock(); return r.log.Close() }
func (r *Repository) Get(id string) (*domain.ReleaseCase, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c := r.cases[id]
	if c == nil {
		return nil, domain.Fail("case_not_found", "发布个案不存在")
	}
	return domain.Clone(c)
}
func (r *Repository) AllIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.cases))
	for id := range r.cases {
		out = append(out, id)
	}
	return out
}
