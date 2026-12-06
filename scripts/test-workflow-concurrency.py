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
