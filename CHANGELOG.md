# Changelog

## Unreleased

## v0.1.0

Initial source-only release candidate; no prebuilt binaries or bundled liblsl.

- Run the eight-channel synthetic EEG demo at a nominal 250 Hz, or run the simulator and stream bridge in separate processes.
- Select a numeric LSL stream by source ID or by name and type. Keep source timestamps throughout the rolling window.
- Inspect per-channel mean, RMS, standard deviation, minimum, maximum and peak-to-peak amplitude in the browser. WebSocket snapshots carry stream metadata, full-window statistics and a bounded waveform preview.
- Opt in to the experimental `pipeline` mode to publish per-channel absolute alpha [8,13) Hz and beta [13,30) Hz powers in µV² as an LSL `BCIFeatures` stream. The BCI API and feature schema are experimental and may change.
- Keep the existing `demo`, `sim`, and `bridge` monitor workflow. The pipeline has no HTTP server or feature UI and applies no online filters.
- Build against liblsl 1.17.7 using the separate native dependency bootstrap. See the [release notes](docs/releases/v0.1.0.md) for clock semantics, limitations, prerequisites and recorded local verification.
