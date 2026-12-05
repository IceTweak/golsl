# Command-line configuration

`golsl [demo|sim|bridge] [flags]` defaults to `demo` if the subcommand is omitted. Use `golsl <mode> -help` to inspect its flags. Invalid arguments exit with status 2. Runtime failures exit with status 1.

| Mode | Behavior |
| --- | --- |
| `demo` | Publishes synthetic EEG and connects its bridge to the new outlet by source ID. |
| `sim` | Publishes synthetic EEG only. |
| `bridge` | Connects to one existing numeric outlet and serves HTTP and WebSocket. |

| Flag | Modes | Default and constraints |
| --- | --- | --- |
| `-listen` | demo, bridge | `127.0.0.1:8080`. A nonempty TCP address. Use `127.0.0.1:0` for a free local port and read the printed address. |
| `-window` | demo, bridge | `2s`. Go duration from `1ms` to `30s`, inclusive. |
| `-discovery-timeout` | demo, bridge | `10s`. Positive Go duration covering discovery, open, and full metadata retrieval. |
| `-source-id` | all | demo/sim use `golsl-sim-<PID>` when empty. In bridge, use a nonempty ID alone or leave it empty and set both name and type. |
| `-name` | all | demo/sim use `golsl Synthetic EEG` when empty. In bridge, required with `-type` for a name/type selection. |
| `-type` | bridge | Empty. Required with `-name` when selecting by name and type. Simulator outlets always use `EEG`. |
| `-channels` | demo, sim | `8`. Integer from 1 to 256. |
| `-rate` | demo, sim | `250`. Finite nominal samples per second, 50–2000. |
| `-seed` | demo, sim | `42`. Unsigned 64-bit noise seed. |
| `-noise` | demo, sim | `2`. Finite Gaussian noise standard deviation in µV, 0–1000. |
| `-beta` | demo, sim | `false`. Add a 20 Hz component when enabled. |

A bridge rejects a discovery result with multiple matches. Prefer a unique source ID when several outlets share a name and type. Use [operations](operations.md) to diagnose network or permission issues.
