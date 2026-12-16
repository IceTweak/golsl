// Package dsp contains native-free spectral estimation.
package dsp

import (
	"fmt"
	"gonum.org/v1/gonum/dsp/fourier"
	"math"
)

type Spectrum struct {
	fft        *fourier.FFT
	n          int
	fs, energy float64
	hann, work []float64
	coeff      []complex128
}

func NewSpectrum(n int, fs float64) (*Spectrum, error) {
	if n < 4 || n > 1000000 || math.IsNaN(fs) || math.IsInf(fs, 0) || fs <= 60 {
		return nil, fmt.Errorf("invalid spectrum configuration")
	}
	s := &Spectrum{fft: fourier.NewFFT(n), n: n, fs: fs, hann: make([]float64, n), work: make([]float64, n), coeff: make([]complex128, n/2+1)}
	for i := range s.hann {
		w := .5 - .5*math.Cos(2*math.Pi*float64(i)/float64(n))
		s.hann[i] = w
		s.energy += w * w
	}
	return s, nil
}

// Power returns absolute alpha [8,13) and beta [13,30) power.
// Input is in microvolts, output in microvolts squared. No online filtering.
func (s *Spectrum) Power(v []float64) (float64, float64, error) {
	if len(v) != s.n {
		return 0, 0, fmt.Errorf("invalid spectrum length")
	}
	mean := 0.
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return 0, 0, fmt.Errorf("nonfinite spectrum input")
		}
		mean += (x - v[0]) / float64(s.n)
	}
	for i, x := range v {
		s.work[i] = ((x - v[0]) - mean) * s.hann[i]
	}
	s.coeff = s.fft.Coefficients(s.coeff, s.work)
	a, b := 0., 0.
	for k, z := range s.coeff {
		p := (real(z)*real(z) + imag(z)*imag(z)) / (s.fs * s.energy)
		if k > 0 && !(s.n%2 == 0 && k == s.n/2) {
			p *= 2
		}
		if math.IsNaN(p) || math.IsInf(p, 0) {
			return 0, 0, fmt.Errorf("spectrum overflow")
		}
		f := float64(k) * s.fs / float64(s.n)
		power := p * s.fs / float64(s.n)
		if f >= 8 && f < 13 {
			a += power
		}
		if f >= 13 && f < 30 {
			b += power
		}
	}
	return a, b, nil
}
