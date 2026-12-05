// Package bridge converts native LSL into bounded browser frames.
package bridge

import (
	"github.com/IceTweak/golsl/internal/metrics"
	"github.com/IceTweak/golsl/internal/window"
	"github.com/IceTweak/golsl/pkg/lsl"
)

type Frame struct {
	Stream        lsl.Info        `json:"stream"`
	WindowSeconds float64         `json:"window_seconds"`
	Metrics       metrics.Window  `json:"metrics"`
	Samples       []window.Sample `json:"samples"`
}

func newFrame(info lsl.Info, seconds float64, samples []window.Sample) (Frame, error) {
	stats, err := metrics.Compute(samples, info.ChannelCount)
	if err != nil {
		return Frame{}, err
	}
	// Reserve most of the WebSocket frame budget for sample values.
	points := min(len(samples), 129, 12000/info.ChannelCount+1)
	waveform := samples
	if len(samples) > points {
		waveform = make([]window.Sample, points)
		for i := range waveform {
			waveform[i] = samples[i*(len(samples)-1)/(points-1)]
		}
	}
	return Frame{Stream: info, WindowSeconds: seconds, Metrics: stats, Samples: waveform}, nil
}
