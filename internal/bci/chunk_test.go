package bci

import (
	"errors"
	"testing"
)

func TestPoolOwnership(t *testing.T) {
	p, err := NewPool(1, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	c, err := p.Acquire()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.Acquire(); !errors.Is(err, ErrOverload) {
		t.Fatal(err)
	}
	if err = c.SetCount(2); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 4 || len(c.Timestamps()) != 2 {
		t.Fatal("partial shape")
	}
	if err = p.Release(c); err != nil {
		t.Fatal(err)
	}
	if err = p.Release(c); !errors.Is(err, ErrOwnership) {
		t.Fatal(err)
	}
	if p.Outstanding() != 0 {
		t.Fatal("leak")
	}
}
func TestChunkBounds(t *testing.T) {
	for _, v := range [][3]int{{0, 1, 1}, {1, 0, 1}, {1, 1, 0}, {1000000, 1000000, 128}} {
		if _, err := NewPool(v[0], v[1], v[2]); err == nil {
			t.Fatal(v)
		}
	}
}
