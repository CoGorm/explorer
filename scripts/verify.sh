#!/usr/bin/env bash
# Verifies the game: formatting, vet, and the test suite, which includes a
# bot that must clear most first levels and a check that every screen fits
# 80x24.
#   scripts/verify.sh          quick checks (a few seconds)
#   scripts/verify.sh --full   also the dungeon balance and high-score reports
#                              and the eval table (eval/results/latest.md)
set -euo pipefail
cd "$(dirname "$0")/.."

echo "==> gofmt"
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
  echo "These files need 'gofmt -w':"
  echo "$unformatted"
  exit 1
fi

echo "==> go vet"
go vet ./...

echo "==> go test"
go test -count=1 ./...

if [ "${1:-}" = "--full" ]; then
  echo "==> playtest reports (about 3 minutes)"
  PLAYTEST=1 go test -count=1 -run 'PlaytestReport|HighScoreReport' -v ./games/dungeon | grep -v '^=== RUN'
  echo "==> game eval (200 seeds per game)"
  go run ./eval -n 200 -out eval/results/latest.md
fi

echo "All checks passed."
