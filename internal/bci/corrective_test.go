package bci

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRunnerJoinedCancellationPreservesFailure(t *testing.T) {
	p, _ := NewPool(2, 4, 1)
	w, _ := NewWindow(4, 2, 1, 100, .25)
	want := errors.New("sink failed")
	r := Runner{Pool: p, Window: w, Source: &fixtureSource{}, Sink: &collectSink{fail: errors.Join(want, context.Canceled)}, Queue: 2, Extract: func(WindowFrame) (FeatureFrame, error) { return FeatureFrame{}, nil }}
	if err := r.Run(context.Background()); !errors.Is(err, want) {
		t.Fatalf("lost failure: %v", err)
	}
	if p.Outstanding() != 0 {
		t.Fatal("leaked chunks")
	}
}

func TestClockSnapshotNegativeOffset(t *testing.T) {
	now := time.Now()
	c := Clock{MaxAge: time.Second, MaxJump: 1}
	c.Update(-100, now)
	offset, generation, _, err := c.Snapshot(now)
	if err != nil || offset != -100 || generation != 1 {
		t.Fatal(offset, generation, err)
	}
	if _, _, _, err = c.Snapshot(now.Add(2 * time.Second)); err == nil {
		t.Fatal("accepted stale snapshot")
	}
}
