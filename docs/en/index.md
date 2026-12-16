# golsl

golsl is a Go monitor for numeric [Lab Streaming Layer](https://labstreaminglayer.readthedocs.io/info/intro.html) (LSL) streams. It discovers one outlet through native liblsl, keeps a bounded sliding window, and serves waveform previews and channel statistics to a local browser. Its simulator supplies synthetic EEG in microvolts for development and testing.

Start with [installation](install.md) and the [quickstart](quickstart.md). Use the [Go API](api.md) to publish or consume LSL directly from your own process. For continuous capture, connect [LabRecorder](https://github.com/labstreaminglayer/App-LabRecorder) to the same outlet and record to XDF. golsl is intended for development and inspection. Keep clinical use and diagnosis outside its scope.

```{toctree}
:maxdepth: 1

install
quickstart
configuration
bci-pipeline
architecture
api
protocol
operations
contributing
```
