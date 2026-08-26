package store

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"

	"shengqiku/internal/domain"
)

const frameVersion uint16 = 1
const headerSize = 10

func appendFrame(f *os.File, e domain.AuditEvent) error {
	payload, err := json.Marshal(e)
	if err != nil {
		return err
	}
	h := make([]byte, headerSize)
	binary.BigEndian.PutUint32(h[0:4], uint32(len(payload)))
	binary.BigEndian.PutUint16(h[4:6], frameVersion)
	binary.BigEndian.PutUint32(h[6:10], crc32.ChecksumIEEE(payload))
	if _, err = f.Write(h); err != nil {
		return err
	}
	if _, err = f.Write(payload); err != nil {
		return err
	}
	return f.Sync()
}
func readFrames(f *os.File) ([]domain.AuditEvent, int64, error) {
	var out []domain.AuditEvent
	var offset int64
	stat, err := f.Stat()
	if err != nil {
		return nil, 0, err
	}
	size := stat.Size()
	for offset < size {
		start := offset
		if size-offset < headerSize {
			return out, start, nil
		}
		h := make([]byte, headerSize)
		if _, err = io.ReadFull(f, h); err != nil {
			return nil, 0, err
		}
		offset += headerSize
		n := int64(binary.BigEndian.Uint32(h[:4]))
		version := binary.BigEndian.Uint16(h[4:6])
		want := binary.BigEndian.Uint32(h[6:10])
		if version != frameVersion || n <= 0 || n > 32<<20 {
			return nil, 0, fmt.Errorf("事件帧头损坏，偏移 %d", start)
		}
		if size-offset < n {
			return out, start, nil
		}
		b := make([]byte, n)
		if _, err = io.ReadFull(f, b); err != nil {
			return nil, 0, err
		}
		offset += n
		if crc32.ChecksumIEEE(b) != want {
			return nil, 0, fmt.Errorf("事件帧 CRC32 校验失败，偏移 %d", start)
		}
		var e domain.AuditEvent
		if err = json.Unmarshal(b, &e); err != nil {
			return nil, 0, fmt.Errorf("事件帧 JSON 损坏：%w", err)
		}
		out = append(out, e)
	}
	return out, offset, nil
}
