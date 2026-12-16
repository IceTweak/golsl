package dsp_test

import (
	"math"
	"testing"

	"github.com/IceTweak/golsl/internal/dsp"
	"gonum.org/v1/gonum/dsp/fourier"
)

var benchmarkPowerSink float64
var benchmarkFFTSink complex128

func BenchmarkSpectrum(b *testing.B) {
	for _, workload := range []struct {
		name           string
		channels, rate int
	}{
		{"8x250Hz", 8, 250},
		{"32x1000Hz", 32, 1000},
	} {
		n := 2 * workload.rate
		// Channel-major fixtures exclude deinterleaving and signal generation
		// from DSP timing. Each operation processes one full multichannel window.
		values := make([][]float64, workload.channels)
		for channel := range values {
			values[channel] = make([]float64, n)
			for i := range values[channel] {
				t := float64(i) / float64(workload.rate)
				values[channel][i] = 3*math.Sin(2*math.Pi*10*t+float64(channel)) + 2*math.Sin(2*math.Pi*20*t)
			}
		}
		b.Run(workload.name+"/FFT", func(b *testing.B) {
			fft := fourier.NewFFT(n)
			coefficients := make([]complex128, n/2+1)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for _, channel := range values {
					coefficients = fft.Coefficients(coefficients, channel)
				}
			}
			b.StopTimer()
			benchmarkFFTSink = coefficients[1]
			b.ReportMetric(float64(workload.channels), "FFTs/op")
		})
		b.Run(workload.name+"/Power", func(b *testing.B) {
			estimator, err := dsp.NewSpectrum(n, float64(workload.rate))
			if err != nil {
				b.Fatal(err)
			}
			var power float64
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for _, channel := range values {
					alpha, beta, err := estimator.Power(channel)
					if err != nil {
						b.Fatal(err)
					}
					power += alpha + beta
				}
			}
			b.StopTimer()
			benchmarkPowerSink = power
			b.ReportMetric(float64(workload.channels), "channels/op")
		})
	}
}
