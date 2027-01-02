#!/usr/bin/env bash
set -eu
source "$(dirname "$0")/../require-linux.sh"
root=$(cd "$(dirname "$0")/.." && pwd)
out=${1:?Usage: bash docs/texture-bitset-check.sh /absolute/new/output}
case "$out" in /*) ;; *) echo 'absolute output required' >&2; exit 1;; esac
case "$out/" in "$root/"*) echo 'runtime output must stay outside source' >&2; exit 1;; esac
mkdir "$out"
cd "$root"
export GOTOOLCHAIN=local GOWORK=off GOFLAGS=-mod=readonly
export GOCACHE=${GOCACHE:-"$out/cache"} GOTMPDIR="$out/tmp" TMPDIR="$out/tmp"
mkdir -p "$GOCACHE" "$GOTMPDIR"
for tool in go gofmt node chromium gcc git sha256sum; do
 if ! command -v "$tool" >/dev/null 2>&1; then echo "BLOCKED: $tool missing"; exit 3; fi
done
if [ "$(go env GOVERSION)" != go1.27.3 ]; then echo 'BLOCKED: Go 1.27.3 required'; exit 3; fi
{ uname -a; cat /etc/os-release; go version; node --version; chromium --version; git rev-parse HEAD; git status --porcelain; } > "$out/host.txt"
git archive --format=tar HEAD | sha256sum > "$out/source.sha256"
result=0
run() {
 name=$1; shift
 date -u +%FT%TZ >> "$out/commands.txt"
 printf '%s ' "$@" >> "$out/commands.txt"; printf '\n' >> "$out/commands.txt"
 set +e
 "$@" > "$out/$name.log" 2>&1
 rc=$?
 set -e
 date -u +%FT%TZ >> "$out/commands.txt"
 printf '%s\t%s\n' "$name" "$rc" >> "$out/exit-codes.tsv"
 printf '%s RC=%s\n' "$name" "$rc"
 if [ "$rc" != 0 ]; then result=1; fi
}
run format bash -c 'test -z "$(gofmt -l -- *.go)"'
run vet go vet ./...
run javascript bash -c 'for file in web/*.js; do node --check "$file" || exit; done'
run node node --test texture-playback.test.mjs linux-policy.test.mjs
for flavor in unit race; do
 mkdir "$out/$flavor"
 export EPOCHA_TEXTURE_OUT="$out/$flavor/diagnostics" EPOCHA_TEXTURE_L5_OUT="$out/$flavor/l5" EPOCHA_TEXTURE_L7_OUT="$out/$flavor/l7" EPOCHA_TEXTURE_BROWSER_OUT="$out/$flavor/browser" EPOCHA_R029_BROWSER_OUT="$out/$flavor/integration"
 if [ "$flavor" = race ]; then run race env CGO_ENABLED=1 go test -race -count=1 -timeout=20m -json ./...
 else run unit go test -count=1 -timeout=20m -json ./...; fi
done
run build env CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$out/epocha" .
if [ -f "$out/epocha" ]; then sha256sum "$out/epocha" > "$out/binary.sha256"; fi
if grep -Eq '"Action":"skip".*"Test":' "$out/unit.log" "$out/race.log"; then
 echo 'BLOCKED: a test was skipped; see logs'
 if [ "$result" = 0 ]; then result=3; fi
fi
printf 'SCRIPT_RC=%s\n' "$result"
exit "$result"
