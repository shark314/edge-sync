// Package conflict applies a declared per-field policy.
package conflict

// Kind is how one field treats a concurrent write.
type Kind string

const (
	// Merge keeps disjoint field updates. The same field changed on both
	// sides is queued so neither value is dropped.
	Merge Kind = "merge"
	// LWW keeps the value with the greater hybrid clock.
	LWW Kind = "lww"
	// Manual keeps the local value and records both sides for review.
	Manual Kind = "manual"
)

// Policy is the declared rule for an inventory.part field.
func Policy(field string) Kind {
	switch field {
	case "qty":
		return LWW
	case "note":
		return Manual
	default:
		return Merge
	}
}

// Field is one stored value and the write that produced it.
type Field struct {
	Value  string
	HLC    uint64
	Origin string
	Seq    uint64
}

// Doc is one entity.
type Doc struct {
	Fields map[string]Field
	VV     map[string]uint64
}

// Event is a remote or local change.
type Event struct {
	Origin string
	Seq    uint64
	HLC    uint64
	Fields map[string]string
	Base   map[string]uint64
}

// Conflict is one field that policy refused to overwrite silently.
type Conflict struct {
	Field  string
	Local  string
	Remote string
	Policy Kind
}

// Apply merges ev into doc. A field the receiver has not changed since ev.Base
// takes the remote value. A field both sides changed follows Policy.
func Apply(doc Doc, ev Event) (Doc, []Conflict) {
	if doc.Fields == nil {
		doc.Fields = map[string]Field{}
	}
	if doc.VV == nil {
		doc.VV = map[string]uint64{}
	}
	base := ev.Base
	if base == nil {
		base = map[string]uint64{}
	}
	var found []Conflict
	for name, remote := range ev.Fields {
		local, exists := doc.Fields[name]
		if !exists || local.Seq <= base[local.Origin] {
			doc.Fields[name] = Field{Value: remote, HLC: ev.HLC, Origin: ev.Origin, Seq: ev.Seq}
			continue
		}
		switch Policy(name) {
		case LWW:
			if ev.HLC > local.HLC || (ev.HLC == local.HLC && ev.Origin > local.Origin) {
				doc.Fields[name] = Field{Value: remote, HLC: ev.HLC, Origin: ev.Origin, Seq: ev.Seq}
			}
		case Manual:
			found = append(found, Conflict{Field: name, Local: local.Value, Remote: remote, Policy: Manual})
		default:
			if local.Value != remote {
				found = append(found, Conflict{Field: name, Local: local.Value, Remote: remote, Policy: Merge})
			}
		}
	}
	for node, seq := range base {
		if seq > doc.VV[node] {
			doc.VV[node] = seq
		}
	}
	if ev.Seq > doc.VV[ev.Origin] {
		doc.VV[ev.Origin] = ev.Seq
	}
	return doc, found
}
