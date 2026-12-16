package bci

import (
	"context"
	"errors"
	"fmt"
	"io"
)

type FeatureFrame struct {
	Schema                             int
	Segment, Sequence, ClockGeneration uint64
	RawStart, RawEnd, MappedEnd        float64
	Powers                             []float64
}
type Source interface {
	Read(context.Context, *Chunk) error
}
type Sink interface {
	Write(context.Context, FeatureFrame) error
}
type Runner struct {
	Pool    *Pool
	Window  *Window
	Source  Source
	Sink    Sink
	Queue   int
	Extract func(WindowFrame) (FeatureFrame, error)
}

// Run transfers each raw chunk from acquisition to compute and returns it exactly
// once. Feature payloads are copied before transfer to the required sink worker.
// Native sinks must return from Write for Run to join; use a process watchdog.
func (r *Runner) Run(ctx context.Context) error {
	if r.Pool == nil || r.Window == nil || r.Source == nil || r.Sink == nil || r.Extract == nil || r.Queue < 1 || r.Queue > 1024 {
		return ErrInvalid
	}
	work, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	chunks := make(chan *Chunk, r.Queue)
	frames := make(chan FeatureFrame, r.Queue)
	results := make(chan error, 3)
	report := func(err error) {
		if err != nil {
			cancel(err)
		}
		results <- err
	}
	go func() {
		defer close(chunks)
		for {
			if err := work.Err(); err != nil {
				report(err)
				return
			}
			c, err := r.Pool.Acquire()
			if err != nil {
				report(err)
				return
			}
			err = r.Source.Read(work, c)
			if err != nil {
				release := r.Pool.Release(c)
				if errors.Is(err, io.EOF) {
					err = nil
				}
				report(errors.Join(err, release))
				return
			}
			select {
			case chunks <- c:
			default:
				report(errors.Join(ErrOverload, r.Pool.Release(c)))
				return
			}
		}
	}()
	go func() {
		defer close(frames)
		var failure error
		var generation uint64
		var lastMapped float64
		for c := range chunks {
			if failure == nil && work.Err() == nil {
				if generation != 0 && generation != c.Generation {
					r.Window.Reset()
				}
				generation = c.Generation
				failure = r.Window.Append(c.Values(), c.Timestamps(), func(w WindowFrame) error {
					f, err := r.Extract(w)
					if err != nil {
						return err
					}
					f.MappedEnd = w.End + c.Offset
					if !finite(f.MappedEnd) || f.MappedEnd <= 0 || f.MappedEnd <= lastMapped {
						return fmt.Errorf("%w: mapped timestamp regression", ErrInvalid)
					}
					lastMapped = f.MappedEnd
					f.ClockGeneration = c.Generation
					f.Schema = 1
					f.RawStart = w.Start
					f.RawEnd = w.End
					f.Segment = w.Segment
					f.Sequence = w.Sequence
					f.Powers = append([]float64(nil), f.Powers...)
					select {
					case frames <- f:
						return nil
					default:
						return fmt.Errorf("%w: required sink", ErrOverload)
					}
				})
			}
			failure = errors.Join(failure, r.Pool.Release(c))
			if failure != nil {
				cancel(failure)
			}
		}
		report(failure)
	}()
	go func() {
		var failure error
		for f := range frames {
			if failure == nil && work.Err() == nil {
				failure = r.Sink.Write(work, f)
				if failure != nil {
					cancel(failure)
				}
			}
		}
		report(failure)
	}()
	var first error
	for range 3 {
		err := <-results
		if err != nil {
			first = errors.Join(first, err)
		}
	}
	if first != nil {
		return first
	}
	return context.Cause(work)
}
