# golsl

golsl 是用 Go 编写的 [Lab Streaming Layer](https://labstreaminglayer.readthedocs.io/info/intro.html)（LSL）数值流监视器。它通过原生 liblsl 发现一个输出端，在有限容量的滑动窗口内保留采样，并在本地浏览器中显示波形预览和通道统计。模拟器可以输出以微伏为单位的合成脑电信号，供开发和测试使用。

先阅读[安装指南](install.md)和[快速入门](quickstart.md)。若要在自己的应用中直接收发 LSL 流，请参阅 [Go API](api.md)。需要连续记录时，可将 [LabRecorder](https://github.com/labstreaminglayer/App-LabRecorder) 接入同一输出端并保存为 XDF。golsl 面向开发和观测，临床诊断不在项目范围内。

```{toctree}
:maxdepth: 1

install
quickstart
configuration
bci-pipeline
architecture
api
protocol
operations
contributing
```
