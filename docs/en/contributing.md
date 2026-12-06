# Testing and contributing

Set up [native dependencies](install.md) before running Go checks, including the unit suite. Then run these commands from the repository root.

```sh
./scripts/go.sh test -race -shuffle=on -count=1 ./...
./scripts/go.sh vet ./...
./scripts/go.sh test -race -tags integration -count=1 -v ./pkg/lsl

mkdir -p bin
./scripts/go.sh build -o bin/golsl ./cmd/golsl
./scripts/go.sh build -o bin/smoke ./cmd/smoke
./bin/smoke -demo ./bin/golsl
```

The tagged native tests exercise real discovery and sample transfer. Run them where local UDP and TCP traffic is allowed. The smoke command starts a demo on a free port, checks HTTP and real WebSocket frames, waits for window rollover, and checks graceful SIGINT shutdown. Run `./bin/smoke -url http://127.0.0.1:8080` against an existing process. Use [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) with the same cgo environment to scan Go dependencies and check [liblsl advisories](https://github.com/sccn/liblsl/security/advisories) separately for the native library.

In a bug report, include OS and architecture, Go and liblsl versions, mode and flags, and sanitized logs. Report vulnerabilities through the repository's security policy. [Contribution guidelines](https://github.com/IceTweak/golsl/blob/main/CONTRIBUTING.md) · [Security policy](https://github.com/IceTweak/golsl/blob/main/SECURITY.md)

## Documentation and translations

Keep the same page paths in `docs/en/`, `docs/ru/` and `docs/zh_CN/`. Update flags, code examples, and schema references in all three when changing behavior. Build with Python 3.13 or later. Rendering docs requires only the Python dependencies.

```sh
uv venv --python 3.13 .deps/docs-venv
uv pip install --python .deps/docs-venv/bin/python -r docs/requirements.txt
.deps/docs-venv/bin/python docs/build.py --all --strict
```

Open `docs/_build/<language>/index.html` for each language. English documentation is published on Read the Docs. Russian and Simplified Chinese publication is pending. Follow the [publishing runbook](https://github.com/IceTweak/golsl/blob/main/docs/publishing.md) for project setup and deployment checks.

To deploy, import the same GitHub repository into three Read the Docs projects. Set the languages to English, Russian, and Simplified Chinese, then add the latter two to the English project's **Translations** settings. Read the Docs supplies `READTHEDOCS_LANGUAGE` as `en`, `ru`, or `zh-cn`. Each project builds the same `.readthedocs.yaml`. Verify all three built versions and the language switcher after updating the default branch.

## LSL ecosystem

[pylsl](https://github.com/labstreaminglayer/pylsl) can publish or receive streams from Python. [LabRecorder](https://github.com/labstreaminglayer/App-LabRecorder) records selected outlets to [XDF](https://github.com/sccn/xdf/wiki/Specifications). See upstream's [supported devices](https://labstreaminglayer.readthedocs.io/info/supported_devices.html) for hardware publishers and [liblsl C headers](https://github.com/sccn/liblsl/tree/v1.17.7/include) for native APIs. The repository keeps its [initial research](https://github.com/IceTweak/golsl/blob/main/docs/research.md) and [test evidence](https://github.com/IceTweak/golsl/blob/main/docs/testing.md) as historical notes.

## Release branches and tags

`main` tracks the current stable minor. Use `next/*` for future minor development and `releases/MAJOR.MINOR` for maintenance. Changes to `main` and `releases/*` require a PR and passing CI. The sole maintainer may merge with zero required approvals. Force pushes and branch deletion are prohibited on these branches.

Backport applicable fixes by PR to each affected maintenance line and reference the original fix. Tag the tested maintenance commit with an immutable `vMAJOR.MINOR.PATCH` tag. Never overwrite or delete a release tag. Publish corrections as a new patch.
