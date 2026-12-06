#!/usr/bin/env bash
set -euo pipefail

root=$(cd -- "$(dirname -- "$0")/.." && pwd)
policy="$root/scripts/release-policy.sh"
mkdir -p "$root/.deps"
fixture=$(mktemp -d "$root/.deps/release-policy-test.XXXXXXXX")
trap 'rm -rf -- "$fixture"' EXIT
cd "$fixture"
git init --quiet --object-format=sha1 --template=
tree=$(git mktree </dev/null)

# Build Git objects without touching any release tag or the working repository.
commit_object() {
  {
    printf 'tree %s\n' "$tree"
    if [[ $# == 1 ]]; then
      printf 'parent %s\n' "$1"
    fi
    printf 'author Test <test@example.invalid> 1700000000 +0000\n'
    printf 'committer Test <test@example.invalid> 1700000000 +0000\n\nfixture\n'
  } | git hash-object -w -t commit --stdin
}

first=$(commit_object)
second=$(commit_object "$first")
annotated=$(
  printf 'object %s\ntype commit\ntag v0.1.0\ntagger Test <test@example.invalid> 1700000000 +0000\n\nfixture\n' "$first" |
    git hash-object -w -t tag --stdin
)
git update-ref refs/remotes/origin/releases/0.1 "$second"

expect() {
  local expected=$1 actual
  shift
  actual=$(bash "$policy" "$@")
  if [[ $actual != "$expected" ]]; then
    printf 'Expected %s, got %s for %s\n' "$expected" "$actual" "$*" >&2
    exit 1
  fi
}

reject() {
  local expected=$1 output
  shift
  if output=$(bash "$policy" "$@" 2>&1) || [[ $output != *"$expected"* ]]; then
    printf 'Expected rejection containing %s for %s, got %s\n' "$expected" "$*" "$output" >&2
    exit 1
  fi
}

expect releases/0.1 branch v0.1.0
expect releases/10.20 branch v10.20.30
for tag in v00.1.0 v0.01.0 v0.1.00 0.1.0 v0.1 v0.1.0.0 v0.1.0-rc.1 \
  v0.1.0+meta v-1.0.0 v0.1.0/extra $'v0.1.0\nextra'; do
  reject 'Unsupported release tag' branch "$tag"
done

expect "$first" verify v0.1.0 releases/0.1 "$first" "$first"
expect "$first" verify v0.1.0 releases/0.1 "$annotated" "$first"
expect "$second" verify v0.1.1 releases/0.1 "$second" "$second"
reject 'requires maintenance branch' verify v0.1.0 releases/0.2 "$first" "$first"
reject 'requires maintenance branch' verify v0.1.0 main "$first" "$first"
reject 'Missing maintenance branch' verify v0.2.0 releases/0.2 "$first" "$first"
reject 'must be a full Git object ID' verify v0.1.0 releases/0.1 "$first" HEAD
reject 'Expected a commit ID' verify v0.1.0 releases/0.1 "$annotated" "$annotated"
reject 'does not point to expected commit' verify v0.1.0 releases/0.1 "$annotated" "$second"
reject 'does not point to a commit' verify v0.1.0 releases/0.1 "$tree" "$first"
git update-ref refs/remotes/origin/releases/0.1 "$first"
reject 'is not on' verify v0.1.0 releases/0.1 "$second" "$second"

printf 'Release policy tests passed.\n'
