package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/IceTweak/golsl/internal/bridge"
	"github.com/IceTweak/golsl/internal/sim"
	"github.com/IceTweak/golsl/internal/web"
	"github.com/IceTweak/golsl/pkg/lsl"
)

func main() {
	cfg, err := parseConfig(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg, os.Stdout); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("golsl stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfg config, status io.Writer) error {
	if cfg.mode == "pipeline" {
		return runPipeline(ctx, cfg, status)
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	selector := cfg.selector
	var produce func(context.Context) error
	if cfg.mode != "bridge" {
		outlet, generator, info, err := makeSimulator(cfg)
		if err != nil {
			return err
		}
		defer outlet.Close()
		produce = func(ctx context.Context) error {
			return publishSimulation(ctx, outlet, generator, info.RateHz)
		}
		slog.Info("synthetic LSL outlet ready", "name", info.Name, "source_id", info.SourceID)
		if cfg.mode == "sim" {
			return produce(ctx)
		}
		selector = lsl.Selector{SourceID: info.SourceID}
	}

	discovery, stopDiscovery := context.WithTimeout(ctx, cfg.discovery)
	inlet, info, err := lsl.Connect(discovery, selector)
	stopDiscovery()
	if err != nil {
		return fmt.Errorf("connect to LSL: %w", err)
	}
	defer inlet.Close()
	pipeline, err := bridge.New(info, cfg.window)
	if err != nil {
		return err
	}
	return serve(ctx, cfg.listen, inlet, pipeline, produce, status)
}

func makeSimulator(cfg config) (*lsl.Outlet, *sim.Generator, lsl.Info, error) {
	generator, err := sim.New(cfg.sim)
	if err != nil {
		return nil, nil, lsl.Info{}, err
	}
	info := lsl.Info{
		Name: cfg.selector.Name, SourceID: cfg.selector.SourceID, Type: "EEG",
		ChannelCount: cfg.sim.Channels, RateHz: cfg.sim.RateHz, Synthetic: true,
	}
	if info.Name == "" {
		info.Name = "golsl Synthetic EEG"
	}
	if info.SourceID == "" {
		info.SourceID = "golsl-sim-" + strconv.Itoa(os.Getpid())
	}
	for _, label := range sim.ChannelNames(info.ChannelCount) {
		info.ChannelMetadata = append(info.ChannelMetadata, lsl.Channel{Label: label, Unit: "µV", Type: "EEG"})
	}
	outlet, err := lsl.NewOutlet(info)
	return outlet, generator, info, err
}

func publishSimulation(ctx context.Context, outlet *lsl.Outlet, generator *sim.Generator, rate float64) error {
	ticker := time.NewTicker(time.Duration(float64(time.Second) / rate))
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := outlet.Push(generator.Next(), lsl.LocalClock()); err != nil {
				return fmt.Errorf("push synthetic LSL: %w", err)
			}
		}
	}
}

func serve(ctx context.Context, address string, inlet *lsl.Inlet, pipeline *bridge.Bridge, produce func(context.Context) error, status io.Writer) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listen for HTTP: %w", err)
	}
	defer listener.Close()
	hub, err := web.New(web.Config{MaxClients: 16, Queue: 2, WriteTimeout: 2 * time.Second})
	if err != nil {
		return err
	}
	defer hub.Close()
	server := &http.Server{Handler: hub.Handler(), ReadHeaderTimeout: 3 * time.Second, IdleTimeout: 30 * time.Second}
	if _, err := fmt.Fprintf(status, "listening http://%s\n", listener.Addr()); err != nil {
		return fmt.Errorf("report listen address: %w", err)
	}
	work, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make(chan error, 3)
	go func() { results <- server.Serve(listener) }()
	go func() { results <- pipeline.Run(work, inlet, hub) }()
	workers := 2
	if produce != nil {
		workers++
		go func() { results <- produce(work) }()
	}

	var first error
	select {
	case first = <-results:
		workers--
	case <-ctx.Done():
		first = ctx.Err()
	}
	cancel()
	shutdown, stop := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer stop()
	shutdownErr := server.Shutdown(shutdown)
	if shutdownErr != nil {
		shutdownErr = errors.Join(shutdownErr, server.Close())
	}
	for range workers {
		err := <-results
		if !errors.Is(err, context.Canceled) && !errors.Is(err, http.ErrServerClosed) {
			shutdownErr = errors.Join(shutdownErr, err)
		}
	}
	if first == context.Canceled || errors.Is(first, http.ErrServerClosed) ||
		(errors.Is(first, context.Canceled) && ctx.Err() != nil) {
		first = nil
	}
	return errors.Join(first, shutdownErr)
}
