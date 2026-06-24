#!/usr/bin/env sh
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
OUT=${1:-"$ROOT/bin"}
mkdir -p "$OUT"
for dir in "$ROOT"/cmd/*; do
  [ -d "$dir" ] || continue
  name=$(basename "$dir")
  go build -o "$OUT/$name" "./cmd/$name"
done
printf 'built %s binaries into %s\n' "$(find "$OUT" -maxdepth 1 -type f | wc -l | tr -d ' ')" "$OUT"
