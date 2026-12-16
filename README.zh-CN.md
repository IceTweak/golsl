# golsl

[English](README.md) · [Русский](README.ru.md)

golsl 可在本地浏览器中监视 [Lab Streaming Layer](https://labstreaminglayer.readthedocs.io/info/intro.html) 数值流。程序借助原生 liblsl 发现并接收数据，计算滑动窗口中的通道统计，并通过 WebSocket 提供波形预览。内置模拟器可生成供开发和测试使用的合成脑电数据。

## 安装并运行

需要 Go 1.26.0 或更新版本及其最新安全补丁，并安装 C 编译器。引导脚本会校验并解压 liblsl 1.17.7，支持 arm64 和 x86-64 上的 macOS 及 glibc Linux。请在仓库根目录执行以下命令。[安装详情](docs/zh_CN/install.md)

```sh
./scripts/bootstrap-liblsl.sh
mkdir -p bin
./scripts/go.sh build -o bin/golsl ./cmd/golsl
./bin/golsl demo
```

打开 [EEG Monitor](http://127.0.0.1:8080/)。演示默认以 250 Hz 的标称采样率，通过真实的 LSL 输出端和输入端传输八个合成通道。按 Ctrl+C 停止。

| 模式 | 用法 |
| --- | --- |
| `demo` | 在同一进程中启动模拟器和桥接服务。这是默认模式。 |
| `sim` | 将合成脑电发布为 LSL 流，例如 `./bin/golsl sim -source-id demo-eeg`。 |
| `bridge` | 监视一个已有的 LSL 流。在另一个终端运行 `./bin/golsl bridge -source-id demo-eeg`，也可同时指定 `-name` 和 `-type`。 |

## 库与文档

实验性 `pipeline` 模式需显式启用，通过 LSL 发布 alpha/beta 功率，不提供 HTTP 服务或特征界面。BCI API 和特征格式可能变化。[Pipeline 指南](docs/zh_CN/bci-pipeline.md) · [仅源码 v0.1.0 发布说明](docs/releases/v0.1.0.md)

在启用了 cgo 的 Go 模块中导入 `github.com/IceTweak/golsl/pkg/lsl`。使用 `lsl.NewOutlet` 和 `Outlet.Push` 发布采样，使用 `lsl.Connect` 和 `Inlet.Pull` 接收采样。用完后关闭返回的句柄。[Go API 和可运行示例](docs/zh_CN/api.md)

[文档](docs/zh_CN/index.md) · [命令行选项](docs/zh_CN/configuration.md) · [HTTP 与 WebSocket 协议](docs/zh_CN/protocol.md) · [测试](docs/zh_CN/contributing.md) · [Read the Docs 发布](docs/publishing.md)

## 使用范围与安全

桥接服务监视一个包含 1 至 256 个通道的数值流，并提供有限容量的滑动窗口。需要连续记录时，请使用 [LabRecorder](https://github.com/labstreaminglayer/App-LabRecorder)。桥接服务保留原始 LSL 时间戳，不执行时钟校正。模拟器和面板面向开发和观测，临床诊断不在项目范围内。

Web 服务默认绑定环回地址。LSL 使用独立套接字，传输未加密。请在私有网络中使用可信的数据源。[安全部署说明](docs/zh_CN/operations.md) · [安全政策](SECURITY.md)

## 许可证

[MIT](LICENSE)，Copyright © 2026 Roman Savoshchik。[liblsl](https://github.com/sccn/liblsl/blob/v1.17.7/LICENSE) 单独采用 MIT 许可证，[Gorilla WebSocket](vendor/github.com/gorilla/websocket/LICENSE) 采用 BSD-2-Clause。 其他依赖的许可证见[第三方声明](THIRD_PARTY_NOTICES)。
