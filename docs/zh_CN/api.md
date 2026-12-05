# Go API

导入 `github.com/IceTweak/golsl/pkg/lsl` 即可收发数值型 LSL 数据。`NewOutlet(info)` 发布 `float64` 采样，支持 1 至 256 个通道、可选的通道描述和有限的标称采样率。采样率为零时表示不规则流。`Connect(ctx, selector)` 打开一个输入端并返回完整的 `Info`。可按来源标识符，或同时按名称和类型选择。`ParseInfo` 解析 LSL 流信息 XML，并为缺少标签的通道补充标签。

## 句柄所有权与缓冲区

调用方负责每个成功创建的输入端或输出端。请保存指针，使用 `defer handle.Close()`，避免复制句柄。重复关闭是安全的。同一句柄上的原生调用会串行执行。`Connect`、`Pull` 和 `TimeCorrection` 的上下文只约束各自的调用，取消上下文后已打开的句柄仍保留。发现阶段在每次最长 600 ms 的等待之间检查取消。打开、读取元数据、接收采样和读取时钟校正值时，每次原生等待最多 150 ms。取消要等到 liblsl 交回控制权。

给 `Pull` 提供恰好有 `Info.ChannelCount` 个元素的切片。调用返回前请勿访问该缓冲区。其他使用者若需要在下一次读取后继续使用这些数据，请先复制。`Push` 需要相同数目的采样值，以及为正的有限 LSL 时间戳。调用返回前请保持切片内容不变。`Pull` 返回原始源时间戳。需要换算到接收方 LSL 时钟时，可加上 `TimeCorrection(ctx)` 的返回值。

使用 `errors.Is` 检查 `lsl.ErrAmbiguous`、`lsl.ErrClosed` 和标准上下文错误。用 `errors.As` 提取 `*lsl.NativeError`，查看 liblsl 的操作和错误码。

## 从其他模块使用原生库

安装 liblsl 1.17.7 和 C 编译器，启用 `CGO_ENABLED=1`。在 Linux 上参照[安装路径](install.md)，从其他仓库构建时需自行设置编译器和链接器选项。macOS 上通过 `CGO_CFLAGS` 指定 `lsl.framework/Versions/A/include` 的绝对路径，并在 `CGO_LDFLAGS` 中用 `-F` 和 `-Wl,-rpath,` 指向框架的上级目录。构建和运行时的 liblsl 架构须一致。

## 可运行的收发示例

将以下程序保存为 `.deps/lsl-example.go`，在已安装原生依赖的源码目录中运行 `./scripts/go.sh run .deps/lsl-example.go`。程序发布并通过原生传输读回一个不规则流采样，输出 `received 42` 及源 LSL 时间戳。

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/IceTweak/golsl/pkg/lsl"
)

func main() {
	if err := roundTrip(); err != nil {
		log.Fatal(err)
	}
}

func roundTrip() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := fmt.Sprintf("golsl-example-%d", os.Getpid())
	out, err := lsl.NewOutlet(lsl.Info{
		Name: "golsl example", Type: "Example", SourceID: id,
		ChannelCount: 1, Synthetic: true,
	})
	if err != nil {
		return err
	}
	defer out.Close()

	in, info, err := lsl.Connect(ctx, lsl.Selector{SourceID: id})
	if err != nil {
		return err
	}
	defer in.Close()

	if err := out.Push([]float64{42}, lsl.LocalClock()); err != nil {
		return err
	}
	values := make([]float64, info.ChannelCount)
	timestamp, err := in.Pull(ctx, values)
	if err != nil {
		return err
	}
	fmt.Printf("received %g at LSL time %.6f s\n", values[0], timestamp)
	return nil
}
```
