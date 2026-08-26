package store

import (
	"os"

	"shengqiku/internal/domain"
)

type Integrity struct {
	OK            bool   `json:"ok"`
	EventCount    int    `json:"event_count"`
	LastDigest    string `json:"last_digest"`
	ArchiveDigest string `json:"archive_digest,omitempty"`
	Message       string `json:"message"`
}

func (r *Repository) Integrity(id string) (Integrity, error) {
	c, err := r.Get(id)
	if err != nil {
		return Integrity{}, err
	}
	if err = domain.VerifyEventChain(c.Events); err != nil {
		return Integrity{OK: false, Message: err.Error()}, nil
	}
	last := ""
	if len(c.Events) > 0 {
		last = c.Events[len(c.Events)-1].EventDigest
	}
	return Integrity{OK: true, EventCount: len(c.Events), LastDigest: last, ArchiveDigest: c.ArchiveDigest, Message: "事件链与封存摘要完整"}, nil
}
func (r *Repository) EventLogSize() (int64, error) {
	s, err := os.Stat(r.log.Name())
	if err != nil {
		return 0, err
	}
	return s.Size(), nil
}
