package lsl

import (
	"encoding/xml"
	"fmt"
	"math"
)

// Channel describes a channel in stream order.
type Channel struct {
	Label string `xml:"label" json:"label"`
	Unit  string `xml:"unit" json:"unit"`
	Type  string `xml:"type" json:"type"`
}

// Info describes an LSL stream. RateHz is zero for irregular streams.
// UID is assigned by liblsl. Synthetic records the publisher's declaration.
type FeatureMetadata struct {
	Schema    string `xml:"schema"`
	Estimator string `xml:"estimator"`
	Bands     string `xml:"bands"`
	Clock     string `xml:"clock"`
	Window    string `xml:"window"`
}

type Info struct {
	BCI             *FeatureMetadata `xml:"desc>bci" json:"-"`
	Name            string           `xml:"name" json:"name"`
	Type            string           `xml:"type" json:"type"`
	SourceID        string           `xml:"source_id" json:"source_id"`
	UID             string           `xml:"uid" json:"uid"`
	ChannelCount    int              `xml:"channel_count" json:"channel_count"`
	RateHz          float64          `xml:"nominal_srate" json:"nominal_rate_hz"`
	ChannelMetadata []Channel        `xml:"desc>channels>channel" json:"channels"`
	Synthetic       bool             `xml:"-" json:"synthetic"`
}

// ParseInfo decodes a liblsl stream-info XML document and fills missing channel labels.
func ParseInfo(raw string) (Info, error) {
	var metadata struct {
		XMLName xml.Name `xml:"info"`
		Info
		Synthetic string `xml:"desc>synthetic"`
	}
	if err := xml.Unmarshal([]byte(raw), &metadata); err != nil {
		return Info{}, fmt.Errorf("decode LSL metadata: %w", err)
	}
	info := metadata.Info
	if err := info.validate(); err != nil {
		return Info{}, err
	}
	info.Synthetic = metadata.Synthetic == "true" || metadata.Synthetic == "1"
	channels := make([]Channel, info.ChannelCount)
	copy(channels, info.ChannelMetadata)
	for i := range channels {
		if channels[i].Label == "" {
			channels[i].Label = fmt.Sprintf("CH%d", i+1)
		}
	}
	info.ChannelMetadata = channels
	return info, nil
}

func (info Info) validate() error {
	switch {
	case info.Name == "":
		return fmt.Errorf("LSL stream name is required")
	case info.ChannelCount < 1 || info.ChannelCount > 256:
		return fmt.Errorf("LSL channel count %d is outside 1–256", info.ChannelCount)
	case !finite(info.RateHz) || info.RateHz < 0:
		return fmt.Errorf("LSL nominal rate must be finite and nonnegative, got %g", info.RateHz)
	}
	return nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
