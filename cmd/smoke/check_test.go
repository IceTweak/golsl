package main

import (
	"math"
	"testing"

	"github.com/IceTweak/golsl/internal/bridge"
	"github.com/IceTweak/golsl/internal/metrics"
	"github.com/IceTweak/golsl/internal/window"
	"github.com/IceTweak/golsl/pkg/lsl"
)

func TestCheckFrameRejectsNonfiniteStatistics(t *testing.T) {
	frame := bridge.Frame{
		Stream: lsl.Info{Name: "EEG", UID: "id", ChannelCount: 1,
			ChannelMetadata: []lsl.Channel{{Label: "Fp1"}}},
		WindowSeconds: 2,
		Metrics: metrics.Window{Count: 1, FirstTimestamp: 9, LastTimestamp: 9,
			Channels: []metrics.Channel{{RMS: 2, Min: 2, Max: 2}}},
		Samples: []window.Sample{{Timestamp: 9, Values: []float64{2}}},
	}
	if err := checkFrame(frame); err != nil {
		t.Fatal(err)
	}
	frame.Metrics.Channels[0].RMS = math.Inf(1)
	if err := checkFrame(frame); err == nil {
		t.Fatal("accepted nonfinite RMS")
	}
}
