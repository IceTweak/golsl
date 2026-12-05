package window

import (
	"math"
	"testing"
)

func TestChronologicalWraparound(t *testing.T) {
	// Given a two-sample ring.
	r, err := New(2, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	// When three samples are appended.
	for i := 1; i <= 3; i++ {
		if err := r.Append(float64(i), []float64{float64(i)}); err != nil {
			t.Fatal(err)
		}
	}
	// Then only the newest two remain, chronologically.
	s := r.Snapshot()
	if len(s) != 2 || s[0].Timestamp != 2 || s[1].Values[0] != 3 {
		t.Fatalf("snapshot: %+v", s)
	}
}

func TestTimeWindowExpires(t *testing.T) {
	// Given capacity larger than a one-second window.
	r, err := New(10, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Append(1, []float64{1}); err != nil {
		t.Fatal(err)
	}
	// When the next sample arrives outside the window.
	if err := r.Append(3, []float64{3}); err != nil {
		t.Fatal(err)
	}
	// Then old samples have expired even before capacity is reached.
	if s := r.Snapshot(); len(s) != 1 || s[0].Timestamp != 3 {
		t.Fatalf("snapshot: %+v", s)
	}
}

func TestRejectInvalidSamples(t *testing.T) {
	// Given a valid ring.
	r, err := New(2, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	// When malformed samples cross its boundary.
	for _, s := range []Sample{{1, nil}, {1, []float64{math.NaN()}}, {math.Inf(1), []float64{1}}} {
		// Then they are rejected without changing state.
		if err := r.Append(s.Timestamp, s.Values); err == nil {
			t.Fatalf("accepted %+v", s)
		}
	}
	if len(r.Snapshot()) != 0 {
		t.Fatal("invalid append mutated ring")
	}
}

func TestCopyIsolation(t *testing.T) {
	r, err := New(2, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	input := []float64{5}
	if err := r.Append(1, input); err != nil {
		t.Fatal(err)
	}
	input[0] = 10
	s := r.Snapshot()
	s[0].Values[0] = 20
	if r.Snapshot()[0].Values[0] != 5 {
		t.Fatal("alias leaked")
	}
}
func TestDimensions(t *testing.T) {
	for _, args := range []struct {
		cap, ch int
		sec     float64
	}{{0, 1, 1}, {1, 0, 1}, {1, 1, 0}, {1, 1, math.NaN()}, {1, 1, math.Inf(1)}, {1_000_001, 1, 1}, {100_000, 256, 1}} {
		if _, err := New(args.cap, args.ch, args.sec); err == nil {
			t.Fatalf("accepted %+v", args)
		}
	}
}
func TestConcurrentSnapshots(t *testing.T) {
	r, err := New(32, 1, 100)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 1000; i++ {
			if err := r.Append(float64(i), []float64{float64(i)}); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	for i := 0; i < 1000; i++ {
		s := r.Snapshot()
		for j := 1; j < len(s); j++ {
			if s[j].Timestamp < s[j-1].Timestamp {
				t.Error("order")
			}
		}
	}
	<-done
}
func TestRejectRegressingTimestamp(t *testing.T) {
	r, err := New(2, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Append(2, []float64{2}); err != nil {
		t.Fatal(err)
	}
	if err := r.Append(1, []float64{1}); err == nil {
		t.Fatal("accepted regression")
	}
}
