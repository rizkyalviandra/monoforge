#!/usr/bin/env bash
# Refresh lockfiles of templates whose manifests are *.tmpl, which Renovate
# cannot run go/flutter on: render a project, resolve, copy the results back.
# Usage: scripts/refresh-lockfiles.sh [go] [flutter]   (default: both)
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

stacks=("$@")
[[ ${#stacks[@]} -gt 0 ]] || stacks=(go flutter)

flags=()
for s in "${stacks[@]}"; do
  case $s in
    go) flags+=(--api go) ;;
    flutter) flags+=(--mobile flutter) ;;
    *) echo "unknown stack: $s (want go or flutter)" >&2; exit 2 ;;
  esac
done

(cd "$root" && go run ./cmd/monoforge new lock-app --dir "$work/app" "${flags[@]}" --no-infra --yes >/dev/null)

for s in "${stacks[@]}"; do
  case $s in
    go)
      api=$work/app/apps/api
      (cd "$api" && go mod tidy)
      # Restore the module placeholder; tidy may also add or drop requirements.
      { echo 'module [[ .Module ]]'; tail -n +2 "$api/go.mod"; } >"$root/templates/api/go/go.mod.tmpl"
      cp "$api/go.sum" "$root/templates/api/go/go.sum"
      ;;
    flutter)
      mobile=$work/app/apps/mobile
      (cd "$mobile" && flutter pub get >/dev/null)
      cp "$mobile/pubspec.lock" "$root/templates/mobile/flutter/pubspec.lock"
      ;;
  esac
done

git -C "$root" status --short -- templates/
