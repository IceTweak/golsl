# 部署安全与故障排查

## 网络边界

请在私有网络或经配置的 VPN 中使用可信的 LSL 发布端。LSL 通过 UDP 多播、广播或单播发现输出端，采样经 TCP 传输，时钟偏移经 UDP 测量。通常使用 UDP 16571 进行发现，服务端口范围为 TCP/UDP 16572–16603。更改防火墙前应核对实际 liblsl 配置。LSL 使用未加密的传输，来源标识符仅用于筛选，无法验证身份。[LSL 网络配置](https://labstreaminglayer.readthedocs.io/info/network-connectivity.html)

HTTP 和 WebSocket 默认绑定环回地址。`-listen` 只控制 Web 监听地址，LSL 使用自己的套接字。桥接服务没有内置的 TLS 或身份验证。如果浏览器发送了 WebSocket `Origin`，Gorilla 会检查其中的主机是否与请求主机相同。远程访问 Web 服务时，请使用具备身份验证和 TLS 的私有反向代理，保留 Origin 检查和 WebSocket 升级功能，并限制对后端的直接访问。敏感数据和可识别个人的元数据应保留在可信环境中。[安全政策](https://github.com/IceTweak/golsl/blob/main/SECURITY.md)

## 排障

| 现象 | 检查项 |
| --- | --- |
| 缺少 `lsl_c.h`，或链接器找不到 liblsl | 检查[安装步骤](install.md)，确认 cgo 已启用且头文件与库匹配，编译器目标架构与库一致。 |
| 运行时找不到 liblsl | macOS 上运行 `otool -L bin/golsl`，检查原构建目录内的框架。Linux 上运行 `ldd bin/golsl`，检查共享库路径。 |
| 发现超时 | 确认输出端正在运行，筛选字段完全一致。尝试本机 `demo`，再检查防火墙、VPN、多播和子网边界。若路由和防火墙允许，可在 liblsl 中配置已知对端来跨网络发现。 |
| macOS 上发现失败 | 在 macOS 15 或更新版本中，启动 golsl 的 IDE 或其他应用可能需要本地网络权限。收到提示时允许访问，或在 **系统设置 → 隐私与安全性 → 本地网络** 中检查该应用的权限。Apple 自动允许通过 Terminal 或 SSH 启动的命令行工具访问本地网络。可在 Terminal 中重试以排除启动应用权限的影响。无需“完全磁盘访问权限”。 |
| 有多个匹配 | 修改发布端的 `source_id` 或停止重复的发布端。 |
| 端口被占用 | 更改 `-listen`，例如改为 `127.0.0.1:8081`。 |
| HTTP 可访问，波形却不更新 | `/healthz` 只检查 HTTP 可达性。查看发布端输出、桥接日志和 WebSocket 消息。源退出或报告无效采样后，重启桥接服务。 |
| 流看起来不稳定 | 比较时间戳及标称采样率与估计采样率，再检查发布端的调度和网络丢包。面板显示的是窗口预览。 |

[Apple 本地网络隐私说明](https://developer.apple.com/documentation/technotes/tn3179-understanding-local-network-privacy)介绍权限提示和权限归属。
