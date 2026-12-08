// Package sim runs one seeded fault script against two in-memory replicas.
package sim

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/shark314/edge-sync/internal/syncengine"
	"github.com/shark314/edge-sync/internal/transport/mem"
)

const entity = "inventory.part/p"

// Run executes one seed. A nil error means durability, single application,
// origin order, convergence, and resume all held.
func Run(seed uint64) error {
	rng := rand.New(rand.NewSource(int64(seed)))
	var a, b syncengine.Replica
	a.Origin = "a"
	b.Origin = "b"
	link := mem.Link{RNG: rng}
	var hlcA, hlcB uint64
	var idsA, idsB []string
	names := []string{"qty", "location", "note"}
	for step := 0; step < 30; step++ {
		switch rng.Intn(6) {
		case 0:
			hlcA++
			ev := a.Local(entity, map[string]string{names[rng.Intn(len(names))]: strconv.Itoa(rng.Intn(20))}, hlcA)
			idsA = append(idsA, ev.ID)
		case 1:
			hlcB++
			ev := b.Local(entity, map[string]string{names[rng.Intn(len(names))]: strconv.Itoa(rng.Intn(20))}, hlcB)
			idsB = append(idsB, ev.ID)
		case 2:
			link.Partition = true
			link.Sync(&a, &b)
		case 3:
			link.Partition = false
			link.DropAcks = rng.Intn(2) == 0
			link.Reorder = false
			link.Limit = 1 + rng.Intn(3)
			link.Sync(&a, &b)
			link.DropAcks = false
			link.Limit = 0
		case 4:
			syncengine.Recv(&a, syncengine.Push(&b))
			syncengine.Recv(&b, syncengine.Push(&a))
		default:
			link.Partition = false
			link.DropAcks = false
			link.Reorder = true
			link.Limit = 0
			link.Sync(&a, &b)
			link.Reorder = false
		}
	}
	link.Partition = false
	link.DropAcks = false
	link.Reorder = false
	link.Limit = 0
	link.Sync(&a, &b)
	link.Sync(&a, &b)
	if err := durable(&a, idsA); err != nil {
		return err
	}
	if err := durable(&b, idsB); err != nil {
		return err
	}
	if err := once(&a); err != nil {
		return err
	}
	if err := once(&b); err != nil {
		return err
	}
	if err := order(&a); err != nil {
		return err
	}
	if err := order(&b); err != nil {
		return err
	}
	if err := converge(&a, &b); err != nil {
		return err
	}
	return resume()
}

func durable(r *syncengine.Replica, ids []string) error {
	have := map[string]bool{}
	for _, ev := range r.Outbox {
		have[ev.ID] = true
	}
	for _, id := range ids {
		if !have[id] {
			return fmt.Errorf("event %s left the outbox", id)
		}
	}
	return nil
}

func once(r *syncengine.Replica) error {
	if len(r.Inbox) != r.Effects || len(r.Applied) != r.Effects {
		return fmt.Errorf("effects=%d inbox=%d applied=%d", r.Effects, len(r.Inbox), len(r.Applied))
	}
	return nil
}

func order(r *syncengine.Replica) error {
	last := map[string]uint64{}
	for _, id := range r.Applied {
		origin, seq, ok := splitID(id)
		if !ok {
			return fmt.Errorf("bad id %s", id)
		}
		if seq != last[origin]+1 {
			return fmt.Errorf("applied %s after %d", id, last[origin])
		}
		last[origin] = seq
	}
	return nil
}

func converge(a, b *syncengine.Replica) error {
	for _, field := range []string{"qty", "location", "note"} {
		av, bv := fieldValue(a, field), fieldValue(b, field)
		if av == bv {
			continue
		}
		if !keeps(a, field, av, bv) && !keeps(b, field, bv, av) {
			return fmt.Errorf("%s diverged (%q vs %q) without keeping both values", field, av, bv)
		}
	}
	if fieldValue(a, "qty") != fieldValue(b, "qty") {
		return fmt.Errorf("qty did not converge: %q vs %q", fieldValue(a, "qty"), fieldValue(b, "qty"))
	}
	return nil
}

func keeps(r *syncengine.Replica, field, local, remote string) bool {
	for _, c := range r.Conflicts {
		if c.Field == field && c.Local == local && c.Remote == remote {
			return true
		}
	}
	return false
}

func fieldValue(r *syncengine.Replica, field string) string {
	if r.Docs == nil {
		return ""
	}
	return r.Docs[entity].Fields[field].Value
}

func resume() error {
	var a, b syncengine.Replica
	a.Origin = "a"
	b.Origin = "b"
	for i := 0; i < 8; i++ {
		a.Local(entity, map[string]string{"qty": "1"}, uint64(i+1))
	}
	link := mem.Link{Limit: 3}
	link.Sync(&a, &b)
	link.Limit = 0
	link.Sync(&a, &b)
	if link.LastSentA != 5 {
		return fmt.Errorf("resume sent %d events, want 5", link.LastSentA)
	}
	if b.Effects != 8 {
		return fmt.Errorf("resume effects=%d", b.Effects)
	}
	return nil
}

func splitID(id string) (string, uint64, bool) {
	origin, rest, ok := strings.Cut(id, ":")
	if !ok {
		return "", 0, false
	}
	seq, err := strconv.ParseUint(rest, 10, 64)
	if err != nil {
		return "", 0, false
	}
	return origin, seq, true
}
