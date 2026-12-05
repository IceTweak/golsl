package main

import (
	"fmt"
	"math"

	"github.com/IceTweak/golsl/internal/bridge"
)

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func checkFrame(frame bridge.Frame) error {
	stream, stats := frame.Stream, frame.Metrics
	channels := stream.ChannelCount
	if stream.Name == "" || stream.UID == "" || channels < 1 || len(stream.ChannelMetadata) != channels ||
		len(stats.Channels) != channels || len(frame.Samples) == 0 || stats.Count < len(frame.Samples) {
		return fmt.Errorf("invalid stream, metrics, or waveform shape")
	}
	span := stats.LastTimestamp - stats.FirstTimestamp
	if !finite(frame.WindowSeconds) || frame.WindowSeconds <= 0 || !finite(span) ||
		!finite(stats.FirstTimestamp) || span < 0 || span > frame.WindowSeconds+1e-6 ||
		!finite(stats.RateHz) || stats.RateHz < 0 {
		return fmt.Errorf("invalid window timestamps or rate")
	}
	for i, channel := range stats.Channels {
		for _, value := range []float64{channel.Mean, channel.RMS, channel.Std, channel.Min, channel.Max, channel.PeakToPeak} {
			if !finite(value) {
				return fmt.Errorf("channel %d has nonfinite metrics", i)
			}
		}
		if channel.RMS < 0 || channel.Std < 0 || channel.Max < channel.Min || channel.PeakToPeak < 0 {
			return fmt.Errorf("channel %d has inconsistent metrics", i)
		}
	}
	previous := stats.FirstTimestamp
	for _, sample := range frame.Samples {
		if len(sample.Values) != channels || !finite(sample.Timestamp) || sample.Timestamp < previous ||
			sample.Timestamp > stats.LastTimestamp {
			return fmt.Errorf("invalid waveform sample shape or timestamp order")
		}
		for _, value := range sample.Values {
			if !finite(value) {
				return fmt.Errorf("waveform has nonfinite values")
			}
		}
		previous = sample.Timestamp
	}
	if frame.Samples[0].Timestamp != stats.FirstTimestamp || previous != stats.LastTimestamp {
		return fmt.Errorf("waveform endpoints differ from window")
	}
	return nil
}
