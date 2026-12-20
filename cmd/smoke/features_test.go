package main

import (
	"github.com/IceTweak/golsl/pkg/lsl"
	"math"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestFeaturesCLIFlag(t *testing.T) {
	if os.Getenv("GOLSL_SMOKE_HELP") == "1" {
		os.Args = []string{"smoke", "-help"}
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestFeaturesCLIFlag$")
	cmd.Env = append(os.Environ(), "GOLSL_SMOKE_HELP=1")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("help: %v: %s", err, output)
	}
	if !strings.Contains(string(output), "-features") {
		t.Fatalf("missing feature smoke CLI flag:\n%s", output)
	}
	if !strings.Contains(string(output), "-demo") {
		t.Fatal("demo flag removed")
	}
}

func TestFeaturePowersAndCadence(t *testing.T) {
	good := []float64{4.5, 12.5, 24.5, 2}
	if err := checkFeatureSample(good, 10.5, 10); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		values []float64
		stamp  float64
	}{
		{"band order", []float64{12.5, 4.5, 24.5, 2}, 10.5},
		{"channel order", []float64{24.5, 2, 4.5, 12.5}, 10.5},
		{"relative powers", []float64{.2, .8, .9, .1}, 10.5},
		{"nonfinite power", []float64{math.NaN(), 12.5, 24.5, 2}, 10.5},
		{"shape", good[:2], 10.5},
		{"duplicate timestamp", good, 10},
		{"missing hop", good, 11},
		{"nonfinite timestamp", good, math.Inf(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkFeatureSample(tc.values, tc.stamp, 10); err == nil {
				t.Fatal("accepted invalid feature")
			}
		})
	}
}

func TestFeatureMetadataContract(t *testing.T) {
	valid := func() lsl.Info {
		return lsl.Info{SourceID: "reported-id", UID: "new-outlet", Type: "BCIFeatures", ChannelCount: 4, RateHz: 2, Synthetic: true,
			ChannelMetadata: []lsl.Channel{
				{Label: "Cz:alpha_power", Unit: "µV²", Type: "BandPower"},
				{Label: "Cz:beta_power", Unit: "µV²", Type: "BandPower"},
				{Label: "Pz:alpha_power", Unit: "µV²", Type: "BandPower"},
				{Label: "Pz:beta_power", Unit: "µV²", Type: "BandPower"},
			},
			BCI: &lsl.FeatureMetadata{Schema: "1", Estimator: "periodic-hann-mean", Bands: "alpha=[8,13);beta=[13,30);bin-centers;absolute-uV2", Clock: "local-lsl;raw-window-end+measured-offset", Window: "N=500;H=125;Fs=250"},
		}
	}
	if err := checkFeatureInfo(valid(), "reported-id"); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*lsl.Info){
		func(i *lsl.Info) { i.SourceID = "wrong-id" },
		func(i *lsl.Info) { i.UID = "" },
		func(i *lsl.Info) { i.RateHz = 250 },
		func(i *lsl.Info) { i.Type = "EEG" },
		func(i *lsl.Info) { i.ChannelCount = 2 },
		func(i *lsl.Info) { i.Synthetic = false },
		func(i *lsl.Info) { i.ChannelMetadata = i.ChannelMetadata[:2] },
		func(i *lsl.Info) { i.ChannelMetadata[0].Unit = "uV" },
		func(i *lsl.Info) {
			i.ChannelMetadata[0], i.ChannelMetadata[1] = i.ChannelMetadata[1], i.ChannelMetadata[0]
		},
		func(i *lsl.Info) { i.BCI = nil },
		func(i *lsl.Info) { i.BCI.Clock = "raw" },
		func(i *lsl.Info) { i.BCI.Estimator = "relative" },
		func(i *lsl.Info) { i.BCI.Window = "hop=125;Fs=250" },
		func(i *lsl.Info) { i.BCI.Window = "N=250;H=125;Fs=250" },
		func(i *lsl.Info) { i.BCI.Window = "N=500;H=250;Fs=250" },
		func(i *lsl.Info) { i.BCI.Window = "N=500;H=125;Fs=500" },
	} {
		info := valid()
		mutate(&info)
		if err := checkFeatureInfo(info, "reported-id"); err == nil {
			t.Fatalf("accepted invalid metadata: %+v", info)
		}
	}
}
