package application

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"shengqiku/internal/domain"
	"shengqiku/internal/store"
)

func (s *Service) Create(meta Meta, in CreateCase) (out CaseView, err error) {
	if in.CaseID == "" {
		// Auto-assign under a shared coordinator key so concurrent auto
		// allocations cannot race on the same candidate identifier.
		s.coord.do(autoIDKey, func() {
			in.CaseID = s.nextAutoID(meta.IdempotencyKey)
			out, err = s.createNow(meta, in)
		})
		return
	}
	s.coord.do(in.CaseID, func() { out, err = s.createNow(meta, in) })
	return
}
func (s *Service) createNow(meta Meta, in CreateCase) (CaseView, error) {
	if meta.IdempotencyKey == "" {
		return CaseView{}, domain.Fail("idempotency_required", "缺少 Idempotency-Key")
	}
	if meta.ActorID == "" {
		meta.ActorID = in.CuratorID
	}
	if meta.ActorID == "" {
		return CaseView{}, domain.Fail("actor_required", "缺少操作者身份")
	}
	fp, err := fingerprint("case_created", in.CaseID, 0, in)
	if err != nil {
		return CaseView{}, err
	}
	if old, ok := s.repo.LookupIdempotency(meta.IdempotencyKey); ok {
		if old.Fingerprint != fp {
			return CaseView{}, domain.Fail("idempotency_mismatch", "相同幂等键载荷不一致")
		}
		var v CaseView
		if json.Unmarshal(old.Response, &v) == nil {
			return v, nil
		}
	}
	if _, err = s.repo.Get(in.CaseID); err == nil {
		return CaseView{}, domain.Fail("case_exists", "发布个案标识已存在")
	}
	c, err := domain.NewCase(in.CaseID, in.LanguageCode, in.CommunityName, in.IntendedUse, in.CuratorID, in.Consents, s.clock())
	if err != nil {
		return CaseView{}, err
	}
	payload, err := domain.Payload(in, c)
	if err != nil {
		return CaseView{}, err
	}
	event, err := domain.NewEvent(c.CaseID, 1, "case_created", meta.ActorID, s.clock(), payload, "")
	if err != nil {
		return CaseView{}, err
	}
	predicted, _ := domain.Clone(c)
	predicted.CaseVersion = 1
	predicted.Events = []domain.AuditEvent{event}
	view := viewOf(predicted)
	response, _ := json.Marshal(view)
	record := store.IdempotencyRecord{Key: meta.IdempotencyKey, CaseID: c.CaseID, Fingerprint: fp, Status: 201, Response: response}
	if err = s.repo.Commit(c, event, record); err != nil {
		return CaseView{}, err
	}
	return view, nil
}

// nextAutoID returns the next free auto-generated case identifier.
// It advances past existing explicit/auto identifiers so allocations
// never collide with already-committed cases. When an Idempotency-Key
// maps to a previously completed auto-assigned create, the original
// identifier is reused so the replayed request stays idempotent.
func (s *Service) nextAutoID(idempotencyKey string) string {
	if idempotencyKey != "" {
		if old, ok := s.repo.LookupIdempotency(idempotencyKey); ok {
			return old.CaseID
		}
	}
	for {
		n := s.ids.Add(1)
		candidate := fmt.Sprintf("case-%d", n)
		if _, err := s.repo.Get(candidate); err != nil {
			return candidate
		}
	}
}

// seedAutoID derives the next auto counter from existing case IDs so a
// restart does not reset it to zero and collide with committed cases.
func seedAutoID(ids []string) uint64 {
	var max uint64
	for _, id := range ids {
		n, ok := parseAutoCaseNum(id)
		if !ok {
			continue
		}
		if n > max {
			max = n
		}
	}
	return max
}

func parseAutoCaseNum(id string) (uint64, bool) {
	const prefix = "case-"
	if !strings.HasPrefix(id, prefix) {
		return 0, false
	}
	n, err := strconv.ParseUint(strings.TrimPrefix(id, prefix), 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

const autoIDKey = "\x00auto-case-id"
