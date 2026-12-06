#!/usr/bin/env bash
set -euo pipefail
source "$(dirname -- "${BASH_SOURCE[0]}")/require-linux.sh"
umask 077
source_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
task_root=$(dirname -- "$source_dir")
export PATH=/data/home/epocha-dev-20261127T094500Z-init/toolchains/go/bin:/data/home/epocha-dev-20261127T094500Z-init/toolchains/node-v24.14.0-linux-x64/bin:$PATH
export GOTOOLCHAIN=local GOPROXY=off
export GOMODCACHE=/data/home/epocha-dev-20261127T094500Z-init/gomod
cd "$source_dir"
mkdir -p "$task_root/releases" "$task_root/data" "$task_root/private" "$task_root/evidence"
test -z "$(gofmt -l -- *.go)"
go vet ./...
go test -count=1 ./...
CGO_ENABLED=1 go test -race -count=1 ./...
for script in web/*.js; do node --check "$script"; done
release=$(mktemp -d "$task_root/releases/api-XXXXXXXX")
CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$release/epocha-foundation" .
sha256sum "$release/epocha-foundation" > "$release/SHA256SUMS"
if [[ ! -e "$task_root/private/config.json" ]]; then
  "$release/epocha-foundation" -init -config "$task_root/private/config.json"
fi
node migrate-api-config.mjs "$task_root/private/config.json"
if [[ -f "$task_root/service.pid" ]]; then
  pid=$(cat "$task_root/service.pid")
  if kill -0 "$pid" 2>/dev/null; then
    expected=$(cat "$task_root/service.executable")
    [[ "$(readlink "/proc/$pid/exe")" == "$expected" && "$expected" == "$task_root"/releases/*/epocha-foundation ]] || { echo 'Process identity differs' >&2; exit 1; }
    kill -TERM "$pid"
    for attempt in {1..40}; do
      if [[ ! -e "/proc/$pid/exe" ]]; then break; fi
      sleep 0.2
    done
    [[ ! -e "/proc/$pid/exe" ]] || { echo 'Previous process has not released its resources' >&2; exit 1; }
  fi
fi
if ss -H -ltn 'sport = :8500' | grep -q .; then echo 'Port remains occupied' >&2; exit 1; fi
nohup "$release/epocha-foundation" -listen 0.0.0.0:8500 -config "$task_root/private/config.json" -db "$task_root/data/api.db" > "$release/service.log" 2>&1 < /dev/null &
pid=$!
printf '%s\n' "$pid" > "$task_root/service.pid"
printf '%s\n' "$release/epocha-foundation" > "$task_root/service.executable"
for attempt in {1..40}; do
  if ! kill -0 "$pid" 2>/dev/null; then cat "$release/service.log" >&2; exit 1; fi
  if curl --max-time 2 -fsS http://127.0.0.1:8500/api/catalog > "$task_root/evidence/deployed-catalog.json"; then
    printf 'DEPLOYED=%s\n' "$release"
    exit 0
  fi
  sleep 0.2
done
echo 'Service readiness failed' >&2
exit 1
