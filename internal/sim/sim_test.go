package sim

import (
	"math"
	"testing"
)

func TestSeededSignal(t *testing.T) {
	// Given identical simulator configurations.
	cfg := Default()
	a, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	// When the same sample sequence is requested.
	for i := 0; i < 100; i++ {
		x, y := a.Next(), b.Next()
		// Then noise and signal are reproducible and finite.
		if len(x) != 8 {
			t.Fatal(len(x))
		}
		for ch := range x {
			if x[ch] != y[ch] || math.IsNaN(x[ch]) || math.IsInf(x[ch], 0) {
				t.Fatal("nondeterministic")
			}
		}
	}
}
func TestInvalidConfig(t *testing.T) {
	for _, change := range []func(*Config){func(c *Config) { c.Channels = 0 }, func(c *Config) { c.Channels = 257 }, func(c *Config) { c.RateHz = math.NaN() }, func(c *Config) { c.RateHz = 49 }, func(c *Config) { c.NoiseUV = -1 }, func(c *Config) { c.NoiseUV = math.Inf(1) }} {
		c := Default()
		change(&c)
		if _, err := New(c); err == nil {
			t.Fatalf("accepted %+v", c)
		}
	}
}
func TestAlphaAndBetaAmplitudes(t *testing.T) {
	c := Default()
	c.Channels = 1
	c.NoiseUV = 0
	c.Beta = true
	g, err := New(c)
	if err != nil {
		t.Fatal(err)
	}
	alpha, beta := 0.0, 0.0
	for i := 0; i < 250; i++ {
		v := g.Next()[0]
		alpha += v * math.Sin(2*math.Pi*10*float64(i)/250)
		beta += v * math.Sin(2*math.Pi*20*float64(i)/250)
	}
	if math.Abs(alpha*2/250-20) > 1e-10 || math.Abs(beta*2/250-5) > 1e-10 {
		t.Fatalf("amplitudes %v %v", alpha, beta)
	}
}
