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

# GitHub's Windows runners have no unzip, and Git Bash's GNU tar cannot read
# zip files. bsdtar can: it is tar on macOS and System32/tar.exe on Windows.
extract_zip() {
  if command -v unzip >/dev/null 2>&1; then
    unzip -q "$1" -d "$2"
    return
  fi
  local sysroot=${SYSTEMROOT:-${WINDIR:-}}
  if [[ -n $sysroot ]] && command -v cygpath >/dev/null 2>&1; then
    sysroot=$(cygpath -u "$sysroot")
  fi
  local t
  for t in bsdtar tar ${sysroot:+"$sysroot/System32/tar.exe"}; do
    if command -v "$t" >/dev/null 2>&1 && "$t" --version 2>/dev/null | grep -q bsdtar; then
      "$t" -xf "$1" -C "$2"
      return
    fi
  done
  echo "cannot extract $1: need unzip or bsdtar" >&2
  return 1
}

out=$(mktemp -d)
case $archive in
  *.zip) extract_zip "$archive" "$out" ;;
  *.tar.gz) tar -xzf "$archive" -C "$out" ;;
  *) echo "unknown archive type: $archive" >&2; exit 1 ;;
esac

bin=$out/monoforge
[[ $target == windows_* ]] && bin=$out/monoforge.exe
for f in LICENSE LICENSE-templates README.md; do
  [[ -f $out/$f ]] || { echo "archive is missing $f" >&2; exit 1; }
done

"$(dirname "$0")/smoke.sh" "$bin" "$want_version"
