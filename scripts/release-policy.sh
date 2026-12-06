#!/usr/bin/env bash
set -euo pipefail

fail() {
  printf '%s\n' "$*" >&2
  exit 1
}

maintenance_branch() {
  local tag=$1
  local version='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
  [[ $tag =~ $version ]] || fail "Unsupported release tag: $tag (expected vMAJOR.MINOR.PATCH)"
  printf 'releases/%s.%s\n' "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}"
}

verify_release() {
  local tag=$1 branch=$2 tag_object=$3 expected=$4 required commit tip
  local object_id='^([0-9a-f]{40}|[0-9a-f]{64})$'
  required=$(maintenance_branch "$tag") || exit 1
  [[ $branch == "$required" ]] || fail "$tag requires maintenance branch $required"
  [[ $expected =~ $object_id && $tag_object =~ $object_id ]] ||
    fail 'Tag and expected commit must be a full Git object ID each'
  [[ $(git cat-file -t "$expected") == commit ]] || fail "Expected a commit ID: $expected"

  # The ref stores a tag object for an annotated tag and a commit for a lightweight tag.
  commit=$(git rev-parse --verify --quiet "${tag_object}^{commit}") ||
    fail "$tag does not point to a commit"
  [[ $commit == "$expected" ]] || fail "$tag does not point to expected commit $expected"
  tip=$(git rev-parse --verify --quiet "refs/remotes/origin/${branch}^{commit}") ||
    fail "Missing maintenance branch origin/$branch"
  git merge-base --is-ancestor "$commit" "$tip" || fail "$commit is not on origin/$branch"
  printf '%s\n' "$commit"
}

case "${1:-}:$#" in
  branch:2) maintenance_branch "$2" ;;
  verify:5) verify_release "$2" "$3" "$4" "$5" ;;
  *) fail "Usage: $0 branch TAG | verify TAG MAINTENANCE_BRANCH TAG_OBJECT_SHA EXPECTED_COMMIT_SHA" ;;
esac
