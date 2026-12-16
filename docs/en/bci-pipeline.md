# BCI pipeline

`pipeline` consumes one LSL stream and publishes per-channel band powers.
Legacy `demo`, `sim`, and `bridge` modes retain their existing roles.
The simulator is a synthetic development fixture, not hardware validation.

## Run

After [installation](install.md), start the fixture in one terminal:

```sh
./bin/golsl sim -name 'golsl EEG' -source-id demo-eeg
```

In another terminal, connect by source ID:

```sh
./bin/golsl pipeline -source-id demo-eeg -window 2s -discovery-timeout 10s
```

Alternatively select by `-name 'golsl EEG' -type EEG`.
Pipeline flags are `-source-id`, `-name`, `-type`, `-window`, `-feature-hop`, and `-discovery-timeout`.
This mode does not accept `-listen` and starts no HTTP server or feature UI.
Synthetic controls (`-channels`, `-rate`, `-seed`, `-noise`, `-beta`) belong to `sim`/`demo`.

## Processing and output

The default window is 2 s; `-feature-hop` defaults to 500 ms and must be between 1 ms and the window duration. Both must span integral sample counts.
Input requires 1–128 channels, channel metadata, and a nominal rate above 60 Hz.
Units `V`, `mV`, `uV`, and `µV` are converted to µV; unknown units fail.
Intersample intervals outside ±25% of the nominal interval reset the window; clock-generation changes also reset it.
Each full window is mean-centered and weighted with a periodic Hann window; there are no online filters.
Absolute alpha [8,13) Hz and beta [13,30) Hz powers use FFT bin centers and are reported in µV².
Output type is `BCIFeatures`, name is `<input name> powers`, and source ID is `bci-v1-<SHA-256 hex digest>`, derived from input metadata and the window/hop sample counts. Input UID is included only when the input source ID is empty.
Channels follow input order, with `<label>:alpha_power` then `<label>:beta_power`; the nominal output rate is the input rate divided by the hop sample count (2 Hz with the default hop).
The timestamp is the raw window end plus measured clock offset, on the local LSL clock; the synthetic marker is preserved.
Raw and required-sink queues each hold four items; queue overflow or pool exhaustion fails explicitly instead of silently dropping data.
