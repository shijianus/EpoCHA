set -euo pipefail
umask 077
r=/data/home/epocha-fog22-20261207
bin="$r/release/epocha-foundation"
port=8508
base=https://8508-agrddwzirdph7xgmckzvdett74.instabox.tech
[[ "$(uname -s)" == Linux ]]
test "$(cat "$r/evidence/release-check.rc")" = 0
test -z "$(ss -H -ltn "sport = :$port")"
mkdir -p "$r/runtime/data"
if [[ ! -e "$r/runtime/preview.json" ]]; then "$bin" -init -config "$r/runtime/preview.json" -base "$base"; fi
nohup "$bin" -listen "0.0.0.0:$port" -config "$r/runtime/preview.json" -db "$r/runtime/data/preview.db" > "$r/runtime/server.log" 2>&1 </dev/null &
pid=$!
printf '%s\n' "$pid" > "$r/runtime/server.pid"
printf '%s\n' "$bin" > "$r/runtime/server.executable"
ready=0
for attempt in {1..30}; do
 if ! kill -0 "$pid" 2>/dev/null; then echo 'Candidate process exited' >&2; exit 1; fi
 if [[ "$(readlink "/proc/$pid/exe" || true)" == "$bin" ]] && curl -fsS --max-time 2 "http://127.0.0.1:$port/healthz" > "$r/evidence/health-local.txt" 2>/dev/null; then ready=1; break; fi
 sleep 1
done
test "$ready" = 1
sha256sum -c "$r/evidence/binary.sha256"
instabox-port publish "$port" > "$r/evidence/published-url.txt"
cat "$r/evidence/published-url.txt"
curl -fsS --retry 4 --retry-delay 1 --max-time 15 "$base/healthz" > "$r/evidence/health-public.txt"
cd "$r/app"
node docs/fog22-http.mjs "$base" "$r/app" "$r/evidence"
printf 'PUBLIC_URL=%s/play/text-recognition?level=hell\n' "$base"