# Architecture and window statistics

```text
optional simulator → liblsl outlet → native discovery → liblsl inlet
    → chronological ring → statistics + indexed waveform preview → JSON → browser
```

The wrapper resolves up to two matching outlets, opens one inlet, and retrieves full XML metadata. liblsl converts supported numeric samples to `float64`. The inlet buffer is configured for 4,096 samples with recovery disabled. A lost source requires restarting the bridge to discover a new outlet.

## Window and frames

If the configured window is `T` seconds, its capacity is
`min(ceil(rate × T) + 1, 1_000_000, floor(8_000_000 / channels))`.
The sizing rate is the nominal rate, or 250 Hz for irregular streams. The ring drops samples with timestamps strictly earlier than `newest − T` and overwrites the oldest sample at capacity. Actual coverage can be shorter than `T` during warm-up, gaps, or high throughput.

The bridge computes metrics over every retained sample. While samples arrive, it emits at most eight snapshots per second. Given `N` retained samples and `C` channels, a frame carries at most `min(N, 129, floor(12000 / C) + 1)` waveform points. When downsampling to `P` points it selects index `floor(i × (N − 1) / (P − 1))`, preserving both endpoints. This preview can miss transient peaks. The JSON frame limit is 1 MiB.

## Statistics

The table uses `x₁…xₙ` for one channel's values in the ring.

| Field | Formula |
| --- | --- |
| `mean` | Σxᵢ / n |
| `rms` | √(Σxᵢ² / n) |
| `std` | √(Σ(xᵢ − mean)² / n), population standard deviation |
| `min`, `max` | Smallest and largest sample values |
| `peak_to_peak` | max − min |

The estimated rate is `(n − 1) / (last − first)` for a positive timestamp span and zero otherwise. It measures window arrivals on the source timestamp scale and can differ from the advertised rate. Calculations scale the samples by their maximum absolute value to reduce overflow. Invalid sample shape, NaN, infinity, a regressing timestamp, or non-finite computed statistics fail the bridge before it encodes the frame. Equal timestamps are allowed.

## Synthetic signal and clocks

Per channel, the simulator adds a phase-shifted 10 Hz sine (20 µV amplitude), Gaussian noise, and an optional 20 Hz sine (5 µV amplitude). Phase is `channel_index × π / 16` with a zero-based index. The generator uses sample index divided by nominal rate for signal time. Matching settings and seed reproduce the value sequence for the same build. Go ticker scheduling and acquisition timestamps vary between runs. A delayed ticker can drop ticks.

The simulator stamps samples with `lsl.LocalClock()`. The bridge preserves source LSL timestamps in monotonic-clock seconds, with an arbitrary epoch. It applies neither automatic post-processing nor a clock correction. To align a source to the receiver's LSL clock, add the correction measured for that inlet. Multi-source alignment needs an explicit synchronization policy. [LSL time synchronization](https://labstreaminglayer.readthedocs.io/info/time_synchronization.html)
