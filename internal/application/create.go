package application

import (
	"encoding/json"
	"fmt"

	"shengqiku/internal/domain"
	"shengqiku/internal/store"
)

func (s *Service) Create(meta Meta, in CreateCase) (out CaseView, err error) {
	// 指纹基于客户端原始载荷计算：当省略 case_id 时，case_id 为空字符串，
	// 这样相同载荷的任意次重试都会得到稳定指纹，从而命中首次缓存的幂等记录。
	fp, ferr := fingerprint("case_created", in.CaseID, 0, in)
	// 显式 case_id 按其值协调；省略 case_id 时用幂等键协调，避免每次重试落到不同 worker。
	key := in.CaseID
	if key == "" {
		key = "idem:" + meta.IdempotencyKey
	}
	s.coord.do(key, func() { out, err = s.createNow(meta, in, fp, ferr) })
	return
}
func (s *Service) createNow(meta Meta, in CreateCase, fp string, ferr error) (CaseView, error) {
	if meta.IdempotencyKey == "" {
		return CaseView{}, domain.Fail("idempotency_required", "缺少 Idempotency-Key")
	}
	if meta.ActorID == "" {
		meta.ActorID = in.CuratorID
	}
	if meta.ActorID == "" {
		return CaseView{}, domain.Fail("actor_required", "缺少操作者身份")
	}
	if ferr != nil {
		return CaseView{}, ferr
	}
	if old, ok := s.repo.LookupIdempotency(meta.IdempotencyKey); ok {
		if old.Fingerprint != fp {
			return CaseView{}, domain.Fail("idempotency_mismatch", "相同幂等键载荷不一致")
		}
		var v CaseView
		if json.Unmarshal(old.Response, &v) == nil {
			return v, nil
		}
		// 缓存响应损坏时回退到首次分配的 CaseID，避免重复创建。
		if in.CaseID == "" && old.CaseID != "" {
			in.CaseID = old.CaseID
		}
	}
	// 省略 case_id 时复用首次分配的自动 ID，确保同键重试命中相同个案。
	if in.CaseID == "" {
		if old, ok := s.repo.LookupIdempotency(meta.IdempotencyKey); ok && old.CaseID != "" {
			in.CaseID = old.CaseID
		} else {
			in.CaseID = fmt.Sprintf("case-%d", s.ids.Add(1))
		}
	}
	if _, err := s.repo.Get(in.CaseID); err == nil {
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
