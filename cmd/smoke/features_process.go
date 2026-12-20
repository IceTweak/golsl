package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// startFeatures keeps a single waiter and drains stdout for the child's lifetime.
// CommandContext bounds startup and execution; WaitDelay bounds forced cleanup.
func startFeatures(ctx context.Context, binary, sourceID string) (string, func() error, error) {
	cmd := exec.CommandContext(ctx, binary, "pipeline", "-source-id", sourceID)
	cmd.Stderr = os.Stderr
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 2 * time.Second
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", nil, err
	}
	if err := cmd.Start(); err != nil {
		return "", nil, err
	}
	ready := make(chan string, 1)
	scanned := make(chan error, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			if id, ok := strings.CutPrefix(scanner.Text(), "features source_id="); ok {
				select {
				case ready <- id:
				default:
				}
			}
		}
		scanned <- scanner.Err()
	}()
	done := make(chan struct{})
	var waitErr error
	go func() { waitErr = cmd.Wait(); close(done) }()
	stop := func() error {
		select {
		case <-done:
			return errors.Join(fmt.Errorf("pipeline exited before SIGINT"), waitErr)
		default:
		}
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			cmd.Process.Kill()
			<-done
			return fmt.Errorf("interrupt pipeline: %w", err)
		}
		timer := time.NewTimer(3 * time.Second)
		defer timer.Stop()
		select {
		case <-done:
			if waitErr != nil {
				return fmt.Errorf("pipeline shutdown: %w", waitErr)
			}
			fmt.Println("Pipeline exited cleanly after SIGINT")
			return nil
		case <-timer.C:
			cmd.Process.Kill()
			<-done
			return errors.Join(fmt.Errorf("pipeline did not stop within 3s"), waitErr)
		}
	}
	select {
	case id := <-ready:
		if id == "" || strings.ContainsAny(id, " \t\r\x00") || id == sourceID {
			return "", stop, fmt.Errorf("invalid feature source ID %q", id)
		}
		return id, stop, nil
	case err := <-scanned:
		return "", stop, errors.Join(fmt.Errorf("pipeline stdout closed before feature announcement"), err)
	case <-ctx.Done():
		return "", stop, fmt.Errorf("pipeline startup: %w", ctx.Err())
	}
}
