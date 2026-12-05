#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
DEPS="$ROOT/.deps"
VERSION=1.17.7
PLATFORM=$(uname -s)
if [ "$#" -gt 1 ]; then
    echo "Usage: $0 [path-to-pinned-liblsl-archive]" >&2
    exit 2
fi

case "$PLATFORM:$(uname -m)" in
    Darwin:arm64|Darwin:x86_64)
        ASSET="liblsl-1.17-Darwin-universal.pkg"
        ASSET_ID=402041147
        SHA256=b3f1a07c0f73fa60ca0beea4abece1b8465a2f5a223d4ad446dbfe725dc4a4fb
        TARGET="$DEPS/lsl.framework"
        HEADER=Versions/A/include/lsl_c.h
        LIBRARY=Versions/A/lsl
        ;;
    Linux:x86_64)
        ASSET="liblsl-$VERSION-jammy_amd64.tar.gz"
        ASSET_ID=402038667
        SHA256=a73dfca12aaffe65d22599032fa6ba683e9a54e2f8e4212cfdb05d5854b86bec
        ;;
    Linux:aarch64|Linux:arm64)
        ASSET="liblsl-$VERSION-jammy_arm64.tar.gz"
        ASSET_ID=402037579
        SHA256=73512bd00c6c4ad88f9a4269ca3f2e42520bdb69ce52014e19690baae6496acb
        ;;
    *)
        echo "liblsl bootstrap supports macOS and Ubuntu 22.04 or compatible Linux on arm64 and x86_64." >&2
        exit 2
        ;;
esac
if [ "$PLATFORM" = Linux ]; then
    TARGET="$DEPS/liblsl"
    HEADER=include/lsl_c.h
    LIBRARY="lib/liblsl.so.$VERSION"
fi

installed() {
    [ -f "$1/$HEADER" ] && [ -f "$1/$LIBRARY" ] || return 1
    if [ "$PLATFORM" = Darwin ]; then
        [ "$(/usr/libexec/PlistBuddy -c 'Print :CFBundleVersion' "$1/Versions/A/Resources/Info.plist")" = "$VERSION" ]
    else
        [ -f "$1/lib/liblsl.so" ] && [ -f "$1/lib/liblsl.so.2" ]
    fi
}

if [ "$#" -eq 0 ] && installed "$TARGET"; then
    echo "liblsl is already available in $TARGET"
    exit 0
fi

mkdir -p "$DEPS"
STAGE=$(mktemp -d "$DEPS/liblsl-bootstrap.XXXXXXXX")
trap 'rm -rf "$STAGE"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
export TMPDIR="$STAGE"

download() {
    curl --fail --location --retry 2 --connect-timeout 10 --max-time 120 "$@" -o "$STAGE/$ASSET"
}

if [ "$#" -eq 1 ]; then
    cp "$1" "$STAGE/$ASSET"
elif ! download "https://github.com/sccn/liblsl/releases/download/v$VERSION/$ASSET"; then
    download -H 'Accept: application/octet-stream' "https://api.github.com/repos/sccn/liblsl/releases/assets/$ASSET_ID"
fi

if [ "$PLATFORM" = Darwin ]; then
    (cd "$STAGE" && printf '%s  %s\n' "$SHA256" "$ASSET" | shasum -a 256 -c -)
    pkgutil --expand-full "$STAGE/$ASSET" "$STAGE/expanded"
    SOURCE="$STAGE/expanded/org.labstreaminglayer.liblsl.pkg/Payload/lsl.framework"
    ARCHS=$(lipo -archs "$SOURCE/$LIBRARY")
    for ARCH in arm64 x86_64; do
        case " $ARCHS " in
            *" $ARCH "*) ;;
            *) echo "liblsl framework is missing $ARCH" >&2; exit 1 ;;
        esac
    done
else
    (cd "$STAGE" && printf '%s  %s\n' "$SHA256" "$ASSET" | sha256sum -c -)
    tar -xzf "$STAGE/$ASSET" -C "$STAGE"
    SOURCE="$STAGE/${ASSET%.tar.gz}"
fi
if ! installed "$SOURCE"; then
    echo "The pinned archive did not contain a complete liblsl $VERSION installation." >&2
    exit 1
fi

if installed "$TARGET"; then
    echo "Verified the pinned archive; liblsl is already available in $TARGET"
    exit 0
fi
if [ -e "$TARGET" ] || [ -L "$TARGET" ]; then
    echo "Incomplete or different liblsl installation at $TARGET; move it aside and rerun." >&2
    exit 1
fi
mv "$SOURCE" "$TARGET"
echo "Installed liblsl $VERSION in $TARGET"
