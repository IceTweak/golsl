# Go API

Import `github.com/IceTweak/golsl/pkg/lsl` for numeric LSL streams. `NewOutlet(info)` publishes `float64` samples. Its metadata accepts 1–256 channels, optional per-channel descriptors, and a finite nominal rate, with zero for irregular streams. `Connect(ctx, selector)` opens one inlet and returns its full `Info`. Use one source ID or both name and type. `ParseInfo` parses an LSL stream-info XML document and fills omitted channel labels.

## Lifetime and buffers

The caller owns each successful inlet and outlet. Keep the pointer, defer `Close()`, and avoid copying the handle. Close is idempotent and native calls on a handle are serialized. Contexts bound `Connect`, `Pull` and `TimeCorrection` separately. Canceling a context leaves an already opened handle available. Discovery checks cancellation between waits of up to 600 ms. Opening, metadata retrieval, pulling, and correction use waits of up to 150 ms per native call. Cancellation waits until control returns from liblsl.

Allocate exactly `Info.ChannelCount` elements for `Pull`. Avoid accessing its buffer while it is in use and copy the values if another consumer needs them beyond the next read. `Push` needs the same number of values and a positive, finite LSL timestamp. Hold that slice unchanged until `Push` returns. `Pull` returns the raw source timestamp. Add the result of `TimeCorrection(ctx)` when you need the timestamp on the receiver's LSL clock.

Use `errors.Is` with `lsl.ErrAmbiguous`, `lsl.ErrClosed`, and the standard context errors. Use `errors.As` with `*lsl.NativeError` to inspect a liblsl operation and error code.

## Native requirements from another module

Enable `CGO_ENABLED=1` with a C compiler and an installed liblsl 1.17.7. Use the [installation paths](install.md) on Linux and pass native compiler/linker flags yourself when building outside this repository. On macOS, set `CGO_CFLAGS` to include the absolute `lsl.framework/Versions/A/include` path. Set `CGO_LDFLAGS` with `-F` and `-Wl,-rpath,` pointing to the framework's parent directory. Use the same liblsl architecture at build time and runtime.

## Runnable round trip

Save this program as `.deps/lsl-example.go` and run `./scripts/go.sh run .deps/lsl-example.go` from a native-enabled checkout. It publishes one irregular sample and reads it back over the native transport. Expect `received 42` followed by the source LSL timestamp.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/IceTweak/golsl/pkg/lsl"
)

func main() {
	if err := roundTrip(); err != nil {
		log.Fatal(err)
	}
}

func roundTrip() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := fmt.Sprintf("golsl-example-%d", os.Getpid())
	out, err := lsl.NewOutlet(lsl.Info{
		Name: "golsl example", Type: "Example", SourceID: id,
		ChannelCount: 1, Synthetic: true,
	})
	if err != nil {
		return err
	}
	defer out.Close()

	in, info, err := lsl.Connect(ctx, lsl.Selector{SourceID: id})
	if err != nil {
		return err
	}
	defer in.Close()

	if err := out.Push([]float64{42}, lsl.LocalClock()); err != nil {
		return err
	}
	values := make([]float64, info.ChannelCount)
	timestamp, err := in.Pull(ctx, values)
	if err != nil {
		return err
	}
	fmt.Printf("received %g at LSL time %.6f s\n", values[0], timestamp)
	return nil
}
```
