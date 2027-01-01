#!/usr/bin/env bash
set -eu
source "$(dirname "$0")/../require-linux.sh"
root=$(cd "$(dirname "$0")/.." && pwd)
out=${1:?Usage: bash docs/texture-check.sh /absolute/empty/output-directory}
case "$out" in /*) ;; *) echo 'output must be absolute' >&2; exit 1;; esac
mkdir -p "$out"
if [ -e "$out/host.txt" ]; then echo 'use a fresh output directory' >&2; exit 1; fi
cd "$root"
for tool in go gofmt node gcc git sha256sum; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    printf 'BLOCKED: required Linux tool missing: %s\n' "$tool" >&2
    exit 3
  fi
done
export GOTOOLCHAIN=local GOWORK=off GOFLAGS=-mod=readonly
export GOCACHE="$out/go-cache" GOTMPDIR="$out/go-tmp"
mkdir -p "$GOCACHE" "$GOTMPDIR"
{
  uname -a
  cat /etc/os-release
  go version
  node --version
  git rev-parse HEAD
  git status --porcelain
} > "$out/host.txt"
if [ "$(go env GOVERSION)" != 'go1.27.3' ]; then echo 'BLOCKED: Go 1.27.3 required' >&2; exit 3; fi
git archive --format=tar HEAD | sha256sum > "$out/source.sha256"
run() {
  name=$1; shift
  printf '%s\n' "$*" >> "$out/commands.txt"
  set +e
  "$@" > "$out/$name.log" 2>&1
  rc=$?
  set -e
  printf '%s\t%s\n' "$name" "$rc" >> "$out/exit-codes.tsv"
  if [ "$rc" != 0 ]; then result=1; fi
}
result=0
run format bash -c 'test -z "$(gofmt -l -- *.go)"'
run vet go vet ./...
run texture env EPOCHA_TEXTURE_OUT="$out/diagnostics" EPOCHA_TEXTURE_L5_OUT="$out/l5" EPOCHA_TEXTURE_L7_OUT="$out/l7" EPOCHA_TEXTURE_BROWSER_OUT="$out/webgl" go test -count=1 -run '^TestR0(37Texture|41Texture|42)' -v .
run playback node --test texture-playback.test.mjs
run javascript node --check web/letters-frame.js
run unit go test -count=1 -v ./...
run race env CGO_ENABLED=1 go test -race -count=1 -v ./...
run build env CGO_ENABLED=0 go build -trimpath -ldflags=-s -o "$out/epocha" .
if [ -f "$out/epocha" ]; then sha256sum "$out/epocha" > "$out/binary.sha256"; fi
if grep -Eq -- '--- SKIP:|# SKIP|# skip [1-9]' "$out/unit.log" "$out/race.log"; then
  echo 'BLOCKED: skipped external checks; see logs' >&2
  if [ "$result" = 0 ]; then result=3; fi
fi
printf 'SCRIPT_RC=%s\n' "$result"
exit "$result"
