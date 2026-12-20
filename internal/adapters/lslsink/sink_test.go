package lslsink

import (
	"github.com/IceTweak/golsl/pkg/lsl"
	"testing"
)

func TestMetadata(t *testing.T) {
	info, err := FeatureInfo(lsl.Info{Name: "in", SourceID: "src", RateHz: 250, ChannelCount: 1, ChannelMetadata: []lsl.Channel{{Label: "Cz", Unit: "uV"}}}, 125)
	if err != nil || info.Type != "BCIFeatures" || info.RateHz != 2 || info.ChannelCount != 2 || info.ChannelMetadata[1].Label != "Cz:beta_power" || info.ChannelMetadata[0].Unit != "µV²" {
		t.Fatal(info, err)
	}
}

func TestFullWindowIdentity(t *testing.T) {
	in := lsl.Info{Name: "in", SourceID: "src", RateHz: 250, ChannelCount: 1, ChannelMetadata: []lsl.Channel{{Label: "Cz", Unit: "uV"}}}
	base, err := FeatureInfoWithWindow(in, 500, 125)
	if err != nil || base.BCI.Window != "N=500;H=125;Fs=250" {
		t.Fatal(base, err)
	}
	same, _ := FeatureInfoWithWindow(in, 500, 125)
	if same.SourceID != base.SourceID {
		t.Fatal("unstable")
	}
	for _, change := range []func(*lsl.Info){func(i *lsl.Info) { i.RateHz = 500 }, func(i *lsl.Info) { i.Name = "other" }, func(i *lsl.Info) { i.SourceID = "" }} {
		other := in
		change(&other)
		got, err := FeatureInfoWithWindow(other, 500, 125)
		if err != nil || got.SourceID == base.SourceID {
			t.Fatal(got, err)
		}
	}
	for _, dims := range [][2]int{{250, 125}, {500, 250}} {
		got, err := FeatureInfoWithWindow(in, dims[0], dims[1])
		if err != nil || got.SourceID == base.SourceID {
			t.Fatal(got, err)
		}
	}
	in.SourceID = ""
	in.UID = "a"
	a, _ := FeatureInfoWithWindow(in, 500, 125)
	in.UID = "b"
	b, _ := FeatureInfoWithWindow(in, 500, 125)
	if a.SourceID == b.SourceID {
		t.Fatal("missing UID fallback")
	}
}
