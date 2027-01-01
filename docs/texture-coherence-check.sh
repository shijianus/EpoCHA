#!/usr/bin/env bash
set -eu
source "$(dirname "$0")/../require-linux.sh"
root=$(cd "$(dirname "$0")/.." && pwd)
out=${1:?Usage: texture-coherence-check.sh /absolute/fresh/output}
case "$out" in /*) ;; *) exit 1;; esac
mkdir -p "$out"
[ ! -e "$out/host.txt" ] || { echo 'Use fresh evidence output' >&2; exit 1; }
cd "$root"
export GOTOOLCHAIN=local GOWORK=off GOFLAGS=-mod=readonly
{
  date -u
  uname -a
  cat /etc/os-release
  id
  go version
  node --version
  chromium --version
  git rev-parse HEAD
  git status --porcelain
} > "$out/host.txt"
[ "$(go env GOVERSION)" = go1.27.3 ] || { echo 'BLOCKED: Go 1.27.3 required'; exit 3; }
git archive --format=tar HEAD | sha256sum > "$out/source.sha256"
result=0
run() {
  name=$1; shift
  printf '%s\t' "$(date -u +%FT%TZ)" >> "$out/commands.txt"
  printf '%q ' "$@" >> "$out/commands.txt"
  printf '\n' >> "$out/commands.txt"
  set +e
  "$@" > "$out/$name.log" 2>&1
  rc=$?
  set -e
  printf '%s\t%s\t%s\n' "$name" "$rc" "$(date -u +%FT%TZ)" >> "$out/exit-codes.tsv"
  printf '%s rc=%s\n' "$name" "$rc"
  [ "$rc" = 0 ] || result=1
}
run format bash -c 'test -z "$(gofmt -l -- *.go)"'
run javascript bash -c 'for f in web/*.js; do node --check "$f" || exit; done'
run node node --test linux-policy.test.mjs r032-ui-contract.test.mjs texture-playback.test.mjs docs/r032-score.test.mjs docs/r030-score.test.mjs experiments/visual-language/ocr/score.test.mjs
run vet env CGO_ENABLED=0 go vet ./...
run build env CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$out/epocha-candidate" .
if [ -f "$out/epocha-candidate" ]; then
  sha256sum "$out/epocha-candidate" > "$out/binary.sha256"
  go version -m "$out/epocha-candidate" > "$out/build-info.txt"
fi
run texture env CGO_ENABLED=0 EPOCHA_TEXTURE_OUT="$out/l1-l4" EPOCHA_TEXTURE_L5_OUT="$out/l5" EPOCHA_TEXTURE_L7_OUT="$out/l7" go test -count=1 -timeout=30m -run '^TestR0(37Texture|41Texture|42)' -v .
run unit env CGO_ENABLED=0 EPOCHA_R029_BROWSER_OUT="$out/unit-browser" EPOCHA_TEXTURE_BROWSER_OUT="$out/unit-webgl" go test -count=1 -timeout=30m -v ./...
run race env CGO_ENABLED=1 EPOCHA_R029_BROWSER_OUT="$out/race-browser" EPOCHA_TEXTURE_BROWSER_OUT="$out/race-webgl" go test -race -count=1 -timeout=30m -v ./...
if grep -Eq -- '--- SKIP:|# SKIP|# skip [1-9]' "$out/unit.log" "$out/race.log"; then
  echo 'BLOCKED: external checks skipped'
  [ "$result" != 0 ] || result=3
fi
find "$out" -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum > "$out/SHA256SUMS"
printf 'SCRIPT_RC=%s\n' "$result"
exit "$result"
