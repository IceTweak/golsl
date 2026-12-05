package bridge

import (
	"testing"

	"github.com/IceTweak/golsl/internal/window"
	"github.com/IceTweak/golsl/pkg/lsl"
)

func TestFrameKeepsFullMetricsAndBoundsWaveform(t *testing.T) {
	info := lsl.Info{ChannelCount: 8}
	samples := make([]window.Sample, 500)
	for i := range samples {
		samples[i] = window.Sample{Timestamp: 100 + float64(i)/250, Values: make([]float64, 8)}
	}
	samples[1].Values[0] = 99

	frame, err := newFrame(info, 2, samples)
	if err != nil {
		t.Fatal(err)
	}
	if frame.Metrics.Count != 500 || frame.Metrics.Channels[0].Max != 99 ||
		len(frame.Samples) >= len(samples) || frame.Samples[0].Timestamp != samples[0].Timestamp ||
		frame.Samples[len(frame.Samples)-1].Timestamp != samples[499].Timestamp {
		t.Fatalf("metrics=%+v, waveform points=%d", frame.Metrics, len(frame.Samples))
	}
}
