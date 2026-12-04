#!/usr/bin/env bash
# Extract the monoforge archive for one target and smoke-test its binary.
# Usage: scripts/smoke-archive.sh <archives-dir> <os_arch> [expected-version]
set -euo pipefail

dir=$1
target=$2
want_version=${3:-}

archive=$(find "$dir" -maxdepth 1 -name "monoforge_*_${target}.*" | head -1)
[[ -n $archive ]] || { echo "no archive for $target in $dir" >&2; exit 1; }
echo "archive: $archive"

out=$(mktemp -d)
case $archive in
  *.zip) unzip -q "$archive" -d "$out" ;;
  *.tar.gz) tar -xzf "$archive" -C "$out" ;;
  *) echo "unknown archive type: $archive" >&2; exit 1 ;;
esac

bin=$out/monoforge
[[ $target == windows_* ]] && bin=$out/monoforge.exe
for f in LICENSE LICENSE-templates README.md; do
  [[ -f $out/$f ]] || { echo "archive is missing $f" >&2; exit 1; }
done

"$(dirname "$0")/smoke.sh" "$bin" "$want_version"
