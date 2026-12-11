#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ $(uname -s) == Linux ]] || { printf 'BLOCKED: Linux required\n'; exit 3; }
r=${1:?new isolated deployment root required}
source=${2:?tested source directory required}
full="$r/evidence/current-full-final"
[[ $r == /data/home/epocha-r032-restored-20261211 && -d $source ]]
[[ $(cat "$r/evidence/current-full-final.rc") == 0 ]]
sha256sum -c "$full/binary.sha256"
research="$r/runtime/research"
for asset in index.html blind.html blind-manifest.json machine-summary.json r032/index.html r032/manifest.json r032/ocr-summary.json r032/sheets/relief-gallery-24.png; do test -s "$research/$asset"; done
test ! -e "$research/ground-truth.json"
test ! -e "$research/r032/ground-truth.json"
test ! -e "$r/runtime/config.json"
test ! -e "$r/runtime/data/preview.db"
test ! -e "$r/runtime/server.pid"
test ! -e "$r/release/epocha-foundation"
test -z "$(ss -H -ltn 'sport = :8513')"
ss -H -ltnp | sort > "$r/evidence/listeners-before.txt"
mkdir -p "$r/runtime/data" "$r/release" "$r/logs"
cp "$full/epocha-foundation" "$r/release/epocha-foundation"
bin="$r/release/epocha-foundation"
instabox-port publish 8513 > "$r/evidence/published-url.txt"
base=''
while IFS= read -r line; do if [[ $line == https://* ]]; then base=$line; fi; done < "$r/evidence/published-url.txt"
[[ $base == https://8513-agrbyynqio6qojnhjiwwmbvrce.instabox.tech ]]
printf '%s\n' "$base" > "$r/runtime/public-url"
"$bin" -init -config "$r/runtime/config.json" -base "$base" > "$r/logs/init.txt" 2>&1
node - "$r/runtime/config.json" <<'JS'
const assert=require('node:assert/strict'),fs=require('node:fs'),p=process.argv[2],c=JSON.parse(fs.readFileSync(p));
const modes=['negative','deconstructed','contour','fragmented','gestalt','texture','adaptive','adaptive-negative','relief'];
c.experimental_visual_modes=modes;
const demo=c.sites.find(s=>s.site_key===c.demo_site);assert.ok(demo);
demo.visual_modes=modes;demo.types=['entry','hold','text-recognition'];demo.levels=['classic','easy','standard','enhanced','hell'];
fs.writeFileSync(p,JSON.stringify(c,null,2)+'\n',{mode:0o600});
JS
test -z "$(ss -H -ltn 'sport = :8513')"
GOMAXPROCS=1 nohup "$bin" -listen 0.0.0.0:8513 -config "$r/runtime/config.json" -db "$r/runtime/data/preview.db" -research-dir "$research" > "$r/logs/server.txt" 2>&1 </dev/null &
pid=$!
printf '%s\n' "$pid" > "$r/runtime/server.pid"
ready=0
for attempt in {1..30}; do
 kill -0 "$pid"
 if [[ $(readlink "/proc/$pid/exe") == "$bin" ]] && curl -fsS --max-time 2 http://127.0.0.1:8513/healthz > "$r/evidence/health-local.txt" 2>/dev/null; then ready=1; break; fi
 sleep 1
done
test "$ready" = 1
curl -fsS --retry 3 --max-time 20 "$base/healthz" > "$r/evidence/health-public.txt"
sha256sum "$bin" > "$r/evidence/running-binary.sha256"
node "$source/docs/r031-http.mjs" "$base" "$r/evidence"
ss -H -ltnp | sort > "$r/evidence/listeners-after.txt"
printf 'PUBLIC_BASE=%s\nRESULT=PASS SCRIPT_RC=0\n' "$base"
