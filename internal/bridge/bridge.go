package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/IceTweak/golsl/internal/web"
	"github.com/IceTweak/golsl/internal/window"
	"github.com/IceTweak/golsl/pkg/lsl"
)

type Bridge struct {
	info    lsl.Info
	seconds float64
	ring    *window.Ring
}

func New(info lsl.Info, length time.Duration) (*Bridge, error) {
	rate := info.RateHz
	if rate == 0 {
		rate = 250 // Irregular streams have no nominal rate for sizing.
	}
	if info.ChannelCount < 1 || info.ChannelCount > 256 || length <= 0 ||
		rate <= 0 || math.IsInf(rate, 0) || math.IsNaN(rate) {
		return nil, fmt.Errorf("invalid bridge window dimensions")
	}
	capacity := int(min(math.Ceil(rate*length.Seconds())+1, 1_000_000, float64(8_000_000/info.ChannelCount)))
	ring, err := window.New(capacity, info.ChannelCount, length.Seconds())
	if err != nil {
		return nil, err
	}
	return &Bridge{info: info, seconds: length.Seconds(), ring: ring}, nil
}

func (b *Bridge) Run(ctx context.Context, inlet *lsl.Inlet, hub *web.Server) error {
	values := make([]float64, b.info.ChannelCount)
	var next time.Time
	for {
		timestamp, err := inlet.Pull(ctx, values)
		if err != nil {
			return fmt.Errorf("pull LSL sample: %w", err)
		}
		if err := b.ring.Append(timestamp, values); err != nil {
			return fmt.Errorf("append LSL sample: %w", err)
		}
		now := time.Now()
		if now.Before(next) {
			continue
		}
		next = now.Add(125 * time.Millisecond)
		frame, err := newFrame(b.info, b.seconds, b.ring.Snapshot())
		if err != nil {
			return fmt.Errorf("compute window: %w", err)
		}
		data, err := json.Marshal(frame)
		if err != nil {
			return fmt.Errorf("encode window: %w", err)
		}
		if err := hub.Publish(data); err != nil {
			return fmt.Errorf("publish window: %w", err)
		}
	}
}
