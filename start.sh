#!/usr/bin/env bash
set -euo pipefail
source "$(dirname -- "${BASH_SOURCE[0]}")/require-linux.sh"
umask 077
source_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
task_root=$(dirname -- "$source_dir")
export PATH=/data/home/epocha-dev-20261127T094500Z-init/toolchains/go/bin:$PATH
export GOTOOLCHAIN=local
export GOPROXY=off GOMODCACHE=/data/home/epocha-dev-20261127T094500Z-init/gomod
cd "$source_dir"
if [[ -f "$task_root/service.pid" ]]; then
  existing_pid=$(cat "$task_root/service.pid")
  if [[ "$existing_pid" =~ ^[0-9]+$ ]] && kill -0 "$existing_pid" 2>/dev/null; then
    echo 'A recorded preview process is running. Refusing to replace it.' >&2
    exit 1
  fi
fi
if ss -H -ltn 'sport = :8500' | grep -q .; then
  echo 'Port 8500 is already in use. No process was changed.' >&2
  exit 1
fi
mkdir -p "$task_root/releases" "$task_root/evidence" "$task_root/data" "$task_root/private"
release=$(mktemp -d "$task_root/releases/api-XXXXXXXX")
CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$release/epocha-foundation" .
sha256sum "$release/epocha-foundation" > "$release/SHA256SUMS"
if [[ ! -e "$task_root/private/config.json" ]]; then "$release/epocha-foundation" -init -config "$task_root/private/config.json"; fi
nohup "$release/epocha-foundation" -listen 0.0.0.0:8500 -config "$task_root/private/config.json" -db "$task_root/data/api.db" > "$release/service.log" 2>&1 < /dev/null &
service_pid=$!
for attempt in {1..30}; do
  if ! kill -0 "$service_pid" 2>/dev/null; then cat "$release/service.log" >&2; exit 1; fi
  if [[ "$(curl --max-time 2 -fsS http://127.0.0.1:8500/healthz 2>/dev/null || true)" == 'foundation-preview' ]] && [[ "$(readlink "/proc/$service_pid/exe")" == "$release/epocha-foundation" ]]; then
    printf '%s\n' "$service_pid" > "$task_root/service.pid"
    printf '%s\n' "$release/epocha-foundation" > "$task_root/service.executable"
    printf 'Started foundation preview PID=%s\n' "$service_pid"
    exit 0
  fi
  sleep 0.2
done
echo 'Preview did not become ready; inspect the release log.' >&2
exit 1
