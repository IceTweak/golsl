# Security policy

## Supported versions

golsl is pre-1.0. Security fixes target the current `main` branch. There are
currently no maintained release branches.

## Reporting a vulnerability

Report suspected vulnerabilities through a [private GitHub security advisory](https://github.com/IceTweak/golsl/security/advisories/new).
Include the commit or version, platform, liblsl version, what you observed,
and steps to reproduce the behavior with synthetic data. Keep credentials,
private recordings, and personal data out of the report.

If private reporting is unavailable, open a [GitHub issue](https://github.com/IceTweak/golsl/issues/new)
requesting a private reporting channel. Keep vulnerability details and
reproduction steps private until a channel is available and disclosure is
coordinated.

## Network and data boundaries

- The demo HTTP dashboard and WebSocket bind to localhost by default. Native
  LSL discovery and sample transport can reach the network independently of
  that address. Native LSL traffic is plaintext. Use a trusted or isolated
  network for discovery and streaming.
- The demo generates synthetic EEG-like data and marks that provenance in
  stream metadata. For external streams, the synthetic flag comes from the
  publisher and is unverified. golsl is designed for development and research
  demonstrations, with no clinical validation or diagnostic claims.
- The wrapper and dashboard preserve raw timestamps in seconds on the source
  LSL clock. The wrapper exposes clock correction separately. Treat timestamps
  as source-clock values and apply appropriate synchronization before
  comparing timestamps from different clocks.
