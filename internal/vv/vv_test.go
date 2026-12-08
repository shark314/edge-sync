package vv

import "testing"

func TestCompare(t *testing.T) {
	a := Vector{"aa": 1, "bb": 2}
	b := Vector{"aa": 1, "bb": 3}
	c := Vector{"aa": 2, "bb": 1}
	if Compare(a, a) != Equal {
		t.Fatal("equal")
	}
	if Compare(a, b) != Before {
		t.Fatal("before")
	}
	if Compare(b, a) != After {
		t.Fatal("after")
	}
	if Compare(b, c) != Concurrent {
		t.Fatal("concurrent")
	}
	if Compare(nil, Vector{}) != Equal {
		t.Fatal("empty vectors are equal")
	}
	if Compare(Vector{"aa": 1}, nil) != After {
		t.Fatal("value dominates empty")
	}
}

func TestMerge(t *testing.T) {
	got := Merge(Vector{"aa": 2, "bb": 1}, Vector{"bb": 4, "cc": 1})
	want := Vector{"aa": 2, "bb": 4, "cc": 1}
	if Compare(got, want) != Equal {
		t.Fatalf("got %#v", got)
	}
}
