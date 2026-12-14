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
assert.equal(privateRows.length, 1500);
const truth = new Map(privateRows.map(r => [r.id, r.answer]));
const pairs = new Map(), samples = new Map();
assert.equal(rows.length, 1500);
assert.equal(truth.size, 1500);
assert.equal(fs.readdirSync(root + '/data/public/samples').length, 1500);
for (const {id, pair_id:pair, mode, level, image, sha256, status} of rows) {
  const answer = truth.get(id), file = id + '.png';
  assert.ok(/^[a-f0-9]{32}$/.test(pair) && typeof answer === 'string' && /^[A-Za-z0-9]{6}$/.test(answer));
  if (!pairs.has(pair)) pairs.set(pair, answer);
  assert.ok(pairs.get(pair) === answer && !samples.has(file) && status === 'ok');
  if (mode === 'frames') {
    assert.ok(id.startsWith(pair + '-') && /^frame-(0\d|1[01])$/.test(id.slice(33)) && level === 'hell/' + pair);
  } else {
    assert.ok(['minimum','median','clear'].includes(mode) && id === pair + '-' + mode);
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
const calls = new Set(), failed = {psm7:0, psm13:0};
for (const line of read('ocr/calls.tsv').replace(/\n$/, '').split('\n')) {
  const [file, psm, rc, ns, extra] = line.split('\t');
  assert.ok(samples.has(file) && ['7','13'].includes(psm) && extra === undefined);
  assert.ok(/^(0|[1-9]\d{0,2})$/.test(rc) && Number(rc) <= 255 && /^[1-9]\d*$/.test(ns));
  const key = file + '.psm' + psm;
  assert.ok(!calls.has(key), 'duplicate OCR call');
  calls.add(key);
  failed['psm' + psm] += Number(rc !== '0');
  // Empty output is allowed and scored as malformed. A missing output invalidates the run.
  read('ocr/' + key + '.txt');
}
assert.equal(calls.size, 3000);
const summary = {renderer:'adaptive/r034.1', pairs:100, images:samples.size, calls:calls.size, configurations:{}};
let ok = true;
for (const psm of ['psm7', 'psm13']) {
  const groups = configurations[psm], results = {};
  let errors = 0;
  for (const mode of ['frames','minimum','median','clear']) {
    const {n, exact, malformed, tool_failures} = groups[mode];
    assert.equal(n, mode === 'frames' ? 1200 : 100);
    assert.ok([exact, malformed, tool_failures].every(x => Number.isInteger(x) && x >= 0));
    assert.ok(exact + malformed + tool_failures <= n);
    errors += tool_failures;
    let hits = exact;
    if (mode === 'frames') {
      const buckets = [...pairs.keys()].map(pair => levels[psm]['frames/hell/' + pair]);
      assert.ok(buckets.every(b => b.n === 12 && Number.isInteger(b.exact) && b.exact >= 0 && b.exact <= 12));
      assert.equal(buckets.reduce((total,b) => total + b.exact, 0), exact);
      hits = buckets.filter(b => b.exact > 0).length;
    }
    results[mode] = {n:100, exact:hits, exact_rate:hits/100, images:n, image_hits:exact, malformed, tool_failures};
    if (tool_failures || (mode === 'clear' ? hits < 40 : hits !== 0)) ok = false;
  }
  assert.equal(errors, failed[psm]);
  summary.configurations[psm] = results;
}
summary.status = ok ? 'PASS' : 'FAIL';
const report = JSON.stringify(summary, null, 2);
fs.writeFileSync(root + '/r034-summary.json', report + '\n', {flag:'wx', mode:0o600});
console.log(report);
if (!ok) process.exitCode = 1;
JS
sha256sum "$root/data/public/manifest.json" "$root/ocr/ocr-summary.json" "$root/r034-summary.json"
