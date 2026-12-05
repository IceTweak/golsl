# HTTP 与 WebSocket 协议

| 请求 | 响应 |
| --- | --- |
| `GET /` | 内嵌面板，CSS 和 JavaScript 在本地加载。 |
| `GET /healthz` | HTTP 200，JSON 为 `{"status":"ok"}`，表示 HTTP 服务可访问。 |
| `GET /ws` | 升级为 WebSocket 连接，每条文本消息包含一个 JSON 快照。 |

客户端可被动接收消息，需处理 WebSocket 的 ping/pong。有采样进入时才会发送帧。服务器最多接纳 16 个客户端，每个客户端队列可容纳两帧。队列已满或写入超时会断开连接。重新连接后等待下一次快照。

## 帧字段

| 路径 | JSON 类型 | 含义 |
| --- | --- | --- |
| `stream` | 对象 | 已连接输出端的元数据。 |
| `stream.name`、`stream.type`、`stream.source_id`、`stream.uid` | 字符串 | LSL 名称、类型、来源标识符和输出端实例标识符。 |
| `stream.channel_count` | 整数 | 通道数，1 至 256。 |
| `stream.nominal_rate_hz` | 数值 | 声明的每秒采样数。零表示不规则流。 |
| `stream.channels` | 对象数组 | 每个通道对应一个描述对象，含字符串 `label`、`unit` 和 `type`。空标签补为 `CH1`、`CH2` 等。单位取自源元数据。 |
| `stream.synthetic` | 布尔值 | 源 XML 中的 `desc/synthetic` 为 `true` 或 `1` 时为真。 |
| `window_seconds` | 数值 | 配置的窗口秒数，窗口未填满时也保持该设置。 |
| `metrics.count` | 整数 | 窗口中全部保留的采样数，包含波形预览中省略的点。 |
| `metrics.first_timestamp`、`metrics.last_timestamp` | 数值 | 最早和最晚采样的源时钟秒数。 |
| `metrics.rate_hz` | 数值 | 根据采样数和时间戳跨度估算的采样率。 |
| `metrics.channels` | 对象数组 | 每个通道一个对象，`mean`、`rms`、`std`、`min`、`max` 和 `peak_to_peak` 均为有限数值，单位取自数据源。 |
| `samples` | 对象数组 | 按时间排列的波形预览，每个点含数值 `timestamp` 和数值数组 `values`。 |

通道在元数据、统计和采样值中的排列顺序相同。点的选取规则和计算公式见[窗口统计](architecture.md)。
```json
{
  "stream": {
    "name": "golsl EEG",
    "type": "EEG",
    "source_id": "demo-eeg",
    "uid": "lsl-instance-id",
    "channel_count": 1,
    "nominal_rate_hz": 250,
    "channels": [{"label": "Fp1", "unit": "µV", "type": "EEG"}],
    "synthetic": true
  },
  "window_seconds": 2,
  "metrics": {
    "count": 2,
    "first_timestamp": 182.25,
    "last_timestamp": 182.254,
    "rate_hz": 250,
    "channels": [
      {"mean": 0, "rms": 2, "std": 2, "min": -2, "max": 2, "peak_to_peak": 4}
    ]
  },
  "samples": [
    {"timestamp": 182.25, "values": [-2]},
    {"timestamp": 182.254, "values": [2]}
  ]
}
```
