package main

import (
	"testing"
	"time"
)

func TestDemoDefaults(t *testing.T) {
	cfg, err := parseConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.mode != "demo" || cfg.listen != "127.0.0.1:8080" ||
		cfg.sim.Channels != 8 || cfg.sim.RateHz != 250 || cfg.window != 2*time.Second {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestBridgeRequiresAnUnambiguousSelector(t *testing.T) {
	for _, args := range [][]string{
		{"bridge"}, {"bridge", "-name", "EEG"},
		{"bridge", "-source-id", "a", "-name", "EEG", "-type", "EEG"},
	} {
		if _, err := parseConfig(args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
	if _, err := parseConfig([]string{"bridge", "-name", "EEG", "-type", "EEG"}); err != nil {
		t.Fatal(err)
	}
}
