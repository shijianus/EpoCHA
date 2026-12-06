#!/usr/bin/env bash
set -euo pipefail
source "$(dirname -- "${BASH_SOURCE[0]}")/require-linux.sh"
umask 077
source_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
task_root=$(dirname -- "$source_dir")
export PATH=/data/home/epocha-dev-20261127T094500Z-init/toolchains/node-v24.14.0-linux-x64/bin:$PATH
for port in 9223 18510 18511; do
  [[ -z "$(ss -H -ltn "sport = :$port")" ]] || { echo "Test port $port occupied" >&2; exit 1; }
done
browser_root=/data/home/epocha-dev-20261127T094500Z-init/browser-root
profile=$(mktemp -d /var/tmp/epocha-entry-firefox-XXXXXX)
printf 'BROWSER_PROFILE=%s\n' "$profile"
if [[ "${ENTRY_REDUCED:-0}" == 1 ]]; then
  printf '%s\n' 'user_pref("ui.prefersReducedMotion", 1);' > "$profile/user.js"
fi
LD_LIBRARY_PATH="$browser_root/usr/lib/x86_64-linux-gnu:$browser_root/usr/lib/firefox-esr" \
  "$browser_root/usr/lib/firefox-esr/firefox-esr" --headless --no-remote --profile "$profile" --remote-debugging-port 9223 > "$profile/browser.log" 2>&1 &
browser_pid=$!
cleanup() {
  if [[ -e "/proc/$browser_pid/exe" && "$(readlink "/proc/$browser_pid/exe")" == "$browser_root/usr/lib/firefox-esr/firefox-esr" ]]; then
    kill -TERM "$browser_pid"
    wait "$browser_pid" || true
  fi
}
trap cleanup EXIT
for attempt in {1..100}; do
  kill -0 "$browser_pid"
  if [[ -n "$(ss -H -ltn 'sport = :9223')" ]]; then break; fi
  sleep 0.1
done
cd "$source_dir"
node entry-browser-check.mjs
if [[ "${RUN_EMBED:-0}" == 1 ]]; then node embed-browser-check.mjs; fi
