// Package envelope is the canonical event encoding, payload hash, and Ed25519 signature.
package envelope

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
)

// Op is the change recorded in an event.
type Op uint8

const (
	OpUnspecified Op = iota
	OpInsert
	OpUpdate
	OpDelete
	OpMutation
)

// Alg identifies the signature algorithm. This slice signs with Ed25519.
type Alg uint8

const (
	AlgUnspecified Alg = iota
	AlgEd25519
)

var (
	// ErrHash means the payload hash does not match the payload.
	ErrHash = errors.New("payload hash mismatch")
	// ErrSignature means the signature is missing or invalid.
	ErrSignature = errors.New("invalid signature")
	// ErrIdentity means the signing key is not bound to the origin node.
	ErrIdentity = errors.New("signer is not the origin node")
)

// EventRef is one causal dependency.
type EventRef struct {
	OriginNode [16]byte
	OriginSeq  uint64
}

// Event is one change. PayloadHash is filled by HashPayload and Sign.
type Event struct {
	EventID       [16]byte
	OriginNode    [16]byte
	OriginSeq     uint64
	HLC           uint64
	EntityType    string
	EntityID      []byte
	Op            Op
	Mutation      string
	BaseVV        map[string]uint64
	Deps          []EventRef
	SchemaVersion string
	QoS           uint8
	PayloadType   string
	Payload       []byte
	PayloadHash   [32]byte
	TraceParent   string
	BucketHint    []byte
}

// Signed is a canonical event plus the origin signature.
type Signed struct {
	Event     []byte
	Signature []byte
	Alg       Alg
	KeyID     [32]byte
}

// Signer is an origin node's Ed25519 key.
type Signer struct {
	NodeID     [16]byte
	PublicKey  ed25519.PublicKey
	PrivateKey ed25519.PrivateKey
}

// KeyID is the SHA-256 of the public key.
func (s Signer) KeyID() [32]byte {
	sum := sha256.Sum256(s.PublicKey)
	return sum
}

// HashPayload writes SHA-256(payload) onto the event.
func HashPayload(e *Event) {
	e.PayloadHash = sha256.Sum256(e.Payload)
}

// Canonical encodes e in a stable field order. Map keys are sorted.
func Canonical(e Event) ([]byte, error) {
	HashPayload(&e)
	var buf []byte
	buf = appendU16(buf, 1)
	buf = append(buf, e.EventID[:]...)
	buf = append(buf, e.OriginNode[:]...)
	buf = appendU64(buf, e.OriginSeq)
	buf = appendU64(buf, e.HLC)
	buf = appendStr(buf, e.EntityType)
	buf = appendBytes(buf, e.EntityID)
	buf = append(buf, byte(e.Op))
	buf = appendStr(buf, e.Mutation)
	buf = appendVV(buf, e.BaseVV)
	buf = appendU32(buf, uint32(len(e.Deps)))
	for _, d := range e.Deps {
		buf = append(buf, d.OriginNode[:]...)
		buf = appendU64(buf, d.OriginSeq)
	}
	buf = appendStr(buf, e.SchemaVersion)
	buf = append(buf, e.QoS)
	buf = appendStr(buf, e.PayloadType)
	buf = appendBytes(buf, e.Payload)
	buf = append(buf, e.PayloadHash[:]...)
	buf = appendStr(buf, e.TraceParent)
	buf = appendBytes(buf, e.BucketHint)
	return buf, nil
}

// Sign canonicalizes e and signs those bytes with the origin key.
func Sign(s Signer, e Event) (Signed, error) {
	raw, err := Canonical(e)
	if err != nil {
		return Signed{}, err
	}
	if len(s.PrivateKey) != ed25519.PrivateKeySize {
		return Signed{}, fmt.Errorf("private key length %d", len(s.PrivateKey))
	}
	return Signed{
		Event:     raw,
		Signature: ed25519.Sign(s.PrivateKey, raw),
		Alg:       AlgEd25519,
		KeyID:     s.KeyID(),
	}, nil
}

