# 测试与贡献

所有 Go 检查（含单元测试）都要求先安装[原生依赖](install.md)。在仓库根目录运行下列命令。

```sh
./scripts/go.sh test -race -shuffle=on -count=1 ./...
./scripts/go.sh vet ./...
./scripts/go.sh test -race -tags integration -count=1 -v ./pkg/lsl

mkdir -p bin
./scripts/go.sh build -o bin/golsl ./cmd/golsl
./scripts/go.sh build -o bin/smoke ./cmd/smoke
./bin/smoke -demo ./bin/golsl
```

带 `integration` 标签的测试使用真实的发现和采样传输，需要允许本地 UDP 和 TCP 通信。冒烟测试会在空闲端口启动 demo，请求 HTTP、读取 WebSocket 帧、等待旧采样移出窗口，并检查收到 SIGINT 后能否正常退出。检查已有进程时，运行 `./bin/smoke -url http://127.0.0.1:8080`。在相同的 cgo 环境中用 [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) 扫描 Go 依赖，另行查看[原生 liblsl 的安全公告](https://github.com/sccn/liblsl/security/advisories)。

报告问题时请注明操作系统、架构、Go 和 liblsl 版本、运行模式和选项，并附上脱敏日志。漏洞请按安全政策私下报告。[贡献指南](https://github.com/IceTweak/golsl/blob/main/CONTRIBUTING.md) · [安全政策](https://github.com/IceTweak/golsl/blob/main/SECURITY.md)

## 文档与翻译

保持 `docs/en/`、`docs/ru/`、`docs/zh_CN/` 中的页面路径一致。行为发生变化时，同步更新三种语言的选项说明、代码示例和字段定义。文档构建需要 Python 3.13 或更新版本及相应 Python 依赖。

```sh
uv venv --python 3.13 .deps/docs-venv
uv pip install --python .deps/docs-venv/bin/python -r docs/requirements.txt
.deps/docs-venv/bin/python docs/build.py --all --strict
```

分别打开三种语言的 `docs/_build/<语言>/index.html`。英文文档已在 Read the Docs 发布，俄语和简体中文译本尚待发布。项目配置和部署检查见[发布手册](https://github.com/IceTweak/golsl/blob/main/docs/publishing.md)。

部署时，将同一 GitHub 仓库导入 Read the Docs 的三个项目，分别设置为英语、俄语和简体中文。然后在英语项目的 **Translations** 设置中添加俄语和简体中文项目。Read the Docs 通过 `READTHEDOCS_LANGUAGE` 提供 `en`、`ru` 或 `zh-cn`。各项目共用同一份 `.readthedocs.yaml`。更新默认分支后，请检查三个项目的构建和语言切换。

## LSL 生态

[pylsl](https://github.com/labstreaminglayer/pylsl) 提供 Python 下的流收发接口。[LabRecorder](https://github.com/labstreaminglayer/App-LabRecorder) 可将所选输出端的数据记录为 [XDF](https://github.com/sccn/xdf/wiki/Specifications)。硬件发布端可查阅 [LSL 支持的设备](https://labstreaminglayer.readthedocs.io/info/supported_devices.html)，原生 API 可查阅 [liblsl C 头文件](https://github.com/sccn/liblsl/tree/v1.17.7/include)。仓库保留了[早期调研](https://github.com/IceTweak/golsl/blob/main/docs/research.md)和[测试记录](https://github.com/IceTweak/golsl/blob/main/docs/testing.md)。

## 发布分支与标签

`main` 跟踪当前稳定的次版本。在 `next/*` 上开发后续次版本，在 `releases/MAJOR.MINOR` 上维护对应版本。对 `main` 和 `releases/*` 的更改必须通过 PR 合入，并通过必需的 CI 检查。项目只有一位维护者，无需他人批准即可合并。禁止强制推送或删除这些分支。

为每个受影响的维护分支单独提交补丁 PR，并附上原修复的链接。在维护分支已通过检查的提交上创建不可变的 `vMAJOR.MINOR.PATCH` 标签。禁止覆盖或删除发布标签。修正已发布版本时应递增补丁版本号。
