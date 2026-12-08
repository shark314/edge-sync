// Package id generates node identifiers and UUIDv7 event identifiers.
package id

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"time"
)

// NodeID is a 16-byte random node identifier.
type NodeID [16]byte

// NewNodeID returns a random node id.
func NewNodeID() (NodeID, error) {
	var id NodeID
	if _, err := rand.Read(id[:]); err != nil {
		return NodeID{}, fmt.Errorf("node id: %w", err)
	}
	return id, nil
}

// Hex renders a node id as lowercase hex.
func Hex(id [16]byte) string {
	return hex.EncodeToString(id[:])
}

// ParseHex decodes a 32-character lowercase or mixed-case hex node id.
func ParseHex(s string) ([16]byte, error) {
	var id [16]byte
	raw, err := hex.DecodeString(s)
	if err != nil || len(raw) != 16 {
		return id, fmt.Errorf("node id %q is not 16 bytes of hex", s)
	}
	copy(id[:], raw)
	return id, nil
}

// NewUUIDv7 returns a time-ordered UUIDv7 for the given wall time.
func NewUUIDv7(now time.Time) ([16]byte, error) {
	var id [16]byte
	ms := uint64(now.UnixMilli())
	binary.BigEndian.PutUint64(id[0:8], ms<<16)
	if _, err := rand.Read(id[6:]); err != nil {
		return id, fmt.Errorf("uuid: %w", err)
	}
	// Restore the low 16 bits of the timestamp that rand.Read overwrote,
	// then set version 7 and the RFC 4122 variant.
	binary.BigEndian.PutUint16(id[6:8], uint16(ms))
	id[6] = (id[6] & 0x0f) | 0x70
	id[8] = (id[8] & 0x3f) | 0x80
	return id, nil
}
