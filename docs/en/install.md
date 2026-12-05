# Installation

Use Go 1.26.0 or later with current security patches and a native C toolchain. Run the commands from a checkout of [IceTweak/golsl](https://github.com/IceTweak/golsl). `scripts/go.sh` enables cgo and places Go caches and temporary files under `.deps/`.

## macOS

On arm64 or x86-64, install Xcode Command Line Tools with `xcode-select --install` if needed.

```sh
./scripts/bootstrap-liblsl.sh
mkdir -p bin
./scripts/go.sh build -o bin/golsl ./cmd/golsl
```

The bootstrap verifies the SHA-256 of the official liblsl 1.17.7 package and extracts its universal framework to `.deps/lsl.framework` without a system installation. For an offline build, pass the path to `liblsl-1.17-Darwin-universal.pkg` as the first argument. The binary's default runtime search path points to the framework in the build checkout. Keep the framework in place.

## Linux

The bootstrap supports glibc Linux on x86-64 and arm64. Install a C compiler, curl and standard archive tools. On Ubuntu 24.04 use `sudo apt-get install build-essential curl ca-certificates`.

```sh
./scripts/bootstrap-liblsl.sh
mkdir -p bin
./scripts/go.sh build -o bin/golsl ./cmd/golsl
```

The same bootstrap verifies and unpacks the matching liblsl 1.17.7 archive into `.deps/liblsl`. For an offline build, pass the matching `liblsl-1.17.7-jammy_amd64.tar.gz` or `liblsl-1.17.7-jammy_arm64.tar.gz` from the [upstream release](https://github.com/sccn/liblsl/releases/tag/v1.17.7). With `scripts/go.sh`, the checkout-local headers, link directory, and runtime search path are set automatically.

If you use a compatible system liblsl with headers and a shared library, skip the bootstrap. For a library installed to a different prefix, set `CGO_CFLAGS="-I/prefix/include"` and `CGO_LDFLAGS="-L/prefix/lib -Wl,-rpath,/prefix/lib"`. Use `ldd bin/golsl` to inspect the runtime library path. Go, the C compiler, and liblsl must agree on the target architecture.

Continue to the [quickstart](quickstart.md).
