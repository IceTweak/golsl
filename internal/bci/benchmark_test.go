package bci_test

import (
	"testing"

	"github.com/IceTweak/golsl/internal/bci"
)

func BenchmarkPoolAcquireRelease(b *testing.B) {
	for _, workload := range []struct {
		name     string
		channels int
	}{
		{"8x250Hz", 8},
		{"32x1000Hz", 32},
	} {
		b.Run(workload.name, func(b *testing.B) {
			pool, err := bci.NewPool(8, 25, workload.channels)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				chunk, err := pool.Acquire()
				if err != nil {
					b.Fatal(err)
				}
				if err := pool.Release(chunk); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkAppendWindow(b *testing.B) {
	for _, workload := range []struct {
		name           string
		channels, rate int
	}{
		{"8x250Hz", 8, 250},
		{"32x1000Hz", 32, 1000},
	} {
		for _, unit := range []string{"PerChunk", "PerWindow"} {
			b.Run(workload.name+"/"+unit, func(b *testing.B) {
				// Default two-second window, 500 ms hop, 25-sample chunks.
				window, err := bci.NewWindow(2*workload.rate, workload.rate/2, workload.channels, float64(workload.rate), .1)
				if err != nil {
					b.Fatal(err)
				}
				values := make([]float64, 25*workload.channels)
				for i := range values {
					values[i] = float64(i%17) - 8
				}
				timestamps := make([]float64, 25)
				sample := 0
				emitted := 0
				emit := func(bci.WindowFrame) error {
					emitted++
					return nil
				}
				appendChunk := func() {
					// Include timestamp preparation; keep a continuous stream so
					// validation never resets the window between chunks.
					for i := range timestamps {
						sample++
						timestamps[i] = 1 + float64(sample)/float64(workload.rate)
					}
					if err := window.Append(values, timestamps, emit); err != nil {
						b.Fatal(err)
					}
				}
				for range 2 * workload.rate / 25 {
					appendChunk()
				}
				emitted = 0
				chunks := 1
				if unit == "PerWindow" {
					chunks = workload.rate / 2 / 25
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					for range chunks {
						appendChunk()
					}
				}
				b.StopTimer()
				b.ReportMetric(float64(chunks), "chunks/op")
				b.ReportMetric(float64(emitted)/float64(b.N), "windows/op")
			})
		}
	}
}
