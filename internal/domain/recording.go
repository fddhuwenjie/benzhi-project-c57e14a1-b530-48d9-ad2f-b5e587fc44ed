package domain

import "time"

func (c *ReleaseCase) AcceptEvidence(assets []RecordingAsset, at time.Time) error {
	if c.State != ConsentFrozen {
		return Fail("invalid_state", "只有 consent_frozen 个案可登记录音证据")
	}
	for i := range assets {
		assets[i].RegisteredAt = at.UTC()
	}
	c.Assets = assets
	c.State = EvidenceRegistered
	return nil
}
