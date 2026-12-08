package syncengine

import "testing"

func TestReplayAppliesOnce(t *testing.T) {
	var a Replica
	a.Origin = "a"
	for i := 0; i < 5; i++ {
		a.Local("inventory.part/p", map[string]string{"qty": "1"}, uint64(10+i))
	}
	var b Replica
	b.Origin = "b"
	batch := Push(&a)
	Recv(&b, batch)
	if b.Effects != 5 {
		t.Fatalf("effects=%d", b.Effects)
	}
	Recv(&b, batch)
	if b.Effects != 5 {
		t.Fatalf("replay effects=%d", b.Effects)
	}
}

func TestReorderBuffersGaps(t *testing.T) {
	var a Replica
	a.Origin = "a"
	a.Local("inventory.part/p", map[string]string{"location": "dock"}, 1)
	second := a.Local("inventory.part/p", map[string]string{"qty": "2"}, 2)
	first := a.Outbox[0]
	var b Replica
	b.Origin = "b"
	Recv(&b, []Event{second})
	if b.Effects != 0 {
		t.Fatalf("applied before the gap filled: %d", b.Effects)
	}
	Recv(&b, []Event{first})
	if b.Effects != 2 {
		t.Fatalf("effects=%d", b.Effects)
	}
	if b.Applied[0] != first.ID || b.Applied[1] != second.ID {
		t.Fatalf("order %v", b.Applied)
	}
}

func TestTamperedEventIsRejected(t *testing.T) {
	var b Replica
	b.Origin = "b"
	Recv(&b, []Event{{ID: "bad", Origin: "a", Seq: 1, Valid: false}})
	if b.Rejects != 1 || b.Effects != 0 {
		t.Fatalf("rejects=%d effects=%d", b.Rejects, b.Effects)
	}
	if _, ok := b.Inbox["bad"]; ok {
		t.Fatal("rejected event entered the inbox")
	}
}
