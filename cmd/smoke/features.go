package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/IceTweak/golsl/pkg/lsl"
)

func featureSource() lsl.Info {
	id := fmt.Sprintf("golsl-smoke-%d-%d", os.Getpid(), time.Now().UnixNano())
	return lsl.Info{Name: id, SourceID: id, Type: "EEG", ChannelCount: 2, RateHz: 250, Synthetic: true,
		ChannelMetadata: []lsl.Channel{{Label: "Cz", Unit: "uV", Type: "EEG"}, {Label: "Pz", Unit: "uV", Type: "EEG"}}}
}

func runFeatures(ctx context.Context, binary string) (err error) {
	source := featureSource()
	out, err := lsl.NewOutlet(source)
	if err != nil {
		return fmt.Errorf("create paced source: %w", err)
	}
	defer out.Close()
	id, stop, err := startFeatures(ctx, binary, source.SourceID)
	if stop != nil {
		defer func() { err = errors.Join(err, stop()) }()
	}
	if err != nil {
		return err
	}
	// Resolve the ID reported by the real CLI, never a locally predicted ID.
	in, meta, err := lsl.Connect(ctx, lsl.Selector{SourceID: id})
	if err != nil {
		return fmt.Errorf("connect feature outlet %q: %w", id, err)
	}
	defer in.Close()
	if err := checkFeatureInfo(meta, id); err != nil {
		return err
	}
	start := lsl.LocalClock()
	publishCtx, cancel := context.WithCancel(ctx)
	published := make(chan error, 1)
	go func() { published <- publishFeatures(publishCtx, out, start) }()
	defer func() {
		cancel()
		if publishErr := <-published; publishErr != nil && !errors.Is(publishErr, context.Canceled) && !errors.Is(publishErr, context.DeadlineExceeded) {
			err = errors.Join(err, publishErr)
		}
	}()
	previous := 0.0
	values := make([]float64, 4)
	for i := range 4 {
		stamp, err := in.Pull(ctx, values)
		if err != nil {
			return fmt.Errorf("pull feature %d: %w", i, err)
		}
		if err := checkFeatureSample(values, stamp, previous); err != nil {
			return err
		}
		if stamp < start+1.9 || stamp > lsl.LocalClock()+.25 {
			return fmt.Errorf("feature timestamp %g outside mapped window-end bounds (start %g)", stamp, start)
		}
		previous = stamp
	}
	fmt.Println("Features OK: 4 frames, channel/band order, absolute powers, metadata, 0.5s cadence")
	return nil
}

// As in the real integration publisher, emit five samples every 20ms with
// timestamps on the exact 250Hz source clock, independent of scheduler jitter.
func publishFeatures(ctx context.Context, out *lsl.Outlet, start float64) error {
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	index := 0
	values := make([]float64, 2)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			for range 5 {
				phase := 2 * math.Pi * float64(index) / 250
				values[0] = 3*math.Sin(10*phase) + 5*math.Sin(20*phase)
				values[1] = 7*math.Sin(10*phase) + 2*math.Sin(20*phase)
				if err := out.Push(values, start+float64(index)/250); err != nil {
					return err
				}
				index++
			}
		}
	}
}