// Verify checks key id, node binding, signature, and payload hash.
// pub and nodeID come from the caller's trust store.
func Verify(signed Signed, pub ed25519.PublicKey, nodeID [16]byte) error {
	if signed.Alg != AlgEd25519 {
		return ErrSignature
	}
	wantID := sha256.Sum256(pub)
	if signed.KeyID != wantID {
		return ErrIdentity
	}
	if len(signed.Event) < 2+16+16 {
		return ErrSignature
	}
	var origin [16]byte
	copy(origin[:], signed.Event[2+16:2+32])
	if origin != nodeID {
		return ErrIdentity
	}
	if !ed25519.Verify(pub, signed.Event, signed.Signature) {
		return ErrSignature
	}
	if err := checkHash(signed.Event); err != nil {
		return err
	}
	return nil
}

// checkHash finds the payload and the following hash inside a canonical encoding.
// The layout is fixed enough to walk without a full parser: after the known
// prefix, strings and byte fields are length-prefixed.
func checkHash(raw []byte) error {
	r := reader{b: raw}
	if _, err := r.u16(); err != nil {
		return err
	}
	if err := r.skip(16 + 16); err != nil {
		return err
	}
	if _, err := r.u64(); err != nil {
		return err
	}
	if _, err := r.u64(); err != nil {
		return err
	}
	if err := r.skipStr(); err != nil { // entity type
		return err
	}
	if err := r.skipBytes(); err != nil { // entity id
		return err
	}
	if err := r.skip(1); err != nil { // op
		return err
	}
	if err := r.skipStr(); err != nil { // mutation
		return err
	}
	n, err := r.u32()
	if err != nil {
		return err
	}
	for i := uint32(0); i < n; i++ {
		if err := r.skipStr(); err != nil {
			return err
		}
		if _, err := r.u64(); err != nil {
			return err
		}
	}
	dn, err := r.u32()
	if err != nil {
		return err
	}
	if err := r.skip(int(dn) * (16 + 8)); err != nil {
		return err
	}
	if err := r.skipStr(); err != nil { // schema
		return err
	}
	if err := r.skip(1); err != nil { // qos
		return err
	}
	if err := r.skipStr(); err != nil { // payload type
		return err
	}
	payload, err := r.bytes()
	if err != nil {
		return err
	}
	sum := sha256.Sum256(payload)
	got, err := r.fixed(32)
	if err != nil {
		return err
	}
	var want [32]byte
	copy(want[:], got)
	if want != sum {
		return ErrHash
	}
	return nil
}

type reader struct {
	b []byte
	i int
}

func (r *reader) need(n int) error {
	if n < 0 || r.i+n > len(r.b) {
		return ErrSignature
	}
	return nil
}

func (r *reader) skip(n int) error {
	if err := r.need(n); err != nil {
		return err
	}
	r.i += n
	return nil
}

func (r *reader) fixed(n int) ([]byte, error) {
	if err := r.need(n); err != nil {
		return nil, err
	}
	out := r.b[r.i : r.i+n]
	r.i += n
	return out, nil
}

func (r *reader) u16() (uint16, error) {
	b, err := r.fixed(2)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(b), nil
}

func (r *reader) u32() (uint32, error) {
	b, err := r.fixed(4)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(b), nil
}

func (r *reader) u64() (uint64, error) {
	b, err := r.fixed(8)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(b), nil
}

func (r *reader) skipStr() error {
	n, err := r.u16()
	if err != nil {
		return err
	}
	return r.skip(int(n))
}

func (r *reader) skipBytes() error {
	_, err := r.bytes()
	return err
}

func (r *reader) bytes() ([]byte, error) {
	n, err := r.u32()
	if err != nil {
		return nil, err
	}
	return r.fixed(int(n))
}

func appendU16(buf []byte, v uint16) []byte {
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], v)
	return append(buf, b[:]...)
}

func appendU32(buf []byte, v uint32) []byte {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return append(buf, b[:]...)
}

func appendU64(buf []byte, v uint64) []byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], v)
	return append(buf, b[:]...)
}

func appendStr(buf []byte, s string) []byte {
	buf = appendU16(buf, uint16(len(s)))
	return append(buf, s...)
}

func appendBytes(buf, p []byte) []byte {
	buf = appendU32(buf, uint32(len(p)))
	return append(buf, p...)
}

func appendVV(buf []byte, vv map[string]uint64) []byte {
	keys := make([]string, 0, len(vv))
	for k := range vv {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	buf = appendU32(buf, uint32(len(keys)))
	for _, k := range keys {
		buf = appendStr(buf, k)
		buf = appendU64(buf, vv[k])
	}
	return buf
}
