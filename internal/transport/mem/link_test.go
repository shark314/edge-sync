package mem

import (
	"testing"

	"github.com/shark314/edge-sync/internal/syncengine"
)

func TestResumeSendsOnlyTheUnackedTail(t *testing.T) {
	var a, b syncengine.Replica
	a.Origin = "a"
	b.Origin = "b"
	for i := 0; i < 10; i++ {
		a.Local("inventory.part/p", map[string]string{"qty": "1"}, uint64(i+1))
	}
	link := Link{Limit: 6}
	link.Sync(&a, &b)
	if b.Effects != 6 {
		t.Fatalf("effects after partial sync=%d", b.Effects)
	}
	if a.Acked != 6 {
		t.Fatalf("acked=%d", a.Acked)
	}
	link.Limit = 0
	link.Sync(&a, &b)
	if link.LastSentA != 4 {
		t.Fatalf("resent %d events, want 4", link.LastSentA)
	}
	if b.Effects != 10 {
		t.Fatalf("effects=%d", b.Effects)
	}
}

func TestPartitionThenConverge(t *testing.T) {
	var a, b syncengine.Replica
	a.Origin = "a"
	b.Origin = "b"
	link := Link{Partition: true}
	a.Local("inventory.part/p", map[string]string{"location": "dock"}, 10)
	b.Local("inventory.part/p", map[string]string{"qty": "3"}, 11)
	link.Sync(&a, &b)
	if b.Effects != 1 || a.Effects != 1 {
		t.Fatalf("sync crossed the partition: a=%d b=%d", a.Effects, b.Effects)
	}
	link.Partition = false
	link.Sync(&a, &b)
	if a.Docs["inventory.part/p"].Fields["location"].Value != "dock" || a.Docs["inventory.part/p"].Fields["qty"].Value != "3" {
		t.Fatalf("a doc %#v", a.Docs["inventory.part/p"].Fields)
	}
	if b.Docs["inventory.part/p"].Fields["location"].Value != "dock" || b.Docs["inventory.part/p"].Fields["qty"].Value != "3" {
		t.Fatalf("b doc %#v", b.Docs["inventory.part/p"].Fields)
	}
}
