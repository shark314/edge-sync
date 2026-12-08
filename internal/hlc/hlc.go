// Package hlc is a hybrid logical clock.
// The wire value is uint64: wall milliseconds in the high 48 bits and a
// logical counter in the low 16 bits. HLC orders events for display and
// last-write-wins. It does not detect concurrency.
package hlc

import "errors"

const (
	// DefaultMaxSkew is the protocol default of 10 minutes.
	DefaultMaxSkew uint64 = 10 * 60 * 1000
	logicalMask    uint64 = 0xffff
	maxLogical     uint16 = 0xffff
)

// ErrClockSkew means a received timestamp is too far in the future.
var ErrClockSkew = errors.New("clock skew")

// Clock is one node's hybrid logical clock. The zero Clock is ready to use.
type Clock struct {
	wall    uint64
	logical uint16
}

// Encode packs a wall millisecond time and a logical counter.
func Encode(wall uint64, logical uint16) uint64 {
	return (wall << 16) | uint64(logical)
}

// Decode splits a packed HLC value.
func Decode(v uint64) (wall uint64, logical uint16) {
	return v >> 16, uint16(v & logicalMask)
}

// Restore loads the last issued value. A later Tick never returns a lower value.
func (c *Clock) Restore(packed uint64) {
	wall, logical := Decode(packed)
	if wall > c.wall || (wall == c.wall && logical > c.logical) {
		c.wall = wall
		c.logical = logical
	}
}

// Last returns the last issued packed value.
func (c *Clock) Last() uint64 {
	return Encode(c.wall, c.logical)
}

// Tick issues a timestamp for a local event.
func (c *Clock) Tick(nowMs uint64) uint64 {
	c.advance(nowMs, 0)
	return c.Last()
}

// Observe merges a received timestamp that has already passed the skew check.
// Callers that need skew rejection use Receive.
func (c *Clock) Observe(msg, nowMs uint64) uint64 {
	msgWall, msgLogical := Decode(msg)
	wall := c.wall
	if msgWall > wall {
		wall = msgWall
	}
	if nowMs > wall {
		wall = nowMs
	}
	switch {
	case wall == c.wall && wall == msgWall:
		c.wall = wall
		c.setLogical(maxU16(c.logical, msgLogical) + 1)
	case wall == c.wall:
		c.wall = wall
		c.setLogical(c.logical + 1)
	case wall == msgWall:
		c.wall = wall
		c.setLogical(msgLogical + 1)
	default:
		c.wall = wall
		c.logical = 0
	}
	return c.Last()
}

// Receive rejects a message whose wall clock is more than maxSkew ahead of now.
// A rejected message does not move the clock.
func (c *Clock) Receive(msg, nowMs, maxSkew uint64) (uint64, error) {
	msgWall, _ := Decode(msg)
	if msgWall > nowMs && msgWall-nowMs > maxSkew {
		return c.Last(), ErrClockSkew
	}
	return c.Observe(msg, nowMs), nil
}

func (c *Clock) advance(nowMs uint64, extra uint16) {
	if nowMs > c.wall {
		c.wall = nowMs
		c.logical = extra
		return
	}
	c.setLogical(c.logical + 1 + extra)
}

func (c *Clock) setLogical(next uint16) {
	if c.logical == maxLogical {
		c.wall++
		c.logical = 0
		return
	}
	c.logical = next
}

func maxU16(a, b uint16) uint16 {
	if a > b {
		return a
	}
	return b
}
