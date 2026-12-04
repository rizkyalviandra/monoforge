#!/usr/bin/env bash
# Smoke-test a built monoforge binary: version, generation and error path.
# Usage: scripts/smoke.sh <path-to-monoforge> [expected-version]
# Runs on Linux, macOS and Windows (Git Bash on GitHub runners).
set -euo pipefail

bin=$1
want_version=${2:-}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

fail() { echo "smoke: $*" >&2; exit 1; }

version=$("$bin" --version)
echo "$version"
if [[ -n $want_version && $version != *"$want_version"* ]]; then
  fail "version output does not contain $want_version"
fi

# One combination per mobile stack, every layer covered at least once.
combos=(
  "--api go --web react --mobile flutter"
  "--api dotnet --web sveltekit --mobile react-native"
  "--api none --web none --mobile flutter --no-infra"
)
i=0
for flags in "${combos[@]}"; do
  i=$((i + 1))
  dir="$work/app$i"
  # shellcheck disable=SC2086 # flags are intentionally split
  "$bin" new "smoke-app" --dir "$dir" $flags --yes </dev/null
  for f in Taskfile.yml AGENTS.md CLAUDE.md package.json packages/contracts/openapi.yaml; do
    [[ -f $dir/$f ]] || fail "$flags: missing $f"
  done
  if grep -rIl --exclude-dir=.git '\[\[ *\.' "$dir" >/dev/null; then
    fail "$flags: unrendered placeholders: $(grep -rIl '\[\[ *\.' "$dir" | head -3)"
  fi
  echo "ok: $flags"
done

# Error path: every slot none is rejected with a non-zero exit.
if "$bin" new bad-app --dir "$work/bad" --api none --web none --mobile none --yes </dev/null 2>/dev/null; then
  fail "all-none combination was accepted"
fi
[[ ! -e $work/bad ]] || fail "rejected run left $work/bad behind"
echo "smoke: all checks passed"
