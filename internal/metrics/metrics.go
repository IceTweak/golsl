// Package metrics computes finite population statistics over a sample window.
package metrics

import (
	"fmt"
	"github.com/IceTweak/golsl/internal/window"
	"math"
)

type Channel struct {
	Mean       float64 `json:"mean"`
	RMS        float64 `json:"rms"`
	Std        float64 `json:"std"`
	Min        float64 `json:"min"`
	Max        float64 `json:"max"`
	PeakToPeak float64 `json:"peak_to_peak"`
}
type Window struct {
	Count          int       `json:"count"`
	FirstTimestamp float64   `json:"first_timestamp"`
	LastTimestamp  float64   `json:"last_timestamp"`
	RateHz         float64   `json:"rate_hz"`
	Channels       []Channel `json:"channels"`
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func Compute(samples []window.Sample, channels int) (Window, error) {
	if channels < 1 || channels > 256 {
		return Window{}, fmt.Errorf("invalid channel count")
	}
	result := Window{Count: len(samples), Channels: make([]Channel, channels)}
	if len(samples) == 0 {
		return result, nil
	}
	for i, s := range samples {
		if len(s.Values) != channels || !finite(s.Timestamp) {
			return Window{}, fmt.Errorf("invalid sample %d", i)
		}
		if i > 0 && s.Timestamp < samples[i-1].Timestamp {
			return Window{}, fmt.Errorf("timestamps out of order")
		}
		for _, v := range s.Values {
			if !finite(v) {
				return Window{}, fmt.Errorf("nonfinite sample")
			}
		}
	}
	result.FirstTimestamp = samples[0].Timestamp
	result.LastTimestamp = samples[len(samples)-1].Timestamp
	if span := result.LastTimestamp - result.FirstTimestamp; span > 0 {
		result.RateHz = float64(len(samples)-1) / span
	}
	if !finite(result.RateHz) {
		return Window{}, fmt.Errorf("rate overflow")
	}
	for ch := range channels {
		scale := 0.0
		lo, hi := samples[0].Values[ch], samples[0].Values[ch]
		for _, s := range samples {
			v := s.Values[ch]
			scale = math.Max(scale, math.Abs(v))
			lo = math.Min(lo, v)
			hi = math.Max(hi, v)
		}
		mean, m2, squares := 0.0, 0.0, 0.0
		if scale > 0 {
			for i, s := range samples {
				v := s.Values[ch] / scale
				delta := v - mean
				mean += delta / float64(i+1)
				m2 += delta * (v - mean)
				squares += v * v
			}
		}
		n := float64(len(samples))
		c := Channel{Mean: mean * scale, RMS: math.Sqrt(squares/n) * scale, Std: math.Sqrt(math.Max(0, m2/n)) * scale, Min: lo, Max: hi, PeakToPeak: hi - lo}
		for _, v := range []float64{c.Mean, c.RMS, c.Std, c.Min, c.Max, c.PeakToPeak} {
			if !finite(v) {
				return Window{}, fmt.Errorf("statistics overflow")
			}
		}
		result.Channels[ch] = c
	}
	return result, nil
}
