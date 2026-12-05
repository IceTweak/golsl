package lsl_test

import (
	"context"
	"errors"
	"testing"

	"github.com/IceTweak/golsl/pkg/lsl"
)

func TestClosedHandles(t *testing.T) {
	var inlet lsl.Inlet
	var outlet lsl.Outlet
	for range 2 {
		inlet.Close()
		outlet.Close()
	}
	if _, err := inlet.Pull(context.Background(), []float64{0}); !errors.Is(err, lsl.ErrClosed) {
		t.Fatalf("pull from closed inlet: %v", err)
	}
	if _, err := inlet.TimeCorrection(context.Background()); !errors.Is(err, lsl.ErrClosed) {
		t.Fatalf("time correction on closed inlet: %v", err)
	}
	if err := outlet.Push([]float64{0}, lsl.LocalClock()); !errors.Is(err, lsl.ErrClosed) {
		t.Fatalf("push to closed outlet: %v", err)
	}
}
