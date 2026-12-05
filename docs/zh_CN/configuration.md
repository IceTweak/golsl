# 命令行配置

用法为 `golsl [demo|sim|bridge] [flags]`。省略子命令时运行 `demo`。通过 `golsl <模式> -help` 查看选项。参数无效时退出码为 2，运行失败时为 1。

| 模式 | 行为 |
| --- | --- |
| `demo` | 发布合成脑电，并按来源标识符连接本进程创建的输出端。 |
| `sim` | 仅发布合成脑电。 |
| `bridge` | 接入一个已有数值流，提供 HTTP 和 WebSocket 服务。 |

| 选项 | 模式 | 默认值及约束 |
| --- | --- | --- |
| `-listen` | demo、bridge | `127.0.0.1:8080`。须为非空 TCP 地址。使用 `127.0.0.1:0` 可分配空闲本地端口，实际地址会打印到终端。 |
| `-window` | demo、bridge | `2s`。Go 时长格式，范围为 `1ms` 至 `30s`，含端点。 |
| `-discovery-timeout` | demo、bridge | `10s`。发现、打开流及读取完整元数据的总时限，须为正的 Go 时长。 |
| `-source-id` | 全部 | demo 和 sim 在此项为空时使用 `golsl-sim-<PID>`。bridge 可单独指定此项，或留空并同时设置名称和类型。 |
| `-name` | 全部 | demo 和 sim 在此项为空时使用 `golsl Synthetic EEG`。bridge 按名称和类型筛选时，与 `-type` 配合使用。 |
| `-type` | bridge | 默认留空。按名称和类型筛选时须与 `-name` 同时指定。模拟器的类型固定为 `EEG`。 |
| `-channels` | demo、sim | `8`。1 至 256 的整数。 |
| `-rate` | demo、sim | `250`。有限的标称采样率，每秒 50 至 2000 个采样。 |
| `-seed` | demo、sim | `42`。无符号 64 位噪声种子。 |
| `-noise` | demo、sim | `2`。有限的高斯噪声标准差，范围 0 至 1000 µV。 |
| `-beta` | demo、sim | `false`。开启后叠加 20 Hz 分量。 |

发现多个匹配输出端时，桥接服务会返回错误。如果多个输出端使用相同的名称和类型，请用唯一的来源标识符选择。网络与权限问题请参阅[部署与排障](operations.md)。
