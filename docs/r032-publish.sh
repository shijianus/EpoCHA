#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ $(uname -s) == Linux ]] || { echo 'BLOCKED: Linux required'; exit 3; }
export PATH="/data/home/.cache/epocha-go1.27.3/go1.27.3/bin:$PATH"
export GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=vendor TMPDIR=/var/tmp
root=$(cd "$(dirname "$0")/.." && pwd)
r=${1:?isolated R032 deployment root required}
research=${2:?explicit R032 public research directory required}
[[ $r == /data/home/epocha-r032-20261209 ]]
[[ $research == "$r/eval-final/dataset/public" && -d $research ]]
test ! -e "$research/ground-truth.json" && test ! -e "$research/private"
for asset in evaluation-plan.json index.html research.js style.css manifest.json generation.json frame-manifest.json ocr-summary.json; do test -s "$research/$asset"; done
old_research=/data/home/epocha-r030-20261207/holdout-v2/public
combined_research="$r/runtime/research"
test -s "$old_research/index.html"
test -s "$old_research/blind.html"
test -s "$old_research/blind-manifest.json"
test ! -e "$combined_research"
port=8513
full="$r/evidence/full-final"
test "$(cat "$r/evidence/full-final-invocation.rc")" = 0
sha256sum -c "$full/binary.sha256"
test -z "$(ss -H -ltn "sport = :$port")"
test ! -e "$r/runtime/config.json"
test ! -e "$r/runtime/data/preview.db"
test ! -e "$r/runtime/server.pid"
test ! -e "$r/release/epocha-foundation"
test -f "$r/source-runtime.tar.gz"
test -s "$r/evidence/historical-binaries.sha256"
node - "$r/evidence/historical-binaries.sha256" <<'JS'
const assert=require('node:assert/strict'),fs=require('node:fs');
const entries=fs.readFileSync(process.argv[2],'utf8').trim().split('\n');
for(const binary of [
 '/data/home/epocha-fog22-20261207/release/epocha-foundation',
 '/data/home/epocha-visual-language-20261207/release/epocha-foundation',
 '/data/home/epocha-r029-20261207/release/epocha-foundation',
 '/data/home/epocha-r030-20261207/release/epocha-r030-viewport'
])assert.ok(entries.some(line=>/^[a-f0-9]{64}  /.test(line)&&line.slice(66)===binary),'missing historical SHA-256: '+binary);
JS
sha256sum -c "$r/evidence/historical-binaries.sha256"
sha256sum -c "$root/docs/r030-evidence/runtime-binary-delivery.sha256"
sha256sum -c "$root/docs/r031-evidence/source-and-binary.sha256"
for old in 8508 8509 8510 8511 8512; do test -n "$(ss -H -ltn "sport = :$old")"; done
ss -H -ltnp '( sport = :8508 or sport = :8509 or sport = :8510 or sport = :8511 or sport = :8512 )' | sort > "$r/evidence/historical-listeners-before.txt"
mkdir -p "$r/runtime/data" "$combined_research/r032" "$r/release" "$r/logs"
cp -a "$old_research/." "$combined_research/"
cp -a "$research/." "$combined_research/r032/"
test -s "$combined_research/index.html"
test -s "$combined_research/blind.html"
test -s "$combined_research/blind-manifest.json"
for asset in evaluation-plan.json index.html manifest.json generation.json frame-manifest.json ocr-summary.json; do test -s "$combined_research/r032/$asset"; done
cp "$full/epocha-foundation" "$r/release/epocha-foundation"
bin="$r/release/epocha-foundation"
instabox-port publish "$port" > "$r/evidence/published-url.txt"
base=''
while IFS= read -r line; do if [[ $line == https://* ]]; then base=$line; fi; done < "$r/evidence/published-url.txt"
[[ $base == https://8513-*.instabox.tech ]]
printf '%s\n' "$base" > "$r/runtime/public-url"
printf '%s\n' "$combined_research" > "$r/runtime/research-dir"
"$bin" -init -config "$r/runtime/config.json" -base "$base" > "$r/logs/init.txt" 2>&1
node - "$r/runtime/config.json" <<'JS'
const assert=require('node:assert/strict'),fs=require('node:fs'),p=process.argv[2],c=JSON.parse(fs.readFileSync(p));
const modes=['negative','deconstructed','contour','fragmented','gestalt','texture','adaptive','adaptive-negative','relief'];
c.experimental_visual_modes=modes;const demo=c.sites.find(s=>s.site_key===c.demo_site);assert.ok(demo);
demo.visual_modes=modes;demo.types=['entry','hold','text-recognition'];demo.levels=['classic','easy','standard','enhanced','hell'];
fs.writeFileSync(p,JSON.stringify(c,null,2)+'\n',{mode:0o600});
JS
test -z "$(ss -H -ltn "sport = :$port")"
GOMAXPROCS=1 nohup "$bin" -listen "0.0.0.0:$port" -config "$r/runtime/config.json" -db "$r/runtime/data/preview.db" -research-dir "$combined_research" > "$r/logs/server.txt" 2>&1 </dev/null &
pid=$!
printf '%s\n' "$pid" > "$r/runtime/server.pid"
ready=0
for attempt in {1..30}; do
 kill -0 "$pid"
 if [[ $(readlink "/proc/$pid/exe") == "$bin" ]] && curl -fsS --max-time 2 "http://127.0.0.1:$port/healthz" > "$r/evidence/health-local.txt" 2>/dev/null; then ready=1; break; fi
 sleep 1
done
test "$ready" = 1
curl -fsS --retry 4 --retry-delay 1 --max-time 20 "$base/healthz" > "$r/evidence/health-public.txt"
curl -fsS --retry 4 --retry-delay 1 --max-time 20 "$base/research" > "$r/evidence/research-old.txt"
curl -fsS --retry 4 --retry-delay 1 --max-time 20 "$base/research/blind" > "$r/evidence/research-blind-old.txt"
curl -fsS --retry 4 --retry-delay 1 --max-time 20 "$base/research/r032/" > "$r/evidence/research-r032.txt"
curl -fsS --retry 4 --retry-delay 1 --max-time 20 "$base/research/r032/manifest.json" > "$r/evidence/research-r032-manifest.json"
curl -fsS --retry 4 --retry-delay 1 --max-time 20 "$base/research/r032/generation.json" > "$r/evidence/research-r032-generation.json"
curl -fsS --retry 4 --retry-delay 1 --max-time 20 "$base/research/r032/ocr-summary.json" > "$r/evidence/research-r032-ocr-summary.json"
sha256sum "$r/source-runtime.tar.gz" "$bin" > "$r/evidence/source-and-binary.sha256"
node "$root/docs/r031-http.mjs" "$base" "$r/evidence"
node --input-type=module - "$base" "$r/evidence" <<'JS'
import assert from 'node:assert/strict';
import {writeFile} from 'node:fs/promises';
import {createHash} from 'node:crypto';
const [base,out]=process.argv.slice(2),records=[];
async function get(path){const response=await fetch(base+path);assert.equal(response.status,200,path);const body=Buffer.from(await response.arrayBuffer());assert.ok(body.length,path);records.push({path,status:response.status,bytes:body.length,sha256:createHash('sha256').update(body).digest('hex')});return {response,body};}
for(const path of ['/research','/research/blind','/research/r032/','/research/r032/evaluation-plan.json','/research/r032/manifest.json','/research/r032/generation.json','/research/r032/frame-manifest.json','/research/r032/ocr-summary.json'])await get(path);
const blind=JSON.parse((await get('/research/blind-manifest.json')).body.toString('utf8'));
function findBlindImage(value){if(typeof value==='string'&&/^blind-images\/[a-f0-9-]+\.png$/.test(value))return value;if(Array.isArray(value)){for(const item of value){const found=findBlindImage(item);if(found)return found;}}else if(value&&typeof value==='object'){for(const item of Object.values(value)){const found=findBlindImage(item);if(found)return found;}}}
const oldImage=findBlindImage(blind);assert.ok(oldImage,'old blind study must retain a public image');
const oldPng=await get('/research/'+oldImage);assert.equal(oldPng.response.headers.get('content-type'),'image/png');assert.equal(oldPng.body.subarray(0,8).toString('hex'),'89504e470d0a1a0a');
const frames=JSON.parse((await get('/research/r032/frame-manifest.json')).body.toString('utf8'));
assert.ok(Array.isArray(frames)&&frames.length>0,'R032 must expose public frames');
assert.match(frames[0].image,/^samples\/[a-f0-9-]+\.png$/);
const newPng=await get('/research/r032/'+frames[0].image);assert.equal(newPng.response.headers.get('content-type'),'image/png');assert.equal(newPng.body.subarray(0,8).toString('hex'),'89504e470d0a1a0a');
await writeFile(out+'/research-probes.json',JSON.stringify({status:'PASS',oldBlindImage:oldImage,r032Frame:frames[0].image,records},null,2)+'\n',{mode:0o600});
JS
sha256sum -c "$r/evidence/historical-binaries.sha256"
sha256sum -c "$root/docs/r030-evidence/runtime-binary-delivery.sha256"
sha256sum -c "$root/docs/r031-evidence/source-and-binary.sha256"
ss -H -ltnp '( sport = :8508 or sport = :8509 or sport = :8510 or sport = :8511 or sport = :8512 )' | sort > "$r/evidence/historical-listeners-after.txt"
cmp "$r/evidence/historical-listeners-before.txt" "$r/evidence/historical-listeners-after.txt"
printf 'PUBLIC_BASE=%s\nPUBLIC_URL=%s/play/text-recognition?level=hell&render_mode=relief\nRESEARCH_URL=%s/research\n' "$base" "$base" "$base"
