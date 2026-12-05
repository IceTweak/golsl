package lsl

// #include <lsl_c.h>
import "C"

import (
	"context"
	"fmt"
	"sync"
	"time"
	"unsafe"
)

const pollInterval = 150 * time.Millisecond

// Inlet owns a liblsl connection. Its methods may be called concurrently.
// The zero value is closed. An Inlet must not be copied.
type Inlet struct {
	mu       sync.Mutex
	handle   C.lsl_inlet
	channels int
}

// Connect discovers a unique stream, opens it, and returns its full metadata.
// Use a context with a deadline to bound discovery when no stream is present.
// The caller owns the inlet on success.
func Connect(ctx context.Context, selector Selector) (*Inlet, Info, error) {
	if err := selector.Validate(); err != nil {
		return nil, Info{}, err
	}
	resolved, err := resolve(ctx, selector)
	if err != nil {
		return nil, Info{}, fmt.Errorf("resolve LSL stream: %w", err)
	}
	defer C.lsl_destroy_streaminfo(resolved)
	count := int(C.lsl_get_channel_count(resolved))
	format := C.lsl_get_channel_format(resolved)
	if count < 1 || count > 256 || format == C.cft_string || format == C.cft_undefined {
		return nil, Info{}, fmt.Errorf("LSL stream must have 1–256 numeric channels")
	}
	handle := C.lsl_create_inlet_ex(resolved, 4096, 1, 0, C.transp_bufsize_samples)
	if handle == nil {
		return nil, Info{}, fmt.Errorf("liblsl create inlet failed")
	}
	in := &Inlet{handle: handle, channels: count}
	info, err := in.open(ctx)
	if err != nil {
		in.Close()
		return nil, Info{}, err
	}
	return in, info, nil
}

func (i *Inlet) open(ctx context.Context) (Info, error) {
	if err := poll(ctx, "open stream", func(wait C.double, code *C.int32_t) (bool, error) {
		C.lsl_open_stream(i.handle, wait, code)
		return *code == 0, nil
	}); err != nil {
		return Info{}, err
	}
	var full C.lsl_streaminfo
	err := poll(ctx, "get full info", func(wait C.double, code *C.int32_t) (bool, error) {
		full = C.lsl_get_fullinfo(i.handle, wait, code)
		return *code == 0, nil
	})
	if full != nil {
		defer C.lsl_destroy_streaminfo(full)
	}
	if err != nil {
		return Info{}, err
	}
	if full == nil {
		return Info{}, fmt.Errorf("liblsl returned no full stream info")
	}
	raw := C.lsl_get_xml(full)
	if raw == nil {
		return Info{}, fmt.Errorf("liblsl returned no stream XML")
	}
	defer C.lsl_destroy_string(raw)
	return ParseInfo(C.GoString(raw))
}

func poll(ctx context.Context, operation string, call func(C.double, *C.int32_t) (bool, error)) error {
	for {
		wait, err := waitTime(ctx, pollInterval)
		if err != nil {
			return fmt.Errorf("liblsl %s: %w", operation, err)
		}
		var code C.int32_t
		done, err := call(wait, &code)
		if err != nil {
			return fmt.Errorf("liblsl %s: %w", operation, err)
		}
		switch code {
		case C.lsl_no_error:
			if done {
				return nil
			}
		case C.lsl_timeout_error:
			continue
		default:
			return nativeError(operation, code)
		}
	}
}

// Pull waits for a sample, writes it into values, and returns its raw timestamp.
// The caller must supply exactly Info.ChannelCount elements and must not access
// the buffer until Pull completes.
func (i *Inlet) Pull(ctx context.Context, values []float64) (float64, error) {
	var timestamp C.double
	err := i.read(ctx, "pull sample", func(wait C.double, code *C.int32_t) (bool, error) {
		if len(values) != i.channels {
			return false, fmt.Errorf("pull buffer has %d elements, want %d", len(values), i.channels)
		}
		timestamp = C.lsl_pull_sample_d(i.handle, (*C.double)(unsafe.Pointer(&values[0])), C.int32_t(len(values)), wait, code)
		return timestamp != 0, nil
	})
	return float64(timestamp), err
}

// TimeCorrection returns the offset in seconds to add to a remote timestamp
// to express it on the local LSL clock.
func (i *Inlet) TimeCorrection(ctx context.Context) (float64, error) {
	var correction C.double
	err := i.read(ctx, "time correction", func(wait C.double, code *C.int32_t) (bool, error) {
		correction = C.lsl_time_correction(i.handle, wait, code)
		return *code == 0, nil
	})
	return float64(correction), err
}

func (i *Inlet) read(ctx context.Context, operation string, call func(C.double, *C.int32_t) (bool, error)) error {
	return poll(ctx, operation, func(_ C.double, code *C.int32_t) (bool, error) {
		i.mu.Lock()
		defer i.mu.Unlock()
		if i.handle == nil {
			return false, ErrClosed
		}
		wait, err := waitTime(ctx, pollInterval)
		if err != nil {
			return false, err
		}
		return call(wait, code)
	})
}

// Close releases the native handle. It is safe to call more than once.
func (i *Inlet) Close() {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.handle != nil {
		C.lsl_destroy_inlet(i.handle)
		i.handle = nil
	}
}
