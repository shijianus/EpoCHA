#!/usr/bin/env bash
# From the R034 module on Linux: bash docs/r034-ocr.sh /var/tmp/r034-new-run
# EPOCHA_OCR_IMAGE selects the already approved, locally available evaluation image.
set -euo pipefail
umask 077
blocked() { printf 'BLOCKED: %s\n' "$1" >&2; exit 3; }
[[ $(uname -s) == Linux ]] || blocked 'Linux required'
[[ $# == 1 && $1 == /* && $1 != *,* ]] || { printf 'Provide one new absolute output directory\n' >&2; exit 1; }
root=$1
export GOTOOLCHAIN=local GOPROXY=off GONOPROXY=none GOWORK=off CGO_ENABLED=0
export EPOCHA_OCR_IMAGE=${EPOCHA_OCR_IMAGE:-epocha-visual-ocr:r028}
[[ $(go version) == 'go version go1.27.3 linux/'* ]] || blocked 'Go 1.27.3 required'
command -v node >/dev/null || blocked 'Node required'
command -v chromium >/dev/null || blocked 'Chromium required for Canvas midpoints'
chromium --version
[[ ${DOCKER_HOST:-unix:///var/run/docker.sock} == unix:///* ]] || blocked 'local Docker socket required'
unset DOCKER_CONTEXT
export DOCKER_HOST=${DOCKER_HOST:-unix:///var/run/docker.sock}
docker image inspect "$EPOCHA_OCR_IMAGE" >/dev/null 2>&1 || blocked 'approved local OCR image unavailable'
mkdir -m 700 -- "$root"
node - "$root/export.json" <<'JS'
const {resolve} = require('node:path'), Replace = {};
for (const id of ['r032', 'r034']) {
  Replace[resolve(id + '_export_test.go')] = resolve('docs/' + id + '-export_test.go.txt');
}
require('node:fs').writeFileSync(process.argv[2], JSON.stringify({Replace}), {flag:'wx'});
JS
EPOCHA_R034_EXPORT="$root/data" go test -mod=readonly -count=1 -overlay "$root/export.json" -run '^TestR034Export$' .
node - "$root" <<'JS'
const fs = require('node:fs'), {createHash} = require('node:crypto'), assert = require('node:assert/strict');
const root = process.argv[2], read = path => fs.readFileSync(root + '/' + path, 'utf8');
const rows = JSON.parse(read('data/public/manifest.json'));
const privateRows = JSON.parse(read('data/private/ground-truth.json'));
const pairs = new Map(), samples = new Map();
const series = {frames:'frame', canvas:'canvas'};
const singles = ['minimum','median','canvas-minimum','canvas-median','clear'];
const expected = 100 * (12 * Object.keys(series).length + singles.length);
assert.equal(privateRows.length, expected);
const truth = new Map(privateRows.map(r => [r.id, r.answer]));
assert.equal(rows.length, expected);
assert.equal(truth.size, expected);
assert.equal(fs.readdirSync(root + '/data/public/samples').length, expected);
for (const {id, pair_id:pair, mode, level, renderer, image, sha256, status} of rows) {
  const answer = truth.get(id), file = id + '.png';
  assert.ok(/^[a-f0-9]{32}$/.test(pair) && typeof answer === 'string' && /^[A-Za-z0-9]{6}$/.test(answer));
  if (!pairs.has(pair)) pairs.set(pair, answer);
  assert.ok(pairs.get(pair) === answer && !samples.has(file) && status === 'ok');
  assert.equal(renderer, mode === 'clear' ? 'approved-font-sharp-style0' : 'r034.2');
  if (Object.hasOwn(series, mode)) {
    assert.equal(id.slice(0,-2), pair + '-' + series[mode] + '-');
    assert.match(id.slice(-2), /^(0\d|1[01])$/);
    assert.equal(level, 'hell/' + pair);
  } else {
    assert.ok(singles.includes(mode) && id === pair + '-' + mode);
    assert.equal(level, mode === 'clear' ? 'clean' : 'hell');
  }
  assert.equal(image, 'samples/' + file);
  const path = root + '/data/public/' + image;
  assert.ok(fs.lstatSync(path).isFile());
  const png = fs.readFileSync(path);
  assert.equal(createHash('sha256').update(png).digest('hex'), sha256);
  assert.equal(png.subarray(0,8).toString('hex'), '89504e470d0a1a0a');
  assert.ok(png.readUInt32BE(16) === 264 && png.readUInt32BE(20) === 96);
  samples.set(file, mode);
}
assert.equal(pairs.size, 100);
// Only the existing runner mounts PNGs. Its score.mjs owns all exact-string comparisons.
const run = require('node:child_process').spawnSync('bash', ['experiments/visual-language/ocr/run.sh', root + '/data', root + '/ocr'],
  {stdio:['ignore','ignore','inherit']});
if (run.status !== 0) {
  console.error(run.status === 3 ? 'BLOCKED: OCR runtime unavailable' : 'OCR runner failed');
  process.exit(run.status ?? 1);
}
const {engine, configurations, levels} = JSON.parse(read('ocr/ocr-summary.json'));
assert.match(engine, /^tesseract 5\.3\.4\s/m);
assert.match(engine, /^[a-f0-9]{64}\s+\S+\/eng\.traineddata$/m);
const calls = new Map(), failed = {psm7:0, psm13:0};
for (const line of read('ocr/calls.tsv').replace(/\n$/, '').split('\n')) {
  const [file, psm, rc, ns, extra] = line.split('\t');
  assert.ok(samples.has(file) && ['7','13'].includes(psm) && extra === undefined);
  assert.ok(/^(0|[1-9]\d{0,2})$/.test(rc) && Number(rc) <= 255 && /^[1-9]\d*$/.test(ns));
  const key = file + '.psm' + psm;
  assert.ok(!calls.has(key), 'duplicate OCR call');
  calls.set(key, {ok:rc === '0', ms:Number(ns)/1e6});
  failed['psm' + psm] += Number(rc !== '0');
  // Empty output is allowed and scored as malformed. A missing output invalidates the run.
  read('ocr/' + key + '.txt');
}
assert.equal(calls.size, 2 * expected);
const summary = {renderer:'adaptive/r034.2', pairs:100, images:samples.size, calls:calls.size, configurations:{}};
let ok = true;
for (const psm of ['psm7', 'psm13']) {
  const groups = configurations[psm], results = {};
  let errors = 0;
  for (const mode of [...Object.keys(series), ...singles]) {
    const {n, exact, malformed, tool_failures} = groups[mode];
    assert.equal(n, Object.hasOwn(series, mode) ? 1200 : 100);
    assert.ok([exact, malformed, tool_failures].every(x => Number.isInteger(x) && x >= 0));
    assert.ok(exact + malformed + tool_failures <= n);
    errors += tool_failures;
    let hits = exact;
    if (Object.hasOwn(series, mode)) {
      const buckets = [...pairs.keys()].map(pair => levels[psm][mode + '/hell/' + pair]);
      assert.ok(buckets.every(b => b.n === 12 && Number.isInteger(b.exact) && b.exact >= 0 && b.exact <= 12));
      assert.equal(buckets.reduce((total,b) => total + b.exact, 0), exact);
      hits = buckets.filter(b => b.exact > 0).length;
    }
    const wall = new Map();
    for (const row of rows) {
      if (row.mode !== mode) continue;
      const {ms} = calls.get(row.id + '.png.' + psm);
      wall.set(row.pair_id, (wall.get(row.pair_id) ?? 0) + ms);
    }
    const times = [...wall.values()].sort((a,b) => a-b);
    assert.equal(times.length, 100);
    assert.ok(times.every(ms => Number.isFinite(ms) && ms > 0));
    results[mode] = {n:100, exact:hits, exact_rate:hits/100, images:n, image_hits:exact, malformed, tool_failures,
      per_pair_wall_p50_ms:times[49], per_pair_wall_p95_ms:times[94]};
    if (tool_failures || (mode === 'clear' ? hits < 40 : hits !== 0)) ok = false;
  }
  // Report partial recognition separately. These views contain one complete glyph.
  const single = {images:0, one_alphanumeric:0, exact:0, matched_positions_per_pair:Array(7).fill(0)};
  const matched = new Map();
  for (const {id,mode,pair_id} of rows) {
    if (mode !== 'frames' || Number(id.slice(-2)) % 2 !== 0) continue;
    const key = id + '.png.' + psm;
    if (!matched.has(pair_id)) matched.set(pair_id, {seen:0, correct:0});
    const pair = matched.get(pair_id);
    pair.seen++;
    single.images++;
    if (!calls.get(key).ok) continue;
    const text = read('ocr/' + key + '.txt').replace(/[\r\n]+$/, '');
    if (/^[A-Za-z0-9]$/.test(text)) {
      single.one_alphanumeric++;
      if (text === truth.get(id)[Number(id.slice(-2))/2]) {
        single.exact++;
        pair.correct++;
      }
    }
  }
  assert.equal(single.images, 600);
  assert.equal(matched.size, 100);
  for (const pair of matched.values()) {
    assert.equal(pair.seen, 6);
    single.matched_positions_per_pair[pair.correct]++;
  }
  if (single.matched_positions_per_pair[6] !== 0) ok = false;
  assert.equal(errors, failed[psm]);
  summary.configurations[psm] = {...results, single_glyph:single};
}
summary.status = ok ? 'PASS' : 'FAIL';
const report = JSON.stringify(summary, null, 2);
fs.writeFileSync(root + '/r034-summary.json', report + '\n', {flag:'wx', mode:0o600});
console.log(report);
if (!ok) process.exitCode = 1;
JS
sha256sum "$root/data/public/manifest.json" "$root/ocr/ocr-summary.json" "$root/r034-summary.json"
