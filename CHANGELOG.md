# Changelog

## Unreleased

Changes prepared for the initial source-only v0.1.0 release.

- Run the eight-channel synthetic EEG demo at a nominal 250 Hz, or run the simulator and stream bridge in separate processes.
- Select a numeric LSL stream by source ID or by name and type. Keep source timestamps throughout the rolling window.
- Inspect per-channel mean, RMS, standard deviation, minimum, maximum and peak-to-peak amplitude in the browser. WebSocket snapshots carry stream metadata, full-window statistics and a bounded waveform preview.
- Build against liblsl 1.17.7 using the native dependency bootstrap. See the [draft release notes](docs/releases/v0.1.0.md) for prerequisites and test coverage.
