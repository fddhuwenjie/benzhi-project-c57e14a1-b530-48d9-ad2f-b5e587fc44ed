package application

import (
	"encoding/json"
	"errors"
	"sync/atomic"
	"time"

	"shengqiku/internal/domain"
	"shengqiku/internal/evidence"
	"shengqiku/internal/store"
)

type Clock func() time.Time
type Service struct {
	repo  *store.Repository
	coord *coordinator
	clock Clock
	ids   atomic.Uint64
}

func New(repo *store.Repository) *Service {
	return &Service{repo: repo, coord: newCoordinator(), clock: time.Now}
}
func (s *Service) Close() { s.coord.close() }
func (s *Service) Get(id string) (CaseView, error) {
	c, err := s.repo.Get(id)
	if err != nil {
		return CaseView{}, err
	}
	return viewOf(c), nil
}
func (s *Service) Integrity(id string) (IntegrityView, error) {
	c, err := s.repo.Get(id)
	if err != nil {
		return IntegrityView{}, err
	}
	integrity, err := s.repo.Integrity(id)
	if err == nil && c.State == domain.Archived {
		data, loadErr := s.repo.LoadPackage(id)
		if loadErr != nil {
			integrity.OK = false
			integrity.Message = "已封存证据包无法安全读取"
		} else if _, verifyErr := evidence.VerifyPackageAgainst(data, c.ArchiveDigest, c); verifyErr != nil {
			integrity.OK = false
			integrity.Message = verifyErr.Error()
		}
	}
	report := evidence.PackageReport{}
	if c.State == domain.Archived {
		if data, loadErr := s.repo.LoadPackage(id); loadErr == nil {
			report, _ = evidence.VerifyPackageAgainst(data, c.ArchiveDigest, c)
		}
	}
	return IntegrityView{Case: viewOf(c), Integrity: integrity, Package: report}, err
}
func (s *Service) ReadPackage(id string) ([]byte, string, evidence.PackageReport, error) {
	c, err := s.repo.Get(id)
	if err != nil {
		return nil, "", evidence.PackageReport{}, err
	}
	if c.State != domain.Archived {
		return nil, "", evidence.PackageReport{}, domain.Fail("invalid_state", "只有 archived 个案可读取证据包")
	}
	data, err := s.repo.LoadPackage(id)
	if err != nil {
		var p *domain.Problem
		if errors.As(err, &p) {
			return nil, "", evidence.PackageReport{}, p
		}
		return nil, "", evidence.PackageReport{}, domain.Fail("package_missing", "封存证据包不存在")
	}
	report, err := evidence.VerifyPackageAgainst(data, c.ArchiveDigest, c)
	if err != nil {
		return nil, "", report, err
	}
	return data, c.ArchiveDigest, report, nil
}
func (s *Service) mutate(caseID, operation string, meta Meta, input any, fn func(*domain.ReleaseCase) error) (out CaseView, err error) {
	s.coord.do(caseID, func() { out, err = s.mutateNow(caseID, operation, meta, input, fn) })
	return
}
func (s *Service) mutateNow(caseID, operation string, meta Meta, input any, fn func(*domain.ReleaseCase) error) (CaseView, error) {
	if meta.IdempotencyKey == "" {
		return CaseView{}, domain.Fail("idempotency_required", "缺少 Idempotency-Key")
	}
	if meta.ActorID == "" {
		return CaseView{}, domain.Fail("actor_required", "缺少 X-Actor-ID")
	}
	fp, err := fingerprint(operation, caseID, meta.CaseVersion, input)
	if err != nil {
		return CaseView{}, err
	}
	if old, ok := s.repo.LookupIdempotency(meta.IdempotencyKey); ok {
		if old.Fingerprint != fp {
			return CaseView{}, domain.Fail("idempotency_mismatch", "相同 Idempotency-Key 使用了不同请求载荷")
		}
		var cached CaseView
		if len(old.Response) > 0 && json.Unmarshal(old.Response, &cached) == nil {
			// 不直接信任缓存响应：以真实个案状态交叉校验，若不一致则回退到真实视图，
			// 避免重放被篡改的缓存响应。此分支不追加事件。
			if real, gerr := s.repo.Get(caseID); gerr == nil {
				if cached.CaseID == real.CaseID && cached.State == real.State && cached.CaseVersion == real.CaseVersion {
					return cached, nil
				}
				return s.Get(caseID)
			}
			return cached, nil
		}
		return s.Get(caseID)
	}
	c, err := s.repo.Get(caseID)
	if err != nil {
		return CaseView{}, err
	}
	if err = c.EnsureMutable(); err != nil {
		return CaseView{}, err
	}
	if err = c.CheckVersion(meta.CaseVersion); err != nil {
		return CaseView{}, err
	}
	if err = fn(c); err != nil {
		return CaseView{}, err
	}
	previous := ""
	if len(c.Events) > 0 {
		previous = c.Events[len(c.Events)-1].EventDigest
	}
	auditInput := input
	if issue, ok := input.(IssueInput); ok {
		auditInput = struct {
			CandidateDigest  string   `json:"candidate_digest"`
			TokenDigest      string   `json:"token_digest"`
			Approve          bool     `json:"approve"`
			RemediationItems []string `json:"remediation_items,omitempty"`
		}{issue.CandidateDigest, domain.TokenDigest(issue.Token), issue.Approve, issue.RemediationItems}
	}
	payload, err := domain.Payload(auditInput, c)
	if err != nil {
		return CaseView{}, err
	}
	event, err := domain.NewEvent(caseID, c.CaseVersion+1, operation, meta.ActorID, s.clock(), payload, previous)
	if err != nil {
		return CaseView{}, err
	}
	predicted, err := domain.Clone(c)
	if err != nil {
		return CaseView{}, err
	}
	predicted.CaseVersion = event.Sequence
	predicted.Events = append(predicted.Events, event)
	view := viewOf(predicted)
	response, _ := json.Marshal(view)
	record := store.IdempotencyRecord{Key: meta.IdempotencyKey, CaseID: caseID, Fingerprint: fp, Status: 200, Response: response}
	if issue, ok := input.(IssueInput); ok {
		record.TokenDigest = domain.TokenDigest(issue.Token)
	}
	if err = s.repo.Commit(c, event, record); err != nil {
		return CaseView{}, err
	}
	return view, nil
}
