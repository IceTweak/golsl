package metrics

import (
	"github.com/IceTweak/golsl/internal/window"
	"math"
	"testing"
)

func TestPopulationStatistics(t *testing.T) {
	// Given a known two-channel window.
	samples := []window.Sample{{Timestamp: 1, Values: []float64{1, -2}}, {Timestamp: 1.5, Values: []float64{3, 2}}}
	// When the window is summarized.
	m, err := Compute(samples, 2)
	if err != nil {
		t.Fatal(err)
	}
	// Then population statistics and observed rate agree with hand calculation.
	c := m.Channels[0]
	if c.Mean != 2 || c.Std != 1 || math.Abs(c.RMS-math.Sqrt(5)) > 1e-12 || c.Min != 1 || c.Max != 3 || c.PeakToPeak != 2 || m.RateHz != 2 || m.Count != 2 {
		t.Fatalf("%+v %+v", m, c)
	}
}
func TestEmptyAndSingletonFinite(t *testing.T) {
	for _, samples := range [][]window.Sample{nil, {{Timestamp: 2, Values: []float64{7}}}} {
		m, err := Compute(samples, 1)
		if err != nil {
			t.Fatal(err)
		}
		if m.RateHz != 0 || m.Channels[0].Std != 0 {
			t.Fatalf("%+v", m)
		}
	}
}
func TestLargeFiniteValues(t *testing.T) {
	m, err := Compute([]window.Sample{{Timestamp: 1, Values: []float64{1e300}}, {Timestamp: 2, Values: []float64{1e300}}}, 1)
	if err != nil || math.Abs(m.Channels[0].RMS/1e300-1) > 1e-12 {
		t.Fatalf("%+v %v", m, err)
	}
}
func TestRejectUnrepresentableMetrics(t *testing.T) {
	_, err := Compute([]window.Sample{{Timestamp: 1, Values: []float64{-math.MaxFloat64}}, {Timestamp: 2, Values: []float64{math.MaxFloat64}}}, 1)
	if err == nil {
		t.Fatal("overflow accepted")
	}
}
func TestInvalidWindow(t *testing.T) {
	for _, s := range [][]window.Sample{{{Timestamp: 1}}, {{Timestamp: 1, Values: []float64{math.NaN()}}}, {{Timestamp: math.Inf(1), Values: []float64{1}}}, {{Timestamp: 2, Values: []float64{1}}, {Timestamp: 1, Values: []float64{2}}}} {
		if _, err := Compute(s, 1); err == nil {
			t.Fatal("accepted invalid window")
		}
	}
}
