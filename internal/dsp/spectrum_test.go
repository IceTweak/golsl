package dsp

import (
	"math"
	"testing"
)

func TestSpectrumTones(t *testing.T) {
	for _, n := range []int{499, 500} {
		s, err := NewSpectrum(n, 250)
		if err != nil {
			t.Fatal(err)
		}
		v := make([]float64, n)
		for i := range v {
			v[i] = 3*math.Sin(2*math.Pi*10*float64(i)/250) + 2*math.Sin(2*math.Pi*20*float64(i)/250)
		}
		a, b, err := s.Power(v)
		if err != nil || math.Abs(a-4.5) > 1e-5 || math.Abs(b-2) > 1e-5 {
			t.Fatal(n, a, b, err)
		}
	}
}
func TestSpectrumDCAndInvalid(t *testing.T) {
	s, _ := NewSpectrum(500, 250)
	v := make([]float64, 500)
	for i := range v {
		v[i] = 7
	}
	a, b, err := s.Power(v)
	if err != nil || a != 0 || b != 0 {
		t.Fatal(a, b, err)
	}
	v[0] = math.NaN()
	if _, _, err = s.Power(v); err == nil {
		t.Fatal("NaN accepted")
	}
}

// Independent quadratic DFT oracle checks normalization, odd/even bins and edges.
func TestSpectrumDFTOracle(t *testing.T) {
	for _, n := range []int{63, 64, 125} {
		s, _ := NewSpectrum(n, 100)
		v := make([]float64, n)
		for i := range v {
			v[i] = math.Sin(float64(i)*1.7) + .4*math.Cos(float64(i)*.8)
		}
		a, b, err := s.Power(v)
		if err != nil {
			t.Fatal(err)
		}
		mean := 0.
		for _, x := range v {
			mean += x / float64(n)
		}
		energy, oa, ob := 0., 0., 0.
		for i := range v {
			w := .5 - .5*math.Cos(2*math.Pi*float64(i)/float64(n))
			energy += w * w
		}
		for k := 0; k <= n/2; k++ {
			re, im := 0., 0.
			for i, x := range v {
				w := .5 - .5*math.Cos(2*math.Pi*float64(i)/float64(n))
				phase := 2 * math.Pi * float64(k*i) / float64(n)
				re += (x - mean) * w * math.Cos(phase)
				im -= (x - mean) * w * math.Sin(phase)
			}
			power := (re*re + im*im) / (energy * float64(n))
			if k > 0 && !(n%2 == 0 && k == n/2) {
				power *= 2
			}
			f := float64(k) * 100 / float64(n)
			if f >= 8 && f < 13 {
				oa += power
			}
			if f >= 13 && f < 30 {
				ob += power
			}
		}
		if math.Abs(a-oa) > 1e-12 || math.Abs(b-ob) > 1e-12 {
			t.Fatal(n, a, oa, b, ob)
		}
	}
}
