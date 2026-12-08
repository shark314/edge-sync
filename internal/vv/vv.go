// Package vv compares version vectors keyed by node id.
// A missing entry is zero. Two vectors are concurrent when neither dominates.
package vv

// Vector maps a node id (lowercase hex) to the highest origin sequence applied
// from that node.
type Vector map[string]uint64

// Relation is the result of comparing two version vectors.
type Relation int

const (
	Equal Relation = iota
	Before
	After
	Concurrent
)

// Compare returns how a relates to b.
// Before means a <= b and a != b. After means b <= a and a != b.
func Compare(a, b Vector) Relation {
	aLeq := dominates(b, a)
	bLeq := dominates(a, b)
	switch {
	case aLeq && bLeq:
		return Equal
	case aLeq:
		return Before
	case bLeq:
		return After
	default:
		return Concurrent
	}
}

// Merge returns a vector whose entry for each node is the max of a and b.
func Merge(a, b Vector) Vector {
	out := make(Vector, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		if v > out[k] {
			out[k] = v
		}
	}
	return out
}

// Clone returns a copy of v.
func Clone(v Vector) Vector {
	out := make(Vector, len(v))
	for k, n := range v {
		out[k] = n
	}
	return out
}

// dominates reports whether every entry of small is <= the matching entry of big.
func dominates(big, small Vector) bool {
	for node, seq := range small {
		if seq > big[node] {
			return false
		}
	}
	return true
}
