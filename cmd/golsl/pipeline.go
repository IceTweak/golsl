package main

import (
	"context"
	"fmt"
	"github.com/IceTweak/golsl/internal/adapters/lslsink"
	"github.com/IceTweak/golsl/internal/adapters/lslsource"
	"github.com/IceTweak/golsl/internal/bci"
	"github.com/IceTweak/golsl/internal/dsp"
	"github.com/IceTweak/golsl/pkg/lsl"
	"io"
	"math"
)

func runPipeline(ctx context.Context, cfg config, status io.Writer) error {
	discovery, stop := context.WithTimeout(ctx, cfg.discovery)
	in, info, err := lsl.Connect(discovery, cfg.selector)
	stop()
	if err != nil {
		return err
	}
	defer in.Close()
	n, h, err := featureSamples(info.RateHz, cfg.window.Seconds(), cfg.featureHop.Seconds())
	if err != nil {
		return err
	}
	source, err := lslsource.New(in, info)
	if err != nil {
		return err
	}
	window, err := bci.NewWindow(n, h, info.ChannelCount, info.RateHz, .25)
	if err != nil {
		return err
	}
	spectrum, err := dsp.NewSpectrum(n, info.RateHz)
	if err != nil {
		return err
	}
	pool, err := bci.NewPool(8, 25, info.ChannelCount)
	if err != nil {
		return err
	}
	output, err := lslsink.FeatureInfoWithWindow(info, n, h)
	if err != nil {
		return err
	}
	outlet, err := lsl.NewOutlet(output)
	if err != nil {
		return err
	}
	defer outlet.Close()
	scratch := make([]float64, n)
	powers := make([]float64, 2*info.ChannelCount)
	runner := bci.Runner{Pool: pool, Window: window, Source: source, Sink: lslsink.Sink{Outlet: outlet}, Queue: 4, Extract: func(w bci.WindowFrame) (bci.FeatureFrame, error) {
		for ch := 0; ch < info.ChannelCount; ch++ {
			for i := range scratch {
				scratch[i] = w.Values[i*info.ChannelCount+ch]
			}
			a, b, err := spectrum.Power(scratch)
			if err != nil {
				return bci.FeatureFrame{}, err
			}
			powers[2*ch] = a
			powers[2*ch+1] = b
		}
		return bci.FeatureFrame{Powers: powers}, nil
	}}
	if _, err = fmt.Fprintf(status, "features source_id=%s\n", output.SourceID); err != nil {
		return err
	}
	return runner.Run(ctx)
}

// featureSamples checks bounds before converting floating point sample counts.
func featureSamples(rate, seconds, hop float64) (int, int, error) {
	n, h := rate*seconds, rate*hop
	limit := float64(int(^uint(0) >> 1))
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= 0 ||
		math.IsNaN(n) || math.IsInf(n, 0) || math.IsNaN(h) || math.IsInf(h, 0) ||
		n < 1 || h < 1 || h > n || n >= limit || h >= limit ||
		math.Abs(n-math.Round(n)) > 1e-9 || math.Abs(h-math.Round(h)) > 1e-9 {
		return 0, 0, fmt.Errorf("window and hop must be bounded positive integral samples at a finite positive rate")
	}
	return int(math.Round(n)), int(math.Round(h)), nil
}
