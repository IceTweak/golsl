// Command smoke verifies the live golsl HTTP and WebSocket contract.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/websocket"

	"github.com/IceTweak/golsl/internal/bridge"
)

func main() {
	base := flag.String("url", "http://127.0.0.1:8080", "Existing bridge base URL")
	demo := flag.String("demo", "", "Launch this golsl binary in demo mode and verify its shutdown")
	features := flag.String("features", "", "Launch this golsl binary in pipeline mode and verify real LSL features and shutdown")
	timeout := flag.Duration("timeout", 15*time.Second, "Startup and rollover deadline")
	flag.Parse()
	parent, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	ctx, cancel := context.WithTimeout(parent, *timeout)
	defer cancel()
	var err error
	if *features != "" && *demo != "" {
		err = fmt.Errorf("-features and -demo are mutually exclusive")
	} else if *features != "" {
		err = runFeatures(ctx, *features)
	} else {
		err = run(ctx, *base, *demo)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "smoke:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, base, demo string) (err error) {
	if demo != "" {
		var stop func() error
		base, stop, err = launch(ctx, demo)
		if stop != nil {
			defer func() { err = errors.Join(err, stop()) }()
		}
		if err != nil {
			return err
		}
	}
	endpoint, err := url.Parse(base)
	if err != nil {
		return err
	}
	if (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.Host == "" {
		return fmt.Errorf("expected HTTP(S) base URL")
	}
	if err := waitForHealth(ctx, endpoint.ResolveReference(&url.URL{Path: "/healthz"}).String()); err != nil {
		return err
	}
	socket := endpoint.ResolveReference(&url.URL{Path: "/ws"})
	socket.Scheme = "ws"
	if endpoint.Scheme == "https" {
		socket.Scheme = "wss"
	}
	conn, response, err := websocket.DefaultDialer.DialContext(ctx, socket.String(), nil)
	if err != nil {
		if response != nil {
			response.Body.Close()
		}
		return fmt.Errorf("open WebSocket: %w", err)
	}
	defer conn.Close()
	conn.SetReadLimit(1 << 20)
	deadline, _ := ctx.Deadline()
	if err := conn.SetReadDeadline(deadline); err != nil {
		return err
	}
	var first, oldest, last float64
	frames := 0
	for {
		var frame bridge.Frame
		if err := conn.ReadJSON(&frame); err != nil {
			return fmt.Errorf("read WebSocket before window rollover (%d frames): %w", frames, err)
		}
		if err := checkFrame(frame); err != nil {
			return err
		}
		if demo != "" && (!frame.Stream.Synthetic || frame.Stream.ChannelCount != 8 || frame.Stream.RateHz != 250) {
			return fmt.Errorf("unexpected demo stream metadata: %+v", frame.Stream)
		}
		stats := frame.Metrics
		if frames == 0 {
			first = stats.FirstTimestamp
		} else if stats.FirstTimestamp < oldest || stats.LastTimestamp < last {
			return fmt.Errorf("window timestamps regressed across frames")
		}
		frames++
		oldest, last = stats.FirstTimestamp, stats.LastTimestamp
		if frames >= 3 && oldest > first && last-first > frame.WindowSeconds &&
			last-oldest > frame.WindowSeconds*0.75 && stats.Count > 1 && stats.RateHz > 0 {
			fmt.Printf("WebSocket OK: %d frames, %d channels, %d samples, %.2f Hz, rollover %.3fs\n",
				frames, frame.Stream.ChannelCount, stats.Count, stats.RateHz, oldest-first)
			return nil
		}
	}
}

func waitForHealth(ctx context.Context, endpoint string) error {
	client := &http.Client{Timeout: time.Second}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return err
		}
		response, err := client.Do(request)
		if err == nil {
			var health struct {
				Status string `json:"status"`
			}
			decodeErr := json.NewDecoder(response.Body).Decode(&health)
			response.Body.Close()
			if response.StatusCode == http.StatusOK && decodeErr == nil && health.Status == "ok" {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for HTTP health: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}
