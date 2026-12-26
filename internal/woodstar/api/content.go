package api

import (
	"crypto/sha256"
	"encoding/hex"
	"hash/crc64"
	"io"
)

// Content declares the exact bytes Woodstar will verify at finalization.
type Content struct {
	SizeBytes int64  `json:"size_bytes"`
	SHA256    string `json:"sha256"`
	CRC64NVME string `json:"crc64nvme"`
}

// Reflected CRC-64/NVME polynomial used by the storage API.
var nvme = crc64.MakeTable(0x9a6c9329ac4bc9b5)

// Digest computes both transfer checksums in one pass.
func Digest(r io.Reader) (Content, error) {
	hash, crc := sha256.New(), crc64.New(nvme)
	n, err := io.Copy(io.MultiWriter(hash, crc), r)
	if err != nil {
		return Content{}, err
	}
	return Content{SizeBytes: n, SHA256: hex.EncodeToString(hash.Sum(nil)), CRC64NVME: hex.EncodeToString(crc.Sum(nil))}, nil
}

func crc64NVME(r io.Reader) (string, error) {
	crc := crc64.New(nvme)
	if _, err := io.Copy(crc, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(crc.Sum(nil)), nil
}
