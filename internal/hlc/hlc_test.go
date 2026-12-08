package hlc

import "testing"

func TestTickMonotonic(t *testing.T) {
	var c Clock
	a := c.Tick(1_000)
	b := c.Tick(1_000)
	d := c.Tick(500)
	if !(a < b && b < d) {
		t.Fatalf("ticks not increasing: %d %d %d", a, b, d)
	}
	wall, logical := Decode(d)
	if wall != 1_000 || logical != 2 {
		t.Fatalf("wall=%d logical=%d", wall, logical)
	}
}

func TestTickAdvancesWall(t *testing.T) {
	var c Clock
	c.Tick(10)
	got := c.Tick(50)
	wall, logical := Decode(got)
	if wall != 50 || logical != 0 {
		t.Fatalf("wall=%d logical=%d", wall, logical)
	}
}

func TestReceiveMerges(t *testing.T) {
	var c Clock
	c.Tick(100)
	msg := Encode(100, 5)
	got, err := c.Receive(msg, 100, DefaultMaxSkew)
	if err != nil {
		t.Fatal(err)
	}
	wall, logical := Decode(got)
	if wall != 100 || logical != 6 {
		t.Fatalf("wall=%d logical=%d", wall, logical)
	}
}

func TestReceiveSkewDoesNotAdvance(t *testing.T) {
	var c Clock
	before := c.Tick(1_000)
	future := Encode(1_000+DefaultMaxSkew+1, 0)
	got, err := c.Receive(future, 1_000, DefaultMaxSkew)
	if err != ErrClockSkew {
		t.Fatalf("err=%v", err)
	}
	if got != before || c.Last() != before {
		t.Fatalf("clock moved: before=%d got=%d last=%d", before, got, c.Last())
	}
}

func TestRestoreNeverGoesBackward(t *testing.T) {
	var c Clock
	c.Restore(Encode(500, 3))
	issued := c.Tick(100)
	wall, logical := Decode(issued)
	if wall != 500 || logical != 4 {
		t.Fatalf("wall=%d logical=%d", wall, logical)
	}
	c.Restore(Encode(10, 0))
	if c.Last() < issued {
		t.Fatal("restore moved the clock backward")
	}
}

func TestLogicalOverflowBumpsWall(t *testing.T) {
	var c Clock
	c.Restore(Encode(8, maxLogical))
	got := c.Tick(8)
	wall, logical := Decode(got)
	if wall != 9 || logical != 0 {
		t.Fatalf("wall=%d logical=%d", wall, logical)
	}
}
