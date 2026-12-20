package bci

import (
	"fmt"
	"math"
	"time"
)

type Clock struct {
	MaxAge     time.Duration
	MaxJump    float64
	offset     float64
	measured   time.Time
	Generation uint64
}

func (c *Clock) Update(offset float64, now time.Time) (bool, error) {
	if !finite(offset) || now.IsZero() || c.MaxAge <= 0 || !finite(c.MaxJump) || c.MaxJump <= 0 {
		return false, ErrInvalid
	}
	reset := !c.measured.IsZero() && (math.Abs(offset-c.offset) > c.MaxJump || now.Sub(c.measured) > c.MaxAge)
	if c.measured.IsZero() || reset {
		c.Generation++
	}
	c.offset = offset
	c.measured = now
	return reset, nil
}
func (c *Clock) Map(raw float64, now time.Time) (float64, time.Duration, error) {
	age := now.Sub(c.measured)
	if c.measured.IsZero() || age < 0 || age > c.MaxAge {
		return 0, age, fmt.Errorf("%w: stale clock mapping", ErrInvalid)
	}
	mapped := raw + c.offset
	if !finite(raw) || !finite(mapped) || mapped <= 0 {
		return 0, age, ErrInvalid
	}
	return mapped, age, nil
}

// Snapshot copies the mapping without inventing a raw timestamp.
func (c *Clock) Snapshot(now time.Time) (float64, uint64, time.Duration, error) {
	age := now.Sub(c.measured)
	if c.measured.IsZero() || age < 0 || age > c.MaxAge {
		return 0, 0, age, fmt.Errorf("%w: stale clock mapping", ErrInvalid)
	}
	return c.offset, c.Generation, age, nil
}
