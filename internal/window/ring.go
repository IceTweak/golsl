// Package window stores a bounded, chronological sliding window of LSL samples.
package window

import (
	"fmt"
	"math"
	"sync"
)

type Sample struct {
	Timestamp float64   `json:"timestamp"`
	Values    []float64 `json:"values"`
}

type Ring struct {
	mu                    sync.RWMutex
	data                  []Sample
	next, count, channels int
	seconds               float64
}

func New(capacity, channels int, seconds float64) (*Ring, error) {
	if capacity < 1 || channels < 1 || seconds <= 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) || capacity > 1_000_000 || channels > 256 || capacity > 8_000_000/channels {
		return nil, fmt.Errorf("invalid ring dimensions")
	}
	return &Ring{data: make([]Sample, capacity), channels: channels, seconds: seconds}, nil
}

func (r *Ring) Append(timestamp float64, values []float64) error {
	if len(values) != r.channels || math.IsNaN(timestamp) || math.IsInf(timestamp, 0) {
		return fmt.Errorf("invalid sample shape or timestamp")
	}
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("nonfinite sample")
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.count > 0 && timestamp < r.data[(r.next-1+len(r.data))%len(r.data)].Timestamp {
		return fmt.Errorf("timestamp regressed")
	}
	for r.count > 0 {
		oldest := (r.next - r.count + len(r.data)) % len(r.data)
		if r.data[oldest].Timestamp >= timestamp-r.seconds {
			break
		}
		r.count--
	}
	r.data[r.next] = Sample{Timestamp: timestamp, Values: append([]float64(nil), values...)}
	r.next = (r.next + 1) % len(r.data)
	if r.count < len(r.data) {
		r.count++
	}
	return nil
}

func (r *Ring) Snapshot() []Sample {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]Sample, 0, r.count)
	for i := 0; i < r.count; i++ {
		s := r.data[(r.next-r.count+i+len(r.data))%len(r.data)]
		result = append(result, Sample{Timestamp: s.Timestamp, Values: append([]float64(nil), s.Values...)})
	}
	return result
}
