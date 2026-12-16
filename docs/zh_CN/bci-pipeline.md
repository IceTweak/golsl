# BCI 流水线

`pipeline` 接收一个 LSL 流，并发布每个通道的频带功率。
原有的 `demo`、`sim` 和 `bridge` 模式保持各自用途。
模拟器是开发用的合成测试源，不代表硬件验证。

## 运行

完成[安装](install.md)后，在一个终端启动测试源：

```sh
./bin/golsl sim -name 'golsl EEG' -source-id demo-eeg
```

在另一个终端通过源 ID 连接：

```sh
./bin/golsl pipeline -source-id demo-eeg -window 2s -discovery-timeout 10s
```

也可使用 `-name 'golsl EEG' -type EEG` 选择流。
流水线参数为 `-source-id`、`-name`、`-type`、`-window`、`-feature-hop` 和 `-discovery-timeout`。
此模式不接受 `-listen`，也不启动 HTTP 服务或特征界面。
合成参数（`-channels`、`-rate`、`-seed`、`-noise`、`-beta`）属于 `sim`/`demo`。

## 处理与输出

默认窗口为 2 秒，`-feature-hop` 默认为 500 毫秒，范围为 1 毫秒至窗口时长；两者都必须对应整数个采样点。
输入须有 1–128 个通道、通道元数据，且标称采样率高于 60 Hz。
`V`、`mV`、`uV` 和 `µV` 单位会转换为 µV；未知单位会报错。
采样间隔偏离标称间隔超过 ±25% 时重置窗口；时钟代次变化也会重置窗口。
完整窗口先减去均值，再应用周期 Hann 窗；没有在线滤波器。
绝对 alpha [8,13) Hz 和 beta [13,30) Hz 功率按 FFT 频点中心归属计算，单位为 µV²。
输出类型为 `BCIFeatures`，名称为 `<input name> powers`，源 ID 为 `bci-v1-<SHA-256 hex digest>`，由输入元数据及窗口和步长的采样点数计算得出。仅当输入源 ID 为空时才包含输入 UID。
通道按输入顺序排列，每个通道依次输出 `<label>:alpha_power` 和 `<label>:beta_power`；标称输出率为输入采样率除以步长采样点数（默认步长下为 2 Hz）。
时间戳为原始窗口末尾时间加上测得的时钟偏移，采用本地 LSL 时钟；保留合成流标记。
原始数据队列和必需接收端队列各容纳四项；队列溢出或缓冲池耗尽会明确报错终止，而非静默丢弃数据。
