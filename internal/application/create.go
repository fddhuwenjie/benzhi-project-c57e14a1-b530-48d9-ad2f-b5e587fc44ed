package application

import (
	"encoding/json"
	"fmt"

	"shengqiku/internal/domain"
	"shengqiku/internal/store"
)

func (s *Service) Create(meta Meta, in CreateCase) (out CaseView, err error) {
	if in.CaseID == "" {
		in.CaseID = fmt.Sprintf("case-%d", s.ids.Add(1))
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
			// 幂等命中后，不直接信任缓存响应：以真实个案状态为锚点交叉校验。
			// 若缓存响应与真实个案不一致（例如持久化结果被篡改为 archived/999），
			// 不重放伪造视图，也不追加事件，而是基于真实状态返回稳定的 case_exists。
			if real, gerr := s.repo.Get(in.CaseID); gerr == nil {
				if v.CaseID == real.CaseID && v.State == real.State && v.CaseVersion == real.CaseVersion {
					return v, nil
				}
				return CaseView{}, domain.Fail("case_exists", "发布个案标识已存在")
			}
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
