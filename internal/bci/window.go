package bci

import (
	"fmt"
	"math"
)

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

type WindowFrame struct {
	Values            []float64
	Start, End        float64
	Segment, Sequence uint64
}
type Window struct {
	n, h, c, fill, pos, since int
	rate, tolerance, last     float64
	ring, scratch, times      []float64
	Segment, sequence         uint64
}

func NewWindow(n, h, c int, rate, tolerance float64) (*Window, error) {
	if n < 4 || h < 1 || h > n || c < 1 || c > 128 || n > 1000000 || int64(n)*int64(c) > 4000000 || !finite(rate) || rate <= 60 || !finite(tolerance) || tolerance < 0 || tolerance >= .5 {
		return nil, fmt.Errorf("%w: window configuration", ErrInvalid)
	}
	return &Window{n: n, h: h, c: c, rate: rate, tolerance: tolerance, ring: make([]float64, n*c), scratch: make([]float64, n*c), times: make([]float64, n)}, nil
}
func (w *Window) Reset() { w.fill = 0; w.pos = 0; w.since = 0; w.last = 0; w.Segment++ }
func (w *Window) Append(v, ts []float64, emit func(WindowFrame) error) error {
	if len(ts) == 0 || len(v) != len(ts)*w.c {
		return ErrInvalid
	}
	for _, x := range v {
		if !finite(x) {
			return ErrInvalid
		}
	}
	for _, x := range ts {
		if !finite(x) || x <= 0 {
			return ErrInvalid
		}
	}
	for i, t := range ts {
		if w.last != 0 && math.Abs((t-w.last)*w.rate-1) > w.tolerance {
			w.Reset()
		}
		w.last = t
		copy(w.ring[w.pos*w.c:], v[i*w.c:(i+1)*w.c])
		w.times[w.pos] = t
		w.pos = (w.pos + 1) % w.n
		if w.fill < w.n {
			w.fill++
			if w.fill < w.n {
				continue
			}
		} else {
			w.since++
			if w.since < w.h {
				continue
			}
		}
		w.since = 0
		for j := 0; j < w.n; j++ {
			copy(w.scratch[j*w.c:], w.ring[((w.pos+j)%w.n)*w.c:((w.pos+j)%w.n+1)*w.c])
		}
		w.sequence++
		if err := emit(WindowFrame{Values: w.scratch, Start: w.times[w.pos], End: t, Segment: w.Segment, Sequence: w.sequence}); err != nil {
			return err
		}
	}
	return nil
}
