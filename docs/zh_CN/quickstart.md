# 快速入门

[构建](install.md)后，在同一进程中启动模拟器和桥接服务。

```sh
./bin/golsl demo
```

打开 [EEG Monitor](http://127.0.0.1:8080/)，应看到八条波形及滑动窗口的统计表。模拟器会发布一个标称采样率为 250 Hz 的真实 LSL 输出端。桥接服务先发现此输出端，再启动 HTTP 服务。按 Ctrl+C 停止。

## 分开运行发布端和桥接服务

在第一个终端启动发布端。

```sh
./bin/golsl sim -name 'golsl EEG' -source-id demo-eeg
```

在第二个终端按来源标识符连接。

```sh
./bin/golsl bridge -source-id demo-eeg
```

若要按名称和类型选择同一输出端，先停止桥接进程，再运行 `./bin/golsl bridge -name 'golsl EEG' -type EEG`。这些命令也适用于兼容的外部数值流。结束时先关闭桥接服务，再停止发布端。

使用 `curl -fsS http://127.0.0.1:8080/healthz` 检查 HTTP 可达性。[冒烟测试](contributing.md)还会读取 WebSocket 帧并检查旧采样是否移出窗口。更多选项见[命令行配置](configuration.md)。
