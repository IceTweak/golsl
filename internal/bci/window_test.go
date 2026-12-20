package bci

import (
	"reflect"
	"testing"
)

func TestWindowSplitAndGap(t *testing.T) {
	var baseline []float64
	for _, batch := range []int{1, 7, 25} {
		w, err := NewWindow(4, 2, 1, 100, .25)
		if err != nil {
			t.Fatal(err)
		}
		var ends []float64
		for start := 0; start < 12; start += batch {
			end := min(start+batch, 12)
			v := make([]float64, end-start)
			ts := make([]float64, len(v))
			for i := range ts {
				ts[i] = 1 + float64(start+i)/100
			}
			if err = w.Append(v, ts, func(f WindowFrame) error { ends = append(ends, f.End); return nil }); err != nil {
				t.Fatal(err)
			}
		}
		if baseline == nil {
			baseline = ends
		} else if !reflect.DeepEqual(ends, baseline) {
			t.Fatal(ends, baseline)
		}
		if len(ends) != 5 {
			t.Fatal(ends)
		}
		calls := 0
		if err = w.Append([]float64{1, 2, 3}, []float64{5, 5.01, 5.02}, func(WindowFrame) error { calls++; return nil }); err != nil {
			t.Fatal(err)
		}
		if calls != 0 || w.Segment != 1 {
			t.Fatal("window crossed gap")
		}
	}
}
func TestWindowRejectsInvalid(t *testing.T) {
	if _, err := NewWindow(4, 2, 1, 0, .25); err == nil {
		t.Fatal("rate")
	}
}

func FuzzChunkWindow(f *testing.F) {
	f.Add(uint8(7), uint8(31))
	f.Fuzz(func(t *testing.T, batch, count uint8) {
		w, err := NewWindow(8, 2, 1, 250, .25)
		if err != nil {
			t.Fatal(err)
		}
		emitted := 0
		for start := 0; start < int(count); {
			size := min(int(batch)+1, int(count)-start)
			v := make([]float64, size)
			ts := make([]float64, size)
			for i := range ts {
				ts[i] = 1 + float64(start+i)/250
			}
			if err = w.Append(v, ts, func(f WindowFrame) error {
				emitted++
				if len(f.Values) != 8 {
					t.Fatal("shape")
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			start += size
		}
		expected := 0
		if count >= 8 {
			expected = 1 + (int(count)-8)/2
		}
		if emitted != expected {
			t.Fatal(emitted, expected)
		}
	})
}
