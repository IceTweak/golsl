package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/IceTweak/golsl/internal/sim"
	"github.com/IceTweak/golsl/pkg/lsl"
)

type config struct {
	mode       string
	listen     string
	window     time.Duration
	featureHop time.Duration
	discovery  time.Duration
	sim        sim.Config
	selector   lsl.Selector
}

func parseConfig(args []string) (config, error) {
	cfg := config{mode: "demo", sim: sim.Default()}
	if len(args) > 0 {
		switch args[0] {
		case "demo", "sim", "bridge", "pipeline":
			cfg.mode, args = args[0], args[1:]
		}
	}
	flags := flag.NewFlagSet("golsl "+cfg.mode, flag.ContinueOnError)
	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: golsl [demo|sim|bridge|pipeline] [flags]")
		flags.PrintDefaults()
	}
	if cfg.mode != "sim" {
		if cfg.mode != "pipeline" {
			flags.StringVar(&cfg.listen, "listen", "127.0.0.1:8080", "HTTP listen address")
		}
		if cfg.mode == "pipeline" {
			flags.DurationVar(&cfg.featureHop, "feature-hop", 500*time.Millisecond, "Feature hop duration (1ms–30s)")
		}
		flags.DurationVar(&cfg.window, "window", 2*time.Second, "Sliding window duration (1ms–30s)")
		flags.DurationVar(&cfg.discovery, "discovery-timeout", 10*time.Second, "LSL discovery and connection deadline")
	}
	flags.StringVar(&cfg.selector.SourceID, "source-id", "", "LSL source ID")
	flags.StringVar(&cfg.selector.Name, "name", "", "LSL stream name")
	if cfg.mode == "bridge" || cfg.mode == "pipeline" {
		flags.StringVar(&cfg.selector.Type, "type", "", "LSL stream type (use with -name)")
	} else {
		flags.IntVar(&cfg.sim.Channels, "channels", cfg.sim.Channels, "Synthetic EEG channel count")
		flags.Float64Var(&cfg.sim.RateHz, "rate", cfg.sim.RateHz, "Nominal samples per second")
		flags.Uint64Var(&cfg.sim.Seed, "seed", cfg.sim.Seed, "Synthetic noise seed")
		flags.Float64Var(&cfg.sim.NoiseUV, "noise", cfg.sim.NoiseUV, "Synthetic noise standard deviation in µV")
		flags.BoolVar(&cfg.sim.Beta, "beta", cfg.sim.Beta, "Add a 20 Hz component")
	}
	if err := flags.Parse(args); err != nil {
		return config{}, err
	}
	if flags.NArg() != 0 {
		return config{}, fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	if cfg.mode != "sim" && (cfg.window < time.Millisecond || cfg.window > 30*time.Second || cfg.discovery <= 0 || (cfg.mode != "pipeline" && cfg.listen == "") || (cfg.mode == "pipeline" && (cfg.featureHop < time.Millisecond || cfg.featureHop > cfg.window))) {
		return config{}, fmt.Errorf("provide a listen address, a 1ms–30s window, and a positive discovery timeout")
	}
	if cfg.mode == "bridge" || cfg.mode == "pipeline" {
		return cfg, cfg.selector.Validate()
	}
	return cfg, cfg.sim.Validate()
}
