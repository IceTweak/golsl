# golsl

[Русский](README.ru.md) · [简体中文](README.zh-CN.md)

golsl monitors numeric [Lab Streaming Layer](https://labstreaminglayer.readthedocs.io/info/intro.html) streams in a local browser. It uses native liblsl for stream discovery and data transfer, computes rolling channel statistics, and serves waveform previews over WebSocket. The built-in simulator supplies synthetic EEG for development and testing.

## Install and run

Use Go 1.26.0 or later with current security patches and a C compiler. The bootstrap script verifies and unpacks liblsl 1.17.7 for macOS or glibc Linux on arm64 and x86-64. Run from the repository root. [Installation details](docs/en/install.md)

```sh
./scripts/bootstrap-liblsl.sh
mkdir -p bin
./scripts/go.sh build -o bin/golsl ./cmd/golsl
./bin/golsl demo
```

Open [EEG Monitor](http://127.0.0.1:8080/). By default, the demo sends eight synthetic channels at a nominal 250 Hz through a real LSL outlet and inlet. Press Ctrl+C to stop.

| Mode | Use |
| --- | --- |
| `demo` | Run the simulator and the bridge in one process. This is the default. |
| `sim` | Publish synthetic EEG as an LSL outlet. For example, `./bin/golsl sim -source-id demo-eeg`. |
| `bridge` | Monitor one existing outlet. In another terminal, run `./bin/golsl bridge -source-id demo-eeg`, or select a source with both `-name` and `-type`. |

## Library and documentation

An opt-in experimental `pipeline` mode publishes alpha/beta powers over LSL and has no HTTP server or feature UI. The BCI API and feature schema may change. [Pipeline guide](docs/en/bci-pipeline.md) · [Source-only v0.1.0 release notes](docs/releases/v0.1.0.md)

Import `github.com/IceTweak/golsl/pkg/lsl` in a cgo-enabled Go module. Use `lsl.NewOutlet` and `Outlet.Push` to publish, or `lsl.Connect` and `Inlet.Pull` to receive. Close the returned handles after use. [Go API and runnable example](docs/en/api.md)

[Documentation](docs/en/index.md) · [CLI flags](docs/en/configuration.md) · [HTTP and WebSocket protocol](docs/en/protocol.md) · [Testing](docs/en/contributing.md) · [Read the Docs publishing](docs/publishing.md)

## Scope and security

The bridge supports one numeric stream with 1–256 channels and shows a bounded sliding window. For continuous recording, use [LabRecorder](https://github.com/labstreaminglayer/App-LabRecorder). The bridge preserves raw LSL timestamps without applying clock correction. The simulator and dashboard are intended for development and inspection. Keep clinical use outside their scope.

The web listener defaults to loopback. LSL uses separate network sockets and carries unencrypted traffic. Use trusted sources and a private network. [Deployment guidance](docs/en/operations.md) · [Security policy](SECURITY.md)

## License

[MIT](LICENSE), Copyright © 2026 Roman Savoshchik. [liblsl](https://github.com/sccn/liblsl/blob/v1.17.7/LICENSE) is separately licensed under MIT. [Gorilla WebSocket](vendor/github.com/gorilla/websocket/LICENSE) is BSD-2-Clause. See [third-party notices](THIRD_PARTY_NOTICES) for additional dependency licenses.
