# 安装

需要 Go 1.26.0 或更新版本及其最新安全补丁，以及原生 C 工具链。在 [IceTweak/golsl](https://github.com/IceTweak/golsl) 源码目录的根目录运行以下命令。`scripts/go.sh` 会启用 cgo，并将 Go 缓存和构建临时文件放入 `.deps/`。

## macOS

在 arm64 或 x86-64 上，根据需要运行 `xcode-select --install` 安装 Xcode 命令行工具。

```sh
./scripts/bootstrap-liblsl.sh
mkdir -p bin
./scripts/go.sh build -o bin/golsl ./cmd/golsl
```

脚本按固定的 SHA-256 校验 liblsl 1.17.7 官方安装包，并将通用框架解压到 `.deps/lsl.framework`，无需系统级安装。离线构建时，请把 `liblsl-1.17-Darwin-universal.pkg` 的路径作为脚本的第一个参数。二进制文件会到原构建目录查找框架，请保留该路径。

## Linux

引导脚本支持使用 glibc 的 x86-64 和 arm64 Linux。需要 C 编译器、curl 及标准归档工具。在 Ubuntu 24.04 上可运行 `sudo apt-get install build-essential curl ca-certificates`。

```sh
./scripts/bootstrap-liblsl.sh
mkdir -p bin
./scripts/go.sh build -o bin/golsl ./cmd/golsl
```

同一个脚本会校验对应架构的 liblsl 1.17.7 归档，并解压到 `.deps/liblsl`。离线构建时，将[上游发布页](https://github.com/sccn/liblsl/releases/tag/v1.17.7)中对应架构的 `liblsl-1.17.7-jammy_amd64.tar.gz` 或 `liblsl-1.17.7-jammy_arm64.tar.gz` 路径传给脚本。`scripts/go.sh` 会自动设置仓库内的头文件、链接目录和运行时搜索路径。

如果系统已安装兼容的 liblsl 头文件和共享库，可跳过引导脚本。使用其他安装前缀时，设置 `CGO_CFLAGS="-I/prefix/include"` 和 `CGO_LDFLAGS="-L/prefix/lib -Wl,-rpath,/prefix/lib"`。用 `ldd bin/golsl` 查看运行时库的解析路径。Go 和 C 编译器的目标架构须与 liblsl 相同。

接下来请阅读[快速入门](quickstart.md)。
