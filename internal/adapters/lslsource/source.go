// Package lslsource owns native acquisition and explicit remote-to-local mapping.
package lslsource

import (
	"context"
	"errors"
	"fmt"
	"github.com/IceTweak/golsl/internal/bci"
	"github.com/IceTweak/golsl/pkg/lsl"
	"time"
)

type Source struct {
	in      *lsl.Inlet
	scales  []float64
	clock   bci.Clock
	refresh time.Time
}

func New(in *lsl.Inlet, info lsl.Info) (*Source, error) {
	if info.ChannelCount < 1 || info.ChannelCount > 128 || info.RateHz <= 60 || len(info.ChannelMetadata) != info.ChannelCount {
		return nil, bci.ErrInvalid
	}
	s := &Source{in: in, clock: bci.Clock{MaxAge: 15 * time.Second, MaxJump: .005}}
	for _, ch := range info.ChannelMetadata {
		var scale float64
		switch ch.Unit {
		case "V":
			scale = 1e6
		case "mV":
			scale = 1e3
		case "uV", "µV":
			scale = 1
		default:
			return nil, fmt.Errorf("unknown input unit %q", ch.Unit)
		}
		s.scales = append(s.scales, scale)
	}
	return s, nil
}
func (s *Source) Read(ctx context.Context, c *bci.Chunk) error {
	if s.in == nil {
		return bci.ErrInvalid
	}
	now := time.Now()
	if s.refresh.IsZero() || now.Sub(s.refresh) >= 5*time.Second {
		correction, stop := context.WithTimeout(ctx, 2*time.Second)
		offset, err := s.in.TimeCorrection(correction)
		stop()
		if err != nil {
			return err
		}
		if _, err = s.clock.Update(offset, time.Now()); err != nil {
			return err
		}
		s.refresh = time.Now()
	}
	return s.readChunk(ctx, c, s.in.Pull, time.Now)
}

func (s *Source) readChunk(ctx context.Context, c *bci.Chunk, pull func(context.Context, []float64) (float64, error), now func() time.Time) error {
	_, _, _, err := s.clock.Snapshot(now())
	if err != nil {
		return err
	}
	values, ts := c.Buffer()
	channels := len(s.scales)
	count := 0

	// First sample has the session deadline; only a nonempty partial chunk gets
	// the 100 ms flush deadline.
	t, err := pull(ctx, values[:channels])
	if err != nil {
		return err
	}
	ts[0] = t
	count = 1
	for ch, scale := range s.scales {
		values[ch] *= scale
	}
	readCtx, stop := context.WithTimeout(ctx, 100*time.Millisecond)
	defer stop()
	for i := 1; i < len(ts); i++ {
		t, err := pull(readCtx, values[i*channels:(i+1)*channels])
		if err != nil {
			if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
				break
			}
			return err
		}
		ts[i] = t
		count++
		for ch, scale := range s.scales {
			values[i*channels+ch] *= scale
		}
	}
	// Acquisition can outlive the mapping, especially while waiting for the
	// first sample. Publish the snapshot only if it is still fresh at completion.
	offset, generation, _, err := s.clock.Snapshot(now())
	if err != nil {
		return err
	}
	c.Offset = offset
	c.Generation = generation
	return c.SetCount(count)
}
