#!/usr/bin/env sh
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
OUT=${1:-"$ROOT/bin"}
mkdir -p "$OUT"
for dir in "$ROOT"/cmd/*; do
  name=$(basename "$dir")
  go build -o "$OUT/$name" "./cmd/$name"
  printf 'built %s\n' "$OUT/$name"
done
