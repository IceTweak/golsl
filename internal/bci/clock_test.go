package bci

import (
	"testing"
	"time"
)

func TestClockMapping(t *testing.T) {
	now := time.Unix(100, 0)
	c := Clock{MaxAge: 15 * time.Second, MaxJump: .005}
	if _, _, err := c.Map(10, now); err == nil {
		t.Fatal("missing correction")
	}
	if reset, err := c.Update(.2, now); err != nil || reset {
		t.Fatal(reset, err)
	}
	mapped, _, err := c.Map(10, now)
	if err != nil || mapped != 10.2 {
		t.Fatal(mapped, err)
	}
	if _, _, err = c.Map(10, now.Add(16*time.Second)); err == nil {
		t.Fatal("stale")
	}
	if reset, err := c.Update(.3, now.Add(time.Second)); err != nil || !reset {
		t.Fatal("jump", err)
	}
}
