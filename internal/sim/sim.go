// Package sim generates deterministic synthetic EEG values in microvolts.
package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
)

type Config struct {
	Channels int
	RateHz   float64
	Seed     uint64
	NoiseUV  float64
	Beta     bool
}

func Default() Config { return Config{Channels: 8, RateHz: 250, Seed: 42, NoiseUV: 2} }
func (c Config) Validate() error {
	if c.Channels < 1 || c.Channels > 256 || math.IsNaN(c.RateHz) || math.IsInf(c.RateHz, 0) || c.RateHz < 50 || c.RateHz > 2000 || math.IsNaN(c.NoiseUV) || math.IsInf(c.NoiseUV, 0) || c.NoiseUV < 0 || c.NoiseUV > 1000 {
		return fmt.Errorf("simulator: channels 1..256, rate 50..2000 Hz, noise 0..1000 uV required")
	}
	return nil
}

type Generator struct {
	config Config
	random *rand.Rand
	index  uint64
}

func New(c Config) (*Generator, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &Generator{config: c, random: rand.New(rand.NewPCG(c.Seed, 0x9e3779b97f4a7c15))}, nil
}
func (g *Generator) Next() []float64 {
	t := float64(g.index) / g.config.RateHz
	g.index++
	values := make([]float64, g.config.Channels)
	for ch := range values {
		phase := float64(ch) * math.Pi / 16
		values[ch] = 20*math.Sin(2*math.Pi*10*t+phase) + g.config.NoiseUV*g.random.NormFloat64()
		if g.config.Beta {
			values[ch] += 5 * math.Sin(2*math.Pi*20*t+phase)
		}
	}
	return values
}
func ChannelNames(count int) []string {
	standard := []string{"Fp1", "Fp2", "C3", "C4", "P3", "P4", "O1", "O2"}
	names := make([]string, count)
	for i := range names {
		if i < len(standard) {
			names[i] = standard[i]
		} else {
			names[i] = fmt.Sprintf("EEG%d", i+1)
		}
	}
	return names
}
