package bci

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

type fixtureSource struct{ calls int }

func (s *fixtureSource) Read(_ context.Context, c *Chunk) error {
	if s.calls > 0 {
		return io.EOF
	}
	s.calls++
	v, ts := c.Buffer()
	for i := range ts {
		ts[i] = 1 + float64(i)/100
		v[i] = float64(i)
	}
	return c.SetCount(len(ts))
}

type collectSink struct {
	frames []FeatureFrame
	fail   error
}

func (s *collectSink) Write(_ context.Context, f FeatureFrame) error {
	s.frames = append(s.frames, f)
	return s.fail
}
func TestRunnerReleasesOnFailure(t *testing.T) {
	p, _ := NewPool(2, 4, 1)
	w, _ := NewWindow(4, 2, 1, 100, .25)
	sink := &collectSink{fail: ErrInvalid}
	r := Runner{Pool: p, Window: w, Source: &fixtureSource{}, Sink: sink, Queue: 2, Extract: func(f WindowFrame) (FeatureFrame, error) {
		return FeatureFrame{Powers: []float64{1, 2}, RawEnd: f.End}, nil
	}}
	err := r.Run(context.Background())
	if !errors.Is(err, ErrInvalid) || p.Outstanding() != 0 {
		t.Fatal(err, p.Outstanding())
	}
}
func TestRunnerEOF(t *testing.T) {
	p, _ := NewPool(2, 4, 1)
	w, _ := NewWindow(4, 2, 1, 100, .25)
	sink := &collectSink{}
	r := Runner{Pool: p, Window: w, Source: &fixtureSource{}, Sink: sink, Queue: 2, Extract: func(f WindowFrame) (FeatureFrame, error) {
		return FeatureFrame{Powers: []float64{1, 2}, RawEnd: f.End}, nil
	}}
	if err := r.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(sink.frames) != 1 || p.Outstanding() != 0 {
		t.Fatal("lost output or slot")
	}
}

type endlessSource struct{ index int }

func (s *endlessSource) Read(ctx context.Context, c *Chunk) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	v, ts := c.Buffer()
	for i := range ts {
		s.index++
		ts[i] = 1 + float64(s.index)/100
		v[i] = 1
	}
	return c.SetCount(len(ts))
}

type cancellationSink struct{}

func (cancellationSink) Write(ctx context.Context, _ FeatureFrame) error {
	<-ctx.Done()
	return ctx.Err()
}
func TestRunnerRequiredSinkOverload(t *testing.T) {
	p, _ := NewPool(8, 4, 1)
	w, _ := NewWindow(4, 1, 1, 100, .25)
	r := Runner{Pool: p, Window: w, Source: &endlessSource{}, Sink: cancellationSink{}, Queue: 1, Extract: func(w WindowFrame) (FeatureFrame, error) { return FeatureFrame{Powers: []float64{1}}, nil }}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := r.Run(ctx); !errors.Is(err, ErrOverload) {
		t.Fatal(err)
	}
	if p.Outstanding() != 0 {
		t.Fatal("slots leaked")
	}
}
