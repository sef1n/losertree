#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

go_bin="${GO-go}"
bench_name="${BName:-MergePop}"
bench_time="${BTime:-1s}"
bench_count="${BCount:-10}"

BUnsafe="${BUnsafe-1}"
BSafe="${BSafe-1}"
BGoloser="${BGoloser-1}"
BHeap="${BHeap-1}"

run_bench() {
  local out_file="$1"
  shift

  "$go_bin" test \
    -bench="$bench_name" \
    -benchtime="$bench_time" \
    -count="$bench_count" \
    -run='^$' \
    -benchmem \
    "$@" |
    sed -u '/^pkg:/d' |
    tee "$out_file"
}

if [[ -n "$BUnsafe" ]]; then
  run_bench losertreeUnsafe.bench ./benchmarks/losertree/
fi

if [[ -n "$BSafe" ]]; then
  run_bench losertreeSafe.bench -tags safe ./benchmarks/losertree/
fi

if [[ -n "$BGoloser" ]]; then
  run_bench goloser.bench ./benchmarks/goloser/
fi

if [[ -n "$BHeap" ]]; then
  run_bench heap.bench ./benchmarks/heap/
fi
