# HTTP and WebSocket protocol

| Request | Response |
| --- | --- |
| `GET /` | Embedded dashboard with local CSS and JavaScript assets. |
| `GET /healthz` | HTTP 200, JSON `{"status":"ok"}`. Confirms the HTTP listener responds. |
| `GET /ws` | WebSocket upgrade. A text message contains one JSON snapshot. |

Clients can passively read messages and must handle WebSocket ping/pong. Frames are emitted when samples arrive. The server allows 16 clients and queues two frames per client. It disconnects a client when its queue fills or a write times out. On reconnect, wait for the next snapshot.

## Frame schema

| Path | JSON type | Meaning |
| --- | --- | --- |
| `stream` | object | Metadata for the connected outlet. |
| `stream.name`, `stream.type`, `stream.source_id`, `stream.uid` | string | LSL name, type, source identifier, and outlet instance identifier. |
| `stream.channel_count` | integer | 1–256 channels. |
| `stream.nominal_rate_hz` | number | Advertised samples per second. Zero denotes an irregular stream. |
| `stream.channels` | array of objects | One descriptor per channel. Each descriptor has string fields `label`, `unit`, and `type`. Empty labels become `CH1`, `CH2`, etc. Units come from the source. |
| `stream.synthetic` | boolean | True when the source sets its XML `desc/synthetic` marker to `true` or `1`. |
| `window_seconds` | number | Configured window duration, even during warm-up. |
| `metrics.count` | integer | Number of retained samples, including omitted preview points. |
| `metrics.first_timestamp`, `metrics.last_timestamp` | number | Oldest and newest retained timestamps in source clock seconds. |
| `metrics.rate_hz` | number | Rate estimated from sample count and timestamp span. |
| `metrics.channels` | array of objects | One object per channel, with finite numbers `mean`, `rms`, `std`, `min`, `max`, and `peak_to_peak` in source units. |
| `samples` | array of objects | Ordered waveform preview. Each point has a numeric `timestamp` and an array of numeric `values`. |

The channel order is identical across descriptors, metrics, and sample values. See [window statistics](architecture.md) for the exact sample selection and formulas.

```json
{
  "stream": {
    "name": "golsl EEG",
    "type": "EEG",
    "source_id": "demo-eeg",
    "uid": "lsl-instance-id",
    "channel_count": 1,
    "nominal_rate_hz": 250,
    "channels": [{"label": "Fp1", "unit": "µV", "type": "EEG"}],
    "synthetic": true
  },
  "window_seconds": 2,
  "metrics": {
    "count": 2,
    "first_timestamp": 182.25,
    "last_timestamp": 182.254,
    "rate_hz": 250,
    "channels": [
      {"mean": 0, "rms": 2, "std": 2, "min": -2, "max": 2, "peak_to_peak": 4}
    ]
  },
  "samples": [
    {"timestamp": 182.25, "values": [-2]},
    {"timestamp": 182.254, "values": [2]}
  ]
}
```
