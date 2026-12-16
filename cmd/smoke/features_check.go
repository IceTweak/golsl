package main

import (
	"fmt"
	"math"

	"github.com/IceTweak/golsl/pkg/lsl"
)

func checkFeatureInfo(info lsl.Info, id string) error {
	want := lsl.FeatureMetadata{Schema: "1", Estimator: "periodic-hann-mean",
		Bands: "alpha=[8,13);beta=[13,30);bin-centers;absolute-uV2",
		Clock: "local-lsl;raw-window-end+measured-offset", Window: "N=500;H=125;Fs=250"}
	if info.SourceID != id || info.UID == "" || info.Type != "BCIFeatures" ||
		info.ChannelCount != 4 || info.RateHz != 2 || !info.Synthetic ||
		len(info.ChannelMetadata) != 4 || info.BCI == nil || *info.BCI != want {
		return fmt.Errorf("unexpected feature metadata: %+v", info)
	}
	for i, label := range []string{"Cz:alpha_power", "Cz:beta_power", "Pz:alpha_power", "Pz:beta_power"} {
		if info.ChannelMetadata[i] != (lsl.Channel{Label: label, Unit: "µV²", Type: "BandPower"}) {
			return fmt.Errorf("unexpected feature channel %d: %+v", i, info.ChannelMetadata[i])
		}
	}
	return nil
}

func checkFeatureSample(values []float64, stamp, previous float64) error {
	if len(values) != 4 {
		return fmt.Errorf("expected four powers, got %d", len(values))
	}
	for i, want := range []float64{4.5, 12.5, 24.5, 2} {
		if !finite(values[i]) || math.Abs(values[i]-want) > 1e-6 {
			return fmt.Errorf("feature power %d = %g, want %g µV²", i, values[i], want)
		}
	}
	if !finite(stamp) || stamp <= 0 || (previous != 0 && math.Abs(stamp-previous-.5) > .01) {
		return fmt.Errorf("invalid feature timestamp/cadence: previous=%g current=%g", previous, stamp)
	}
	return nil
}
