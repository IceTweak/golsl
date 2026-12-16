package lsl

// #include <lsl_c.h>
import "C"

import (
	"fmt"
	"strings"
	"sync"
	"unsafe"
)

// Outlet owns a native liblsl publisher. Its methods may be called concurrently.
// The zero value is closed. An Outlet must not be copied.
type Outlet struct {
	mu       sync.Mutex
	handle   C.lsl_outlet
	channels int
}

// NewOutlet advertises a stream of float64 samples. ChannelMetadata may be
// omitted or may contain one entry per channel. The caller owns the outlet.
func NewOutlet(info Info) (*Outlet, error) {
	if err := info.validate(); err != nil {
		return nil, err
	}
	if strings.ContainsRune(info.Name+info.Type+info.SourceID, 0) {
		return nil, fmt.Errorf("LSL outlet name, type, and source ID must not contain NUL")
	}
	if count := len(info.ChannelMetadata); count != 0 && count != info.ChannelCount {
		return nil, fmt.Errorf("LSL outlet has metadata for %d channels, want %d", count, info.ChannelCount)
	}
	name, freeName := cString(info.Name)
	defer freeName()
	kind, freeKind := cString(info.Type)
	defer freeKind()
	source, freeSource := cString(info.SourceID)
	defer freeSource()
	handle := C.lsl_create_streaminfo(name, kind, C.int32_t(info.ChannelCount), C.double(info.RateHz), C.cft_double64, source)
	if handle == nil {
		return nil, fmt.Errorf("liblsl create stream info failed")
	}
	defer C.lsl_destroy_streaminfo(handle)

	desc := C.lsl_get_desc(handle)
	channels := appendNode(desc, "channels")
	for _, channel := range info.ChannelMetadata {
		node := appendNode(channels, "channel")
		for _, field := range []struct{ key, value string }{
			{"label", channel.Label}, {"unit", channel.Unit}, {"type", channel.Type},
		} {
			if err := appendValue(node, field.key, field.value); err != nil {
				return nil, err
			}
		}
	}
	if info.Synthetic {
		if err := appendValue(desc, "synthetic", "true"); err != nil {
			return nil, err
		}
	}
	if info.BCI != nil {
		node := appendNode(desc, "bci")
		for _, field := range []struct{ key, value string }{{"schema", info.BCI.Schema}, {"estimator", info.BCI.Estimator}, {"bands", info.BCI.Bands}, {"clock", info.BCI.Clock}, {"window", info.BCI.Window}} {
			if err := appendValue(node, field.key, field.value); err != nil {
				return nil, err
			}
		}
	}
	out := C.lsl_create_outlet(handle, 0, 2)
	if out == nil {
		return nil, fmt.Errorf("liblsl create outlet failed")
	}
	return &Outlet{handle: out, channels: info.ChannelCount}, nil
}

func appendNode(node C.lsl_xml_ptr, name string) C.lsl_xml_ptr {
	key, free := cString(name)
	defer free()
	return C.lsl_append_child(node, key)
}

func appendValue(node C.lsl_xml_ptr, name, value string) error {
	if strings.ContainsRune(value, 0) {
		return fmt.Errorf("LSL metadata %s contains NUL", name)
	}
	key, freeKey := cString(name)
	defer freeKey()
	field, freeField := cString(value)
	defer freeField()
	if C.lsl_empty(C.lsl_append_child_value(node, key, field)) != 0 {
		return fmt.Errorf("liblsl append metadata field %s failed", name)
	}
	return nil
}

// Push publishes one sample with a positive, finite timestamp in LSL seconds.
// The caller must pass one value per channel and keep the buffer unchanged
// until Push returns.
func (o *Outlet) Push(values []float64, timestamp float64) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.handle == nil {
		return fmt.Errorf("push sample: %w", ErrClosed)
	}
	if len(values) != o.channels {
		return fmt.Errorf("LSL sample has %d values, want %d", len(values), o.channels)
	}
	if !finite(timestamp) || timestamp <= 0 {
		return fmt.Errorf("LSL sample timestamp must be finite and positive, got %g", timestamp)
	}
	code := C.lsl_push_sample_dt(o.handle, (*C.double)(unsafe.Pointer(&values[0])), C.double(timestamp))
	if code != 0 {
		return nativeError("push sample", code)
	}
	return nil
}

// Close releases the native handle. It is safe to call more than once.
func (o *Outlet) Close() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.handle != nil {
		C.lsl_destroy_outlet(o.handle)
		o.handle = nil
	}
}
