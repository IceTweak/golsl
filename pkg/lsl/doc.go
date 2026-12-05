// Package lsl connects to and publishes numeric Lab Streaming Layer streams
// using cgo and liblsl 1.17.7. It supports streams with 1–256 channels and
// converts incoming numeric samples to float64.
//
// Install the liblsl headers and shared library and enable cgo. On Linux,
// liblsl must be on the compiler, linker, and runtime library search paths.
// On macOS, use lsl.framework. When building outside this repository, set
// CGO_CFLAGS to include the framework's Versions/A/include directory and
// CGO_LDFLAGS to include -F and -Wl,-rpath for its parent directory.
//
// Connect and NewOutlet return handles owned by the caller. Close each handle
// after use, and do not copy it. Contexts bound individual calls. Canceling a
// context does not close a successfully created handle. Blocking calls check
// cancellation between native waits. Discovery uses waits of up to 600 ms.
// Inlet operations use waits of up to 150 ms.
//
// Pull returns the raw source timestamp, in seconds on the source's LSL clock.
// TimeCorrection reports a separate offset to the local LSL clock. The package
// never applies that offset automatically.
package lsl
