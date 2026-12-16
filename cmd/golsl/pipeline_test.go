package main

import (
	"math"
	"testing"
)

func TestPipelineConfig(t *testing.T) {
	cfg, err := parseConfig([]string{"pipeline", "-source-id", "test"})
	if err != nil || cfg.mode != "pipeline" {
		t.Fatal(cfg, err)
	}
	if _, err = parseConfig([]string{"pipeline"}); err == nil {
		t.Fatal("missing selector")
	}
}

func TestPipelineRejectsListen(t *testing.T) {
	if _, err := parseConfig([]string{"pipeline", "-source-id", "test", "-listen", ":8080"}); err == nil {
		t.Fatal("pipeline accepted listen")
	}
}

func TestPipelineDefaultsAndHop(t *testing.T) {
	c, err := parseConfig([]string{"pipeline", "-source-id", "x"})
	if err != nil || c.window.Seconds() != 2 || c.featureHop.Seconds() != .5 {
		t.Fatal(c, err)
	}
	for _, h := range []string{"0", "-1s", "3s", "bad"} {
		if _, err := parseConfig([]string{"pipeline", "-source-id", "x", "-feature-hop", h}); err == nil {
			t.Fatal(h)
		}
	}
}
func TestFeatureSampleBounds(t *testing.T) {
	for _, rate := range []float64{math.NaN(), math.Inf(1), 0, -1, math.MaxFloat64, 251} {
		if _, _, err := featureSamples(rate, 2, .5); err == nil {
			t.Fatal(rate)
		}
	}
	n, h, err := featureSamples(250, 2, .5)
	if err != nil || n != 500 || h != 125 {
		t.Fatal(n, h, err)
	}
}
