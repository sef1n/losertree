#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

: "${FUZZ_TESTS:?FUZZ_TESTS is required (space-separated fuzz test names)}"

go_bin="${GO:-go}"
fuzz_time="${FUZZ_TIME:-1m}"
tags="${TAGS:-}"

read -r -a tests <<<"$FUZZ_TESTS"
if [[ ${#tests[@]} -eq 0 ]]; then
  echo "FUZZ_TESTS is empty" >&2
  exit 1
fi

for test_name in "${tests[@]}"; do
  echo "==> fuzzing ${test_name} for ${fuzz_time}"
  if [[ -n "$tags" ]]; then
    "$go_bin" test -tags="$tags" -run='^$' -fuzz="^${test_name}\$" -fuzztime="$fuzz_time" .
  else
    "$go_bin" test -run='^$' -fuzz="^${test_name}\$" -fuzztime="$fuzz_time" .
  fi
done
