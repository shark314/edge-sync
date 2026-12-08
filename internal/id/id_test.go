package id

import (
	"bytes"
	"testing"
	"time"
)

func TestNodeIDRoundTrip(t *testing.T) {
	id, err := NewNodeID()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseHex(Hex(id))
	if err != nil {
		t.Fatal(err)
	}
	if parsed != id {
		t.Fatalf("parsed %x want %x", parsed, id)
	}
}

func TestUUIDv7OrderedAndVersion(t *testing.T) {
	early := time.UnixMilli(1_700_000_000_000)
	late := early.Add(time.Second)
	a, err := NewUUIDv7(early)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewUUIDv7(late)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Compare(a[:], b[:]) >= 0 {
		t.Fatalf("uuid not time-ordered: %x %x", a, b)
	}
	if a[6]>>4 != 7 {
		t.Fatalf("version nibble = %d", a[6]>>4)
	}
	if a[8]&0xc0 != 0x80 {
		t.Fatalf("variant = %02x", a[8])
	}
}
