//go:build integration

package lsl_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/IceTweak/golsl/pkg/lsl"
)

func TestNativeRoundTrip(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	identifier := fmt.Sprintf("golsl-test-%d", time.Now().UnixNano())
	info := lsl.Info{
		Name: identifier + ` 'live' "EEG"`, Type: "EEG", SourceID: identifier,
		ChannelCount: 2, RateHz: 250, Synthetic: true,
		ChannelMetadata: []lsl.Channel{{Label: "Fp1", Unit: "uV", Type: "EEG"}, {Label: "Fp2", Unit: "uV", Type: "EEG"}},
	}
	out, err := lsl.NewOutlet(info)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()

	for _, selector := range []lsl.Selector{{SourceID: info.SourceID}, {Name: info.Name, Type: info.Type}} {
		in, got, err := lsl.Connect(ctx, selector)
		if err != nil {
			t.Fatal(err)
		}
		defer in.Close()
		if got.SourceID != info.SourceID || got.UID == "" || !got.Synthetic ||
			got.RateHz != 250 || got.ChannelMetadata[1] != info.ChannelMetadata[1] {
			t.Fatalf("unexpected metadata: %+v", got)
		}
		stamp := lsl.LocalClock()
		if err := out.Push([]float64{1.25, -2.5}, stamp); err != nil {
			t.Fatal(err)
		}
		values := make([]float64, 2)
		pulled, err := in.Pull(ctx, values)
		if err != nil || pulled != stamp || values[0] != 1.25 || values[1] != -2.5 {
			t.Fatalf("pull: timestamp %v want %v, values %v, error %v", pulled, stamp, values, err)
		}
		if correction, err := in.TimeCorrection(ctx); err != nil || math.IsNaN(correction) || math.IsInf(correction, 0) {
			t.Fatalf("clock correction: %v, %v", correction, err)
		}

		short, stop := context.WithTimeout(ctx, 40*time.Millisecond)
		_, err = in.Pull(short, values)
		stop()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("empty pull: %v", err)
		}
		in.Close()
	}

	duplicate, err := lsl.NewOutlet(info)
	if err != nil {
		t.Fatal(err)
	}
	defer duplicate.Close()
	for _, selector := range []lsl.Selector{{SourceID: info.SourceID}, {Name: info.Name, Type: info.Type}} {
		in, _, err := lsl.Connect(ctx, selector)
		if in != nil {
			in.Close()
		}
		if !errors.Is(err, lsl.ErrAmbiguous) {
			t.Fatalf("duplicate selection: %v", err)
		}
	}
}

func TestNativeDiscoveryCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	timer := time.AfterFunc(50*time.Millisecond, cancel)
	defer timer.Stop()
	defer cancel()
	start := time.Now()
	in, _, err := lsl.Connect(ctx, lsl.Selector{SourceID: fmt.Sprintf("missing-%d", start.UnixNano())})
	if in != nil {
		in.Close()
	}
	if !errors.Is(err, context.Canceled) || time.Since(start) > time.Second {
		t.Fatalf("cancel discovery after %v: %v", time.Since(start), err)
	}
}
