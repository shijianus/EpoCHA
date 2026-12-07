#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ $(uname -s) == Linux ]] || { echo 'BLOCKED: Linux required'; exit 3; }
r=${1:?isolated R030 deployment root required}
port=8511
[[ $r == /data/home/epocha-r030-* ]]
test "$(cat "$r/evidence/full-delivery.rc")" = 0
test -z "$(ss -H -ltn "sport = :$port")"
test ! -e "$r/runtime/config.json"
test ! -e "$r/release/epocha-foundation"
sha256sum -c "$r/evidence/historical-binaries.sha256"
mkdir -p "$r/runtime/data" "$r/release" "$r/logs"
cp "$r/evidence/full-delivery/epocha-foundation" "$r/release/epocha-foundation"
bin="$r/release/epocha-foundation"
instabox-port publish "$port" > "$r/evidence/published-url.txt"
base=''
while IFS= read -r line;do if [[ $line == https://* ]];then base=$line;fi;done < "$r/evidence/published-url.txt"
[[ $base == https://8511-*.instabox.tech ]]
printf '%s\n' "$base" > "$r/runtime/public-url"
"$bin" -init -config "$r/runtime/config.json" -base "$base" > "$r/logs/init.txt" 2>&1
node - "$r/runtime/config.json" <<'JS'
const fs=require('fs'),p=process.argv[2],c=JSON.parse(fs.readFileSync(p));const modes=['negative','deconstructed','contour','fragmented','gestalt','texture','adaptive','adaptive-negative'];
c.experimental_visual_modes=modes;const demo=c.sites.find(s=>s.site_key===c.demo_site);demo.visual_modes=modes;demo.types=['entry','hold','text-recognition'];demo.levels=['classic','easy','standard','enhanced','hell'];fs.writeFileSync(p,JSON.stringify(c,null,2)+'\n',{mode:0o600});
JS
GOMAXPROCS=1 nohup "$bin" -listen "0.0.0.0:$port" -config "$r/runtime/config.json" -db "$r/runtime/data/preview.db" -research-dir "$r/holdout-v2/public" > "$r/logs/server.txt" 2>&1 </dev/null &
pid=$!
printf '%s\n' "$pid" > "$r/runtime/server.pid"
ready=0
for attempt in {1..30};do kill -0 "$pid";if [[ $(readlink "/proc/$pid/exe") == "$bin" ]]&&curl -fsS --max-time 2 "http://127.0.0.1:$port/healthz" > "$r/evidence/health-local.txt" 2>/dev/null;then ready=1;break;fi;sleep 1;done
test "$ready" = 1
curl -fsS --retry 4 --retry-delay 1 --max-time 20 "$base/healthz" > "$r/evidence/health-public.txt"
sha256sum "$bin" > "$r/evidence/runtime-binary.sha256"
cat "/proc/$pid/status" > "$r/evidence/process-start.txt"
for old in 8508 8509 8510;do curl -fsS --max-time 20 "https://$old-agrddwzirdph7xgmckzvdett74.instabox.tech/" -o "$r/evidence/old-$old-home.html";done
ss -ltnp '( sport = :8508 or sport = :8509 or sport = :8510 or sport = :8511 )' > "$r/evidence/ports-after.txt"
printf 'PUBLIC_URL=%s\n' "$base"
