//go:build integration

package bci_test

import (
	"context"
	"errors"
	"fmt"
	"github.com/IceTweak/golsl/internal/adapters/lslsink"
	"github.com/IceTweak/golsl/internal/adapters/lslsource"
	"github.com/IceTweak/golsl/internal/bci"
	"github.com/IceTweak/golsl/internal/dsp"
	"github.com/IceTweak/golsl/pkg/lsl"
	"math"
	"os"
	"testing"
	"time"
)

func TestPacedRealLSLRoundTrip(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	id := fmt.Sprintf("golsl-bci-test-%d", os.Getpid())
	info := lsl.Info{Name: id, SourceID: id, Type: "EEG", ChannelCount: 1, RateHz: 250, Synthetic: true, ChannelMetadata: []lsl.Channel{{Label: "Cz", Unit: "uV"}}}
	out, err := lsl.NewOutlet(info)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	in, full, err := lsl.Connect(ctx, lsl.Selector{SourceID: id})
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	output, err := lslsink.FeatureInfo(full, 125)
	if err != nil {
		t.Fatal(err)
	}
	featureOut, err := lsl.NewOutlet(output)
	if err != nil {
		t.Fatal(err)
	}
	defer featureOut.Close()
	featureIn, meta, err := lsl.Connect(ctx, lsl.Selector{SourceID: output.SourceID})
	if err != nil {
		t.Fatal(err)
	}
	defer featureIn.Close()
	if meta.Type != "BCIFeatures" || meta.ChannelMetadata[0].Unit != "µV²" || meta.ChannelMetadata[1].Label != "Cz:beta_power" {
		t.Fatal(meta)
	}
	source, err := lslsource.New(in, full)
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := bci.NewPool(8, 25, 1)
	window, _ := bci.NewWindow(500, 125, 1, 250, .25)
	spectrum, _ := dsp.NewSpectrum(500, 250)
	r := bci.Runner{Pool: pool, Window: window, Source: source, Sink: lslsink.Sink{Outlet: featureOut}, Queue: 4, Extract: func(w bci.WindowFrame) (bci.FeatureFrame, error) {
		a, b, err := spectrum.Power(w.Values)
		return bci.FeatureFrame{Powers: []float64{a, b}}, err
	}}
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()
	publisher := make(chan error, 1)
	start := lsl.LocalClock()
	go func() {
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()
		index := 0
		for {
			select {
			case <-ctx.Done():
				publisher <- ctx.Err()
				return
			case <-ticker.C:
				for range 5 {
					ts := start + float64(index)/250
					v := 3 * math.Sin(2*math.Pi*10*float64(index)/250)
					if err := out.Push([]float64{v}, ts); err != nil {
						publisher <- err
						return
					}
					index++
				}
			}
		}
	}()
	values := make([]float64, 2)
	ts, err := featureIn.Pull(ctx, values)
	cancel()
	runErr := <-done
	<-publisher
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(runErr, context.Canceled) {
		t.Fatal(runErr)
	}
	if math.Abs(values[0]-4.5) > 1e-8 || math.Abs(values[1]) > 1e-8 {
		t.Fatal(values)
	}
	if math.Abs(ts-(start+499.0/250)) > .1 {
		t.Fatal("mapped window end", ts, start)
	}
	if pool.Outstanding() != 0 {
		t.Fatal("leaked pool")
	}
}
