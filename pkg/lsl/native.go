package lsl

/*
#cgo darwin CFLAGS: -I${SRCDIR}/../../.deps/lsl.framework/Versions/A/include
#cgo darwin LDFLAGS: -F${SRCDIR}/../../.deps -framework lsl -Wl,-rpath,${SRCDIR}/../../.deps
#cgo linux LDFLAGS: -llsl
#include <lsl_c.h>
#include <stdlib.h>
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unsafe"
)

var (
	// ErrAmbiguous indicates that discovery found multiple matching streams.
	ErrAmbiguous = errors.New("multiple LSL streams match selector")
	// ErrClosed indicates that a handle is closed or was never opened.
	ErrClosed = errors.New("LSL handle closed")
)

// Selector matches a stream by source ID or by the combination of name and type.
type Selector struct {
	SourceID string
	Name     string
	Type     string
}

// Validate checks that the selector uses exactly one supported form.
func (s Selector) Validate() error {
	if strings.ContainsRune(s.SourceID+s.Name+s.Type, 0) {
		return fmt.Errorf("LSL selector contains NUL")
	}
	if (s.SourceID != "" && s.Name == "" && s.Type == "") ||
		(s.SourceID == "" && s.Name != "" && s.Type != "") {
		return nil
	}
	return fmt.Errorf("select an LSL stream by source ID or by both name and type")
}

// LocalClock returns the local LSL clock in seconds, suitable for timestamping samples.
func LocalClock() float64 { return float64(C.lsl_local_clock()) }

// NativeError reports an operation failure and its liblsl error code.
type NativeError struct {
	Op   string
	Code int32
}

func (e *NativeError) Error() string {
	reason := "unknown error"
	switch e.Code {
	case C.lsl_timeout_error:
		reason = "timed out"
	case C.lsl_lost_error:
		reason = "stream lost"
	case C.lsl_argument_error:
		reason = "invalid argument"
	case C.lsl_internal_error:
		reason = "internal error"
	}
	return fmt.Sprintf("liblsl %s: %s (%d)", e.Op, reason, e.Code)
}

func nativeError(operation string, code C.int32_t) error {
	return &NativeError{Op: operation, Code: int32(code)}
}

func waitTime(ctx context.Context, maximum time.Duration) (C.double, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if deadline, ok := ctx.Deadline(); ok {
		maximum = min(maximum, time.Until(deadline))
	}
	return C.double(max(maximum, 0).Seconds()), nil
}

func cString(value string) (*C.char, func()) {
	pointer := C.CString(value)
	return pointer, func() { C.free(unsafe.Pointer(pointer)) }
}

func xpathLiteral(s string) string {
	if !strings.Contains(s, "'") {
		return "'" + s + "'"
	}
	if !strings.Contains(s, `"`) {
		return `"` + s + `"`
	}
	return "concat('" + strings.Join(strings.Split(s, "'"), `',"'",'`) + "')"
}

func resolve(ctx context.Context, selector Selector) (C.lsl_streaminfo, error) {
	var results [2]C.lsl_streaminfo
	var search func(C.double) C.int32_t
	if selector.SourceID != "" && !strings.ContainsAny(selector.SourceID, `'"`) {
		prop, freeProp := cString("source_id")
		defer freeProp()
		value, freeValue := cString(selector.SourceID)
		defer freeValue()
		search = func(wait C.double) C.int32_t {
			return C.lsl_resolve_byprop(&results[0], 2, prop, value, 2, wait)
		}
	} else {
		predicate := "source_id=" + xpathLiteral(selector.SourceID)
		if selector.SourceID == "" {
			predicate = "name=" + xpathLiteral(selector.Name) + " and type=" + xpathLiteral(selector.Type)
		}
		value, freeValue := cString(predicate)
		defer freeValue()
		search = func(wait C.double) C.int32_t {
			return C.lsl_resolve_bypred(&results[0], 2, value, 2, wait)
		}
	}
	for {
		wait, err := waitTime(ctx, 600*time.Millisecond)
		if err != nil {
			return nil, err
		}
		count := search(wait)
		if count < 0 {
			return nil, nativeError("resolve", count)
		}
		if count == 1 && ctx.Err() == nil {
			return results[0], nil
		}
		for _, result := range results[:int(count)] {
			C.lsl_destroy_streaminfo(result)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if count > 1 {
			return nil, ErrAmbiguous
		}
	}
}
