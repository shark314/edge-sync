package envelope

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

func testSigner(t *testing.T) Signer {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var node [16]byte
	if _, err := rand.Read(node[:]); err != nil {
		t.Fatal(err)
	}
	return Signer{NodeID: node, PublicKey: pub, PrivateKey: priv}
}

func sample(s Signer) Event {
	var eventID [16]byte
	eventID[0] = 7
	return Event{
		EventID:       eventID,
		OriginNode:    s.NodeID,
		OriginSeq:     3,
		HLC:           99,
		EntityType:    "inventory.part",
		EntityID:      []byte("part-1"),
		Op:            OpUpdate,
		BaseVV:        map[string]uint64{"bb": 1, "aa": 2},
		SchemaVersion: "1.0.0",
		QoS:           2,
		PayloadType:   "type.edgesync.dev/part",
		Payload:       []byte(`{"qty":2}`),
	}
}

func TestSignVerify(t *testing.T) {
	s := testSigner(t)
	signed, err := Sign(s, sample(s))
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(signed, s.PublicKey, s.NodeID); err != nil {
		t.Fatal(err)
	}
}

func TestCanonicalMapOrder(t *testing.T) {
	s := testSigner(t)
	a := sample(s)
	b := sample(s)
	b.BaseVV = map[string]uint64{"aa": 2, "bb": 1}
	ca, err := Canonical(a)
	if err != nil {
		t.Fatal(err)
	}
	cb, err := Canonical(b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ca, cb) {
		t.Fatal("map key order changed the encoding")
	}
}

func TestTamperedPayloadRejected(t *testing.T) {
	s := testSigner(t)
	signed, err := Sign(s, sample(s))
	if err != nil {
		t.Fatal(err)
	}
	// Flip a payload byte. The hash field still names the original payload.
	flipped := append([]byte(nil), signed.Event...)
	flipped[len(flipped)-40] ^= 0xff
	signed.Event = flipped
	if err := Verify(signed, s.PublicKey, s.NodeID); err == nil {
		t.Fatal("tampered envelope was accepted")
	}
}

func TestUnsignedRejected(t *testing.T) {
	s := testSigner(t)
	raw, err := Canonical(sample(s))
	if err != nil {
		t.Fatal(err)
	}
	signed := Signed{Event: raw, Alg: AlgEd25519, KeyID: s.KeyID()}
	if err := Verify(signed, s.PublicKey, s.NodeID); err == nil {
		t.Fatal("unsigned envelope was accepted")
	}
}

func TestWrongNodeRejected(t *testing.T) {
	s := testSigner(t)
	signed, err := Sign(s, sample(s))
	if err != nil {
		t.Fatal(err)
	}
	var other [16]byte
	other[0] = 1
	if err := Verify(signed, s.PublicKey, other); err != ErrIdentity {
		t.Fatalf("err=%v", err)
	}
}
