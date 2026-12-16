#!/usr/bin/env python3
"""Check that release and its called workflows cannot cancel each other."""

import re
from pathlib import Path

workflow_dir = Path(__file__).resolve().parent.parent / ".github" / "workflows"
groups = {}
for name in ("ci", "docs", "govulncheck", "release"):
    content = (workflow_dir / f"{name}.yml").read_text(encoding="utf-8")
    match = re.search(r"(?m)^concurrency:\s*\n\s+group:\s*(.+)$", content)
    if match is None:
        raise SystemExit(f"Missing concurrency group in {name}.yml")
    group = match.group(1).strip().strip("'\"")
    group = re.sub(r"\$\{\{\s*github\.workflow\s*\}\}", "Release", group)
    group = re.sub(r"\$\{\{\s*github\.ref\s*\}\}", "refs/tags/v0.1.0", group)
    if "${{" in group:
        raise SystemExit(f"Unsupported expression in {name}.yml: {group}")
    groups[name] = group.lower()

if len(set(groups.values())) != len(groups):
    raise SystemExit(f"Concurrency groups collide: {groups}")
print("Workflow concurrency groups are distinct")


def job_body(content: str, name: str) -> str:
    """Extract a job at the workflow's fixed indentation, failing closed."""
    match = re.search(rf"(?ms)^  {name}:\n(.*?)(?=^  [a-zA-Z][\w-]*:|\Z)", content)
    if match is None:
        raise SystemExit(f"Missing required job: {name}")
    return match.group(1)


ci = (workflow_dir / "ci.yml").read_text(encoding="utf-8")
core = job_body(ci, "core")
native = job_body(ci, "native")
for body in (core, native):
    for required in (
        "os: [ubuntu-24.04, macos-15]", "go: ['', stable]",
        "runs-on: ${{ matrix.os }}", "go-version: ${{ matrix.go }}",
        "go-version-file: ${{ matrix.go == '' && 'go.mod' || '' }}",
    ):
        if required not in body:
            raise SystemExit(f"Missing required matrix configuration: {required}")
    if re.search(r"(?m)^    (if|continue-on-error):|^        (if|continue-on-error):", body):
        raise SystemExit("Core/native gates must not be conditional or allow failure")
if "CGO_ENABLED: '0'" not in core or "run: go test ./internal/bci ./internal/dsp -count=1" not in core:
    raise SystemExit("Core must test bci/dsp with CGO disabled")
if any(token in core for token in ("bootstrap", "scripts/go.sh", "adapters", "needs:")):
    raise SystemExit("Core must run independently without native bootstrap")
feature = "./scripts/go.sh run -race ./cmd/smoke -features .deps/ci-bin/golsl -timeout 30s"
if feature not in native or native.index(feature) < native.index("-demo .deps/ci-bin/golsl -timeout 30s"):
    raise SystemExit("Native matrix must run feature smoke after demo smoke")
release = (workflow_dir / "release.yml").read_text(encoding="utf-8")
release_ci = job_body(release, "ci")
publish = job_body(release, "publish")
if "uses: ./.github/workflows/ci.yml" not in release_ci or "needs: [validate, ci, docs, govulncheck]" not in publish:
    raise SystemExit("Release publication must require reusable CI and existing gates")
if re.search(r"(?m)^    (if|continue-on-error):", release_ci + publish):
    raise SystemExit("Release must not bypass CI failures")
print("Core/native matrices and mandatory release CI gate verified")
