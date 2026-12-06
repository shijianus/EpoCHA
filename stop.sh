#!/usr/bin/env bash
set -euo pipefail
source "$(dirname -- "${BASH_SOURCE[0]}")/require-linux.sh"
source_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
task_root=$(dirname -- "$source_dir")
service_pid=$(cat "$task_root/service.pid")
service_executable=$(cat "$task_root/service.executable")
[[ "$service_pid" =~ ^[0-9]+$ ]] || { echo 'Invalid process receipt' >&2; exit 1; }
[[ "$service_executable" == "$task_root"/releases/foundation-*/epocha-foundation || "$service_executable" == "$task_root"/releases/api-*/epocha-foundation ]] || { echo 'Executable is outside this preview' >&2; exit 1; }
[[ "$(readlink "/proc/$service_pid/exe")" == "$service_executable" ]] || { echo 'Process identity differs; nothing was stopped' >&2; exit 1; }
kill -TERM "$service_pid"
echo 'Sent graceful shutdown to this foundation preview only. Files and history retained.'
