// Package mem moves batches between two in-memory replicas.
package mem

import (
	"math/rand"

	"github.com/shark314/edge-sync/internal/syncengine"
)

// Link is a checkpointed path that can partition, reorder, or stop early.
type Link struct {
	Partition bool
	DropAcks  bool
	Reorder   bool
	Limit     int
	RNG       *rand.Rand
	LastSentA int
	LastSentB int
}

// Sync delivers newly outstanding events in both directions.
func (l *Link) Sync(a, b *syncengine.Replica) {
	if l == nil {
		return
	}
	l.LastSentA, l.LastSentB = 0, 0
	if l.Partition {
		return
	}
	l.exchange(a, b, &l.LastSentA)
	l.exchange(b, a, &l.LastSentB)
}

func (l *Link) exchange(from, to *syncengine.Replica, sent *int) {
	batch := syncengine.Push(from)
	if l.Limit > 0 && len(batch) > l.Limit {
		batch = batch[:l.Limit]
	}
	*sent = len(batch)
	if l.Reorder && l.RNG != nil && len(batch) > 1 {
		l.RNG.Shuffle(len(batch), func(i, j int) {
			batch[i], batch[j] = batch[j], batch[i]
		})
	}
	syncengine.Recv(to, batch)
	if !l.DropAcks {
		syncengine.Ack(from, syncengine.AppliedThrough(to, from.Origin))
	}
}
