# Contributing

See the [project README](README.md) for setup and the [test guide](docs/testing.md)
for native integration and smoke tests.

## Local checks

Use Go 1.26.0 or newer. Install the latest security patch for your Go release
line. The build requires a C compiler and liblsl 1.17.7. The bootstrap script
uses checksum-pinned release assets and installs into the checkout's
`.deps/` directory. It supports macOS and Ubuntu 22.04 or compatible Linux
on arm64 and x86-64.

```sh
./scripts/bootstrap-liblsl.sh
./scripts/go.sh vet -tags=integration ./...
./scripts/go.sh test -race -shuffle=on -count=1 -tags=integration ./...
mkdir -p .deps/ci-bin
./scripts/go.sh build -race -o .deps/ci-bin/golsl ./cmd/golsl
./scripts/go.sh run -race ./cmd/smoke -demo .deps/ci-bin/golsl -timeout 30s
```

Format edited Go files with `gofmt` and check workflow changes with
`actionlint`. After a Go dependency update, run `./scripts/go.sh mod tidy`
and `./scripts/go.sh mod vendor`. Include changes to `go.mod`, `go.sum`,
and `vendor/` together.

## Submitting changes

Use [Conventional Commits](https://www.conventionalcommits.org/) such as
`fix(lsl): report closed inlets`. Describe the behavior change and the checks
you ran. Keep credentials, tokens, patient or participant data, and private
recordings out of source, test fixtures, issues, and pull requests. Use
synthetic data to reproduce issues. See the [security policy](SECURITY.md)
for private vulnerability reporting.

## Releases and backports

`main` tracks the current stable minor. Develop future minors on `next/*`.
Maintain each release line on `releases/MAJOR.MINOR`, starting with
`releases/0.1`. Changes to `main` and `releases/*` require a pull request
and passing required CI checks. The sole maintainer may merge with zero
required approvals. Force pushes and deletions are prohibited on these branches.

Backport applicable fixes to each affected maintenance branch through a
separate PR referencing the original fix. Carry fixes from an older line
forward to affected newer lines. Tag the tested maintenance commit with an
immutable `vMAJOR.MINOR.PATCH` tag. Never overwrite or delete a release tag.
Use a new patch version for corrections. See the [release runbook](docs/releases/runbook.md).
