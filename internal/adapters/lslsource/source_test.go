package lslsource

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/IceTweak/golsl/internal/bci"
	"github.com/IceTweak/golsl/pkg/lsl"
)

func TestReadChunkClockFreshnessAtCompletion(t *testing.T) {
	for _, elapsed := range []time.Duration{time.Second, 15 * time.Second, 15*time.Second + time.Nanosecond} {
		t.Run(elapsed.String(), func(t *testing.T) {
			now := time.Unix(100, 0)
			s := &Source{scales: []float64{1}, clock: bci.Clock{MaxAge: 15 * time.Second, MaxJump: .005}}
			if _, err := s.clock.Update(.001, now); err != nil {
				t.Fatal(err)
			}
			pool, err := bci.NewPool(1, 1, 1)
			if err != nil {
				t.Fatal(err)
			}
			c, err := pool.Acquire()
			if err != nil {
				t.Fatal(err)
			}
			c.Offset, c.Generation = 42, 99
			pull := func(context.Context, []float64) (float64, error) {
				now = now.Add(elapsed)
				return 100, nil
			}
			err = s.readChunk(context.Background(), c, pull, func() time.Time { return now })
			if elapsed > s.clock.MaxAge {
				if !errors.Is(err, bci.ErrInvalid) || !strings.Contains(err.Error(), "stale clock mapping") {
					t.Fatalf("expected explicit stale mapping error after acquisition, got %v", err)
				}
				if c.Offset != 42 || c.Generation != 99 || len(c.Timestamps()) != 0 {
					t.Fatal("stale acquisition published snapshot or sample count")
				}
			} else if err != nil || c.Offset != .001 || c.Generation != 1 || len(c.Timestamps()) != 1 {
				t.Fatalf("fresh acquisition not published: %+v, %v", c, err)
			}
		})
	}
}

func TestUnits(t *testing.T) {
	info := lsl.Info{ChannelCount: 1, RateHz: 250, ChannelMetadata: []lsl.Channel{{Label: "X", Unit: "V"}}}
	s, err := New(nil, info)
	if err != nil || s.scales[0] != 1e6 {
		t.Fatal(err)
	}
	info.ChannelMetadata[0].Unit = "unknown"
	if _, err = New(nil, info); err == nil {
		t.Fatal("unknown units")
	}
}

func TestReadChunkPreservesCancellation(t *testing.T) {
	for _, cancelOnPull := range []int{1, 2} {
		name := "first pull"
		if cancelOnPull == 2 {
			name = "partial chunk"
		}
		t.Run(name, func(t *testing.T) {
			now := time.Unix(100, 0)
			s := &Source{scales: []float64{1}, clock: bci.Clock{MaxAge: 15 * time.Second, MaxJump: .005}}
			if _, err := s.clock.Update(.001, now); err != nil {
				t.Fatal(err)
			}
			pool, err := bci.NewPool(1, 2, 1)
			if err != nil {
				t.Fatal(err)
			}
			c, err := pool.Acquire()
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			pull := func(pullCtx context.Context, _ []float64) (float64, error) {
				calls++
				if calls == cancelOnPull {
					cancel()
					now = now.Add(16 * time.Second)
					return 0, pullCtx.Err()
				}
				return 100, nil
			}
			err = s.readChunk(ctx, c, pull, func() time.Time { return now })
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("expected cancellation before stale mapping error, got %v", err)
			}
			if c.Offset != 0 || c.Generation != 0 || len(c.Timestamps()) != 0 {
				t.Fatal("canceled acquisition published snapshot or sample count")
			}
		})
	}
}
