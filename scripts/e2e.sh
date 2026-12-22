#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors
set -euo pipefail
compose=(docker compose -p holomush-e2e -f compose.yaml -f compose.e2e.yaml)
if [[ ${COVER:-0} = 1 ]]; then
  compose+=(-f compose.e2e.cover.yaml)
fi
running=$("${compose[@]}" ps -aq)
if [[ -n "$running" ]]; then
  echo "Stop the existing holomush-e2e project first." >&2
  exit 1
fi
cleanup() {
  "${compose[@]}" down -v || exit 1
  if [[ ${COVER:-0} = 1 ]]; then rm -rf .coverdata; fi
}
trap cleanup EXIT
rm -rf web/test-results
if [[ ${COVER:-0} = 1 ]]; then
  rm -f coverage-e2e.out
  install -d -m 0777 .coverdata/core .coverdata/gateway
fi
status=0
"${compose[@]}" run --rm playwright npx playwright test "$@" || status=$?
./scripts/e2e-summary.sh
if [[ ${COVER:-0} = 1 ]]; then
  "${compose[@]}" stop core gateway
  go tool covdata textfmt -i=.coverdata/core,.coverdata/gateway -o coverage-e2e.out
  if ! awk 'NR>1 && $NF+0>0 {ok=1} END {exit !ok}' coverage-e2e.out; then
    echo 'No E2E statements covered. Inspect container shutdown and coverage directory permissions.' >&2
    exit 1
  fi
fi
exit "$status"
