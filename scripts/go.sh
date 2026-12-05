#!/bin/sh
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
DEPS="$ROOT/.deps"
mkdir -p "$DEPS/go-cache" "$DEPS/go-mod" "$DEPS/tmp"
export GOCACHE="$DEPS/go-cache"
export GOMODCACHE="$DEPS/go-mod"
export GOTMPDIR="$DEPS/tmp"
export TMPDIR="$GOTMPDIR"
export CGO_ENABLED=1

# macOS uses the cgo directives in pkg/lsl for the local framework.
# A system liblsl installation on Linux also works through the default paths.
if [ "$(uname -s)" = Linux ] && [ -f "$DEPS/liblsl/include/lsl_c.h" ]; then
    NATIVE="$DEPS/liblsl"
    export CGO_CFLAGS="${CGO_CFLAGS:+$CGO_CFLAGS }\"-I$NATIVE/include\""
    export CGO_LDFLAGS="${CGO_LDFLAGS:+$CGO_LDFLAGS }\"-L$NATIVE/lib\" \"-Wl,-rpath,$NATIVE/lib\""
fi

cd "$ROOT"
exec go "$@"
