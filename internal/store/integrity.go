package store

import (
	"fmt"
	"os"
	"path/filepath"

	"shengqiku/internal/domain"
)

type Integrity struct {
	OK            bool   `json:"ok"`
	EventCount    int    `json:"event_count"`
	LastDigest    string `json:"last_digest"`
	ArchiveDigest string `json:"archive_digest,omitempty"`
	Message       string `json:"message"`
}

func failIntegrity(format string, args ...any) Integrity {
	return Integrity{OK: false, Message: fmt.Sprintf(format, args...)}
}

func (r *Repository) Integrity(id string) (Integrity, error) {
	c, err := r.Get(id)
	if err != nil {
		return Integrity{}, err
	}
	// Re-read the persisted event log from disk rather than trusting the
	// in-memory cache. This is what makes the integrity query able to detect
	// tampering or corruption that happened while the service was running.
	disk, ierr := r.readDiskEvents(id)
	if ierr != nil {
		return *ierr, nil
	}
	if len(disk) == 0 {
		return failIntegrity("事件日志为空或缺少个案事件"), nil
	}
	// Event chain: sequence continuity, previous-digest linkage, per-event digest.
	if err = domain.VerifyEventChain(disk); err != nil {
		return failIntegrity("事件链校验失败：%s", err.Error()), nil
	}
	// State consistency: rebuilding from the on-disk log must reproduce the
	// cached case state. A mismatch means the log was altered after the last
	// safe load.
	rebuilt, err := domain.Rebuild(disk)
	if err != nil {
		return failIntegrity("事件重放失败：%s", err.Error()), nil
	}
	if msg := compareState(rebuilt, c); msg != "" {
		return failIntegrity("事件日志与当前状态不一致：%s", msg), nil
	}
	last := disk[len(disk)-1].EventDigest
	return Integrity{OK: true, EventCount: len(disk), LastDigest: last, ArchiveDigest: c.ArchiveDigest, Message: "事件链与封存摘要完整"}, nil
}

// readDiskEvents reopens the persisted event log and reads only the frames
// belonging to the given case. It surfaces frame-structure, CRC32 and
// JSON-parsing failures produced while reading the current on-disk bytes.
// A nil Integrity return means the log was read successfully.
func (r *Repository) readDiskEvents(id string) ([]domain.AuditEvent, *Integrity) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	path := filepath.Join(r.dir, "events.bin")
	f, err := os.Open(path)
	if err != nil {
		return nil, &Integrity{OK: false, Message: fmt.Sprintf("事件日志无法读取：%s", err.Error())}
	}
	defer f.Close()
	all, _, err := readFrames(f)
	if err != nil {
		f := failIntegrity("%s", err.Error())
		return nil, &f
	}
	out := make([]domain.AuditEvent, 0, len(all))
	for _, e := range all {
		if e.CaseID == id {
			out = append(out, e)
		}
	}
	return out, nil
}

// compareState reports the first material difference between the case rebuilt
// from the on-disk log and the cached state. Empty string means consistent.
func compareState(rebuilt, cached *domain.ReleaseCase) string {
	if rebuilt == nil && cached == nil {
		return ""
	}
	if rebuilt == nil || cached == nil {
		return "个案状态缺失"
	}
	if rebuilt.CaseID != cached.CaseID {
		return "个案标识不匹配"
	}
	if rebuilt.CaseVersion != cached.CaseVersion {
		return fmt.Sprintf("版本不匹配：日志=%d 缓存=%d", rebuilt.CaseVersion, cached.CaseVersion)
	}
	if rebuilt.State != cached.State {
		return fmt.Sprintf("状态不匹配：日志=%s 缓存=%s", rebuilt.State, cached.State)
	}
	if rebuilt.ArchiveDigest != cached.ArchiveDigest {
		return "封存摘要不匹配"
	}
	if rebuilt.CandidateDigest != cached.CandidateDigest {
		return "候选清单摘要不匹配"
	}
	if rebuilt.PolicyReportDigest != cached.PolicyReportDigest {
		return "访问策略报告摘要不匹配"
	}
	if rebuilt.ReleaseTokenDigest != cached.ReleaseTokenDigest {
		return "签发令牌摘要不匹配"
	}
	return ""
}

func (r *Repository) EventLogSize() (int64, error) {
	s, err := os.Stat(r.log.Name())
	if err != nil {
		return 0, err
	}
	return s.Size(), nil
}
