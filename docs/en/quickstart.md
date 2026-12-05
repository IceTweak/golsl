# Quickstart

After [building](install.md), start a simulator and bridge in one process.

```sh
./bin/golsl demo
```

Open [EEG Monitor](http://127.0.0.1:8080/). Expect eight traces and a rolling statistics table. The simulator publishes a real LSL outlet at a nominal 250 Hz. The bridge discovers that outlet before opening HTTP. Stop with Ctrl+C.

## Separate publisher and bridge

Start the publisher in one terminal.

```sh
./bin/golsl sim -name 'golsl EEG' -source-id demo-eeg
```

Connect in another terminal by ID.

```sh
./bin/golsl bridge -source-id demo-eeg
```

To select the same outlet by name and type, stop that bridge and run `./bin/golsl bridge -name 'golsl EEG' -type EEG`. The commands also work with a compatible external numeric outlet. For an orderly stop, shut down the bridge before closing the publisher.

Check HTTP reachability with `curl -fsS http://127.0.0.1:8080/healthz`. For a check that also reads WebSocket frames and observes window rollover, use the [smoke test](contributing.md). See [configuration](configuration.md) for flags.
