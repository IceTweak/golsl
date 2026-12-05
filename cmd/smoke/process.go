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

func launch(ctx context.Context, binary string) (string, func() error, error) {
	cmd := exec.Command(binary, "demo", "-listen", "127.0.0.1:0")
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", nil, err
	}
	if err := cmd.Start(); err != nil {
		return "", nil, err
	}
	type startup struct {
		line string
		err  error
	}
	started := make(chan startup, 1)
	go func() {
		line, err := bufio.NewReader(stdout).ReadString('\n')
		started <- startup{line: line, err: err}
	}()
	stop := func() error {
		if err := cmd.Process.Signal(os.Interrupt); err != nil && !errors.Is(err, os.ErrProcessDone) {
			cmd.Process.Kill()
			cmd.Wait()
			return fmt.Errorf("interrupt demo: %w", err)
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case err := <-done:
			if err != nil {
				return fmt.Errorf("wait for demo shutdown: %w", err)
			}
			fmt.Println("Demo exited cleanly after SIGINT")
			return nil
		case <-time.After(5 * time.Second):
			cmd.Process.Kill()
			return errors.Join(fmt.Errorf("demo did not stop within 5s"), <-done)
		}
	}
	select {
	case ready := <-started:
		if ready.err != nil {
			return "", stop, fmt.Errorf("read demo startup: %w", ready.err)
		}
		base, ok := strings.CutPrefix(strings.TrimSpace(ready.line), "listening ")
		if !ok {
			return "", stop, fmt.Errorf("unexpected startup line: %q", ready.line)
		}
		return base, stop, nil
	case <-ctx.Done():
		return "", stop, fmt.Errorf("wait for demo startup: %w", ctx.Err())
	}
}
