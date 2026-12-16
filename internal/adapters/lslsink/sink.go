// Package lslsink publishes compact power pairs on the local LSL clock.
package lslsink

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/IceTweak/golsl/internal/bci"
	"github.com/IceTweak/golsl/pkg/lsl"
	"math"
)

type Sink struct{ Outlet *lsl.Outlet }

func (s Sink) Write(ctx context.Context, f bci.FeatureFrame) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.Outlet.Push(f.Powers, f.MappedEnd)
}
func FeatureInfo(in lsl.Info, hop int) (lsl.Info, error) {
	return FeatureInfoWithWindow(in, hop, hop)
}

func FeatureInfoWithWindow(in lsl.Info, window, hop int) (lsl.Info, error) {
	if math.IsNaN(in.RateHz) || math.IsInf(in.RateHz, 0) || in.RateHz <= 0 || window < hop || hop < 1 || in.ChannelCount < 1 || in.ChannelCount > 128 || len(in.ChannelMetadata) != in.ChannelCount {
		return lsl.Info{}, bci.ErrInvalid
	}
	identity := in
	identity.BCI = nil
	if identity.SourceID != "" {
		identity.UID = ""
	}
	encoded, err := json.Marshal(struct {
		Input lsl.Info
		N, H  int
	}{identity, window, hop})
	if err != nil {
		return lsl.Info{}, err
	}
	digest := sha256.Sum256(encoded)
	out := lsl.Info{Name: in.Name + " powers", SourceID: fmt.Sprintf("bci-v1-%x", digest), Type: "BCIFeatures", ChannelCount: 2 * in.ChannelCount, RateHz: in.RateHz / float64(hop), Synthetic: in.Synthetic}
	out.BCI = &lsl.FeatureMetadata{Schema: "1", Estimator: "periodic-hann-mean", Bands: "alpha=[8,13);beta=[13,30);bin-centers;absolute-uV2", Clock: "local-lsl;raw-window-end+measured-offset", Window: fmt.Sprintf("N=%d;H=%d;Fs=%g", window, hop, in.RateHz)}
	for _, ch := range in.ChannelMetadata {
		for _, band := range []string{"alpha", "beta"} {
			out.ChannelMetadata = append(out.ChannelMetadata, lsl.Channel{Label: ch.Label + ":" + band + "_power", Unit: "µV²", Type: "BandPower"})
		}
	}
	return out, nil
}
