package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"shengqiku/internal/domain"
)

const maxStoredPackage = 8 << 20

func atomicBytes(path string, data []byte) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	clean := true
	defer func() {
		_ = f.Close()
		if clean {
			_ = os.Remove(tmp)
		}
	}()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp, path); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	if err = dir.Sync(); err != nil {
		return err
	}
	clean = false
	return nil
}
func (r *Repository) SavePackage(caseID string, data []byte, digest string) error {
	if len(data) > maxStoredPackage {
		return domain.Fail("package_too_large", "证据包超过允许大小")
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != digest {
		return fmt.Errorf("证据包摘要与内容不一致")
	}
	dir := filepath.Join(r.dir, "packages")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return atomicBytes(filepath.Join(dir, caseID+".json"), data)
}
func (r *Repository) LoadPackage(caseID string) ([]byte, error) {
	r.mu.RLock()
	cached, ok := r.packages[caseID]
	r.mu.RUnlock()
	if ok {
		return append([]byte(nil), cached...), nil
	}
	path := filepath.Join(r.dir, "packages", caseID+".json")
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > maxStoredPackage {
		return nil, domain.Fail("package_too_large", "证据包超过允许大小")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	r.packages[caseID] = append([]byte(nil), data...)
	r.mu.Unlock()
	return data, nil
}
