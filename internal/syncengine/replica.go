// Package syncengine is a pure replica state machine. It has no I/O.
package syncengine

// Event is one change a replica can record or receive.
type Event struct {
	ID        string
	Origin    string
	Seq       uint64
	HLC       uint64
	EntityKey string
	Fields    map[string]string
	Base      map[string]uint64
	Valid     bool
}

// Field is the last accepted value of one entity field.
type Field struct {
	Value  string
	HLC    uint64
	Origin string
	Seq    uint64
}

// Doc is one entity's fields and version vector.
type Doc struct {
	Fields map[string]Field
	VV     map[string]uint64
}

// Conflict is a concurrent update that was not applied silently.
type Conflict struct {
	Entity string
	Field  string
	Local  string
	Remote string
	Policy string
}

// Replica is one node's sync state.
type Replica struct {
	Origin    string
	Outbox    []Event
	Inbox     map[string]struct{}
	Docs      map[string]Doc
	Next      map[string]uint64
	Buf       map[string]map[uint64]Event
	Acked     uint64
	Conflicts []Conflict
	Rejects   int
	Effects   int
	Applied   []string
}

func (r *Replica) ensure() {
	if r.Inbox == nil {
		r.Inbox = map[string]struct{}{}
	}
	if r.Docs == nil {
		r.Docs = map[string]Doc{}
	}
	if r.Next == nil {
		r.Next = map[string]uint64{}
	}
	if r.Buf == nil {
		r.Buf = map[string]map[uint64]Event{}
	}
}

// Local records a change in the outbox and applies it locally.
func (r *Replica) Local(entity string, fields map[string]string, nowHLC uint64) Event {
	r.ensure()
	var seq uint64 = 1
	for _, ev := range r.Outbox {
		if ev.Origin == r.Origin && ev.Seq >= seq {
			seq = ev.Seq + 1
		}
	}
	doc := r.Docs[entity]
	ev := Event{
		ID:        r.Origin + ":" + itoa(seq),
		Origin:    r.Origin,
		Seq:       seq,
		HLC:       nowHLC,
		EntityKey: entity,
		Fields:    copyFields(fields),
		Base:      copyU64(doc.VV),
		Valid:     true,
	}
	r.Outbox = append(r.Outbox, ev)
	r.accept(ev)
	return ev
}

// Push returns this replica's events the peer has not acknowledged.
func Push(r *Replica) []Event {
	if r == nil {
		return nil
	}
	var out []Event
	for _, ev := range r.Outbox {
		if ev.Seq > r.Acked {
			out = append(out, ev)
		}
	}
	return out
}

// Ack records that the peer has applied this replica's events through seq.
func Ack(r *Replica, seq uint64) {
	if r != nil && seq > r.Acked {
		r.Acked = seq
	}
}

// AppliedThrough is the highest contiguous sequence from origin that r has applied.
func AppliedThrough(r *Replica, origin string) uint64 {
	if r == nil || r.Next == nil {
		return 0
	}
	next := r.Next[origin]
	if next == 0 {
		return 0
	}
	return next - 1
}

// Recv accepts a batch. Invalid envelopes are rejected. Duplicates are ignored.
// A sequence gap is buffered until the missing event arrives.
func Recv(r *Replica, batch []Event) {
	if r == nil {
		return
	}
	r.ensure()
	for _, ev := range batch {
		r.accept(ev)
	}
}

func (r *Replica) accept(ev Event) {
	if !ev.Valid {
		r.Rejects++
		return
	}
	if _, ok := r.Inbox[ev.ID]; ok {
		return
	}
	if r.Buf[ev.Origin] == nil {
		r.Buf[ev.Origin] = map[uint64]Event{}
	}
	r.Buf[ev.Origin][ev.Seq] = ev
	r.drain(ev.Origin)
}

func (r *Replica) drain(origin string) {
	next := r.Next[origin]
	if next == 0 {
		next = 1
	}
	for {
		ev, ok := r.Buf[origin][next]
		if !ok {
			break
		}
		delete(r.Buf[origin], next)
		r.apply(ev)
		next++
	}
	r.Next[origin] = next
}

func (r *Replica) apply(ev Event) {
	if _, ok := r.Inbox[ev.ID]; ok {
		return
	}
	r.Inbox[ev.ID] = struct{}{}
	r.Effects++
	r.Applied = append(r.Applied, ev.ID)
	doc := r.Docs[ev.EntityKey]
	doc, found := applyFields(doc, ev)
	r.Docs[ev.EntityKey] = doc
	for i := range found {
		found[i].Entity = ev.EntityKey
		r.Conflicts = append(r.Conflicts, found[i])
	}
}

func copyFields(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func copyU64(in map[string]uint64) map[string]uint64 {
	out := make(map[string]uint64, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func itoa(n uint64) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
