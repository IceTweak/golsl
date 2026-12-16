// Package bci implements the native-free, single-owner pipeline core.
package bci

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrOverload  = errors.New("pipeline capacity exhausted")
	ErrOwnership = errors.New("invalid chunk ownership")
	ErrInvalid   = errors.New("invalid signal data")
)

// Chunk is exclusively borrowed from a Pool. Slices must not survive Release.
type Chunk struct {
	Offset             float64
	Generation         uint64
	values, timestamps []float64
	count, channels    int
	pool               *Pool
	leased             bool
}

func (c *Chunk) SetCount(n int) error {
	if !c.leased {
		return ErrOwnership
	}
	if n < 1 || n > len(c.timestamps) {
		return ErrInvalid
	}
	c.count = n
	return nil
}
func (c *Chunk) Values() []float64              { return c.values[:c.count*c.channels] }
func (c *Chunk) Timestamps() []float64          { return c.timestamps[:c.count] }
func (c *Chunk) Buffer() ([]float64, []float64) { return c.values, c.timestamps }

type Pool struct {
	mu    sync.Mutex
	free  []*Chunk
	total int
}

func NewPool(k, b, c int) (*Pool, error) {
	if k < 1 || b < 1 || c < 1 || c > 128 || k > 1024 || b > 1000000 || int64(k)*int64(b)*int64(c+1) > 8*1024*1024 {
		return nil, fmt.Errorf("%w: pool bounds", ErrInvalid)
	}
	p := &Pool{total: k}
	for range k {
		p.free = append(p.free, &Chunk{values: make([]float64, b*c), timestamps: make([]float64, b), channels: c, pool: p})
	}
	return p, nil
}
func (p *Pool) Acquire() (*Chunk, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := len(p.free)
	if n == 0 {
		return nil, ErrOverload
	}
	c := p.free[n-1]
	p.free = p.free[:n-1]
	c.leased = true
	c.count = 0
	return c, nil
}
func (p *Pool) Release(c *Chunk) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if c == nil || c.pool != p || !c.leased {
		return ErrOwnership
	}
	c.leased = false
	c.count = 0
	p.free = append(p.free, c)
	return nil
}
func (p *Pool) Outstanding() int { p.mu.Lock(); defer p.mu.Unlock(); return p.total - len(p.free) }
