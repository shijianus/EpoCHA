#!/usr/bin/env bash
set -euo pipefail
umask 077
blocked() { printf 'BLOCKED: %s\n' "$1" >&2; exit 3; }
[[ $(uname -s) == Linux ]] || blocked 'Linux required'
[[ $# == 1 && $1 == /* && $1 != *,* ]] || { printf 'New absolute output directory required\n' >&2; exit 1; }
export GOTOOLCHAIN=local GOWORK=off GOPROXY=off GONOPROXY=none CGO_ENABLED=0
[[ $(go version) == 'go version go1.27.3 linux/'* ]] || blocked 'Go 1.27.3 required'
command -v node >/dev/null || blocked 'Node required'
unset DOCKER_CONTEXT
export DOCKER_HOST=unix:///var/run/docker.sock EPOCHA_OCR_IMAGE=epocha-r033-ocr:rdmkumlh
docker image inspect "$EPOCHA_OCR_IMAGE" >/dev/null 2>&1 || blocked 'approved local OCR image required'
root=$1
mkdir -m 700 -- "$root"
node - "$root/export.json" <<'JS'
const {resolve} = require('node:path'), Replace = {};
for (const id of ['r032', 'r037']) {
  Replace[resolve(id + '_export_test.go')] = resolve('docs/' + id + '-export_test.go.txt');
}
require('node:fs').writeFileSync(process.argv[2], JSON.stringify({Replace}), {flag:'wx'});
JS
EPOCHA_R037_EXPORT="$root/data" go test -mod=readonly -count=1 -overlay "$root/export.json" -run '^TestR037' -v .
bash experiments/visual-language/ocr/run.sh "$root/data" "$root/ocr" > "$root/ocr.log"
go build -mod=readonly -trimpath -o "$root/fixed-template" ./experiments/visual-language/recognize
"$root/fixed-template" -root "$root/data/public" -manifest "$root/data/public/manifest.json" \
  -out "$root/data/private/template-predictions.json"
node - "$root" <<'JS'
const fs = require('node:fs'), assert = require('node:assert/strict');
const {createHash} = require('node:crypto');
const root = process.argv[2], read = path => fs.readFileSync(root + '/' + path, 'utf8');
const generation = JSON.parse(read('data/public/generation.json'));
const manifest = JSON.parse(read('data/public/manifest.json'));
const privateRows = JSON.parse(read('data/private/ground-truth.json'));
const truth = new Map(privateRows.map(row => [row.id, row.answer]));
const versions = {texture:'r037.5', binary:'r037.5', legacy:'r028-r029', clear:'approved-font-sharp-style0'};
const pairs = new Map(), samples = new Map();
assert.equal(generation.scheduled, 300);
assert.equal(generation.failed, 0);
assert.equal(generation.spectrum_samples, 300);
assert.ok(Number.isFinite(generation.min_native_contrast) && generation.min_native_contrast >= 36);
assert.ok(Number.isFinite(generation.min_small_contrast) && generation.min_small_contrast >= 16);
for (const [value, limit] of [
  [generation.max_blurred_delta, 1.5], [generation.max_blurred_pixel_deviation, 1],
  [generation.max_blurred_rgb_deviation, .5], [generation.max_peak_pair, .2],
  [generation.max_mask_correlation, .4], [generation.max_edge_correlation, .4]
]) {
  assert.ok(Number.isFinite(value) && value >= 0 && value < limit);
}
assert.equal(manifest.length, 1200);
assert.equal(privateRows.length, 1200);
assert.equal(truth.size, 1200);
assert.equal(fs.readdirSync(root + '/data/public/samples').length, 1200);
for (const {id, pair_id:pair, mode, level, renderer, image, sha256} of manifest) {
  const answer = truth.get(id), file = id + '.png';
  assert.match(pair, /^[a-f0-9]{32}$/);
  assert.ok(/^(?=.*[A-Z])(?=.*[a-z])(?=.*[0-9])[A-Za-z0-9]{6}$/.test(answer));
  if (!pairs.has(pair)) pairs.set(pair, answer);
  assert.ok(pairs.get(pair) === answer && Object.hasOwn(versions, mode) && !samples.has(file));
  assert.equal(id, pair + '-' + mode);
  assert.equal(renderer, versions[mode]);
  assert.equal(level, 'hell');
  assert.equal(image, 'samples/' + file);
  const png = fs.readFileSync(root + '/data/public/' + image);
  assert.equal(createHash('sha256').update(png).digest('hex'), sha256);
  assert.ok(png.readUInt32BE(16) === 264 && png.readUInt32BE(20) === 96);
  samples.set(file, {mode, answer});
}
assert.equal(pairs.size, 300);
const {engine, configuration, configurations} = JSON.parse(read('ocr/ocr-summary.json'));
assert.match(engine, /^tesseract 5\.3\.4\s/m);
assert.match(engine, /^[a-f0-9]{64}\s+\S+\/eng\.traineddata$/m);
const calls = new Set(), hits = new Map();
for (const row of read('ocr/calls.tsv').trimEnd().split('\n')) {
  const [file, psm, rc, ns, extra] = row.split('\t');
  assert.ok(samples.has(file) && ['7','13'].includes(psm) && extra === undefined);
  assert.match(rc, /^(0|[1-9]\d{0,2})$/);
  assert.match(ns, /^[1-9]\d*$/);
  const key = file + '.psm' + psm;
  assert.ok(!calls.has(key));
  calls.add(key);
  const text = read('ocr/' + key + '.txt');
  const {mode, answer} = samples.get(file), group = 'psm' + psm + '/' + mode;
  const hit = rc === '0' && text.replace(/[^A-Za-z0-9]/g, '') === answer;
  hits.set(group, (hits.get(group) ?? 0) + Number(hit));
}
assert.equal(calls.size, 2400);
let ok = true;
for (const psm of ['psm7', 'psm13']) {
  for (const mode of Object.keys(versions)) {
    const result = configurations[psm][mode];
    assert.equal(result.n, 300);
    result.without_separators = hits.get(psm + '/' + mode);
    assert.ok(result.without_separators >= result.exact && result.without_separators <= result.n);
    ok &&= result.tool_failures === 0;
    if (mode === 'clear') ok &&= result.exact >= 120;
    if (mode === 'texture' || mode === 'binary') ok &&= result.without_separators === 0;
  }
}
const fixed = JSON.parse(read('data/private/template-predictions.json'));
assert.equal(fixed.engine, 'fixed-template-v2');
assert.equal(fixed.predictions.length, manifest.length);
const predictions = new Map(fixed.predictions.map(p => [p.image, p]));
assert.equal(predictions.size, manifest.length);
const groups = {};
for (const [file, {mode, answer}] of samples) {
  const p = predictions.get('samples/' + file);
  assert.ok(p && Number.isFinite(p.cpu_ms) && p.cpu_ms >= 0);
  const g = groups[mode] ??= {n:0, tool_failures:0, malformed:0, exact:0, characters:0, cpu_ms:[]};
  g.n++;
  g.cpu_ms.push(p.cpu_ms);
  if (p.error) { g.tool_failures++; continue; }
  if (typeof p.text !== 'string' || !/^[A-Za-z0-9]{6}$/.test(p.text)) { g.malformed++; continue; }
  g.exact += Number(p.text === answer);
  for (let i = 0; i < 6; i++) g.characters += Number(p.text[i] === answer[i]);
}
let templateOK = true;
for (const mode of Object.keys(versions)) {
  const g = groups[mode];
  assert.equal(g.n, 300);
  g.position_character_rate = g.characters / (6 * g.n);
  g.cpu_p95_ms = g.cpu_ms.sort((a,b) => a-b)[Math.ceil(.95 * g.n) - 1];
  delete g.cpu_ms;
  templateOK &&= g.tool_failures === 0 && g.malformed === 0;
  if (mode === 'clear') templateOK &&= g.exact >= 120;
  if (mode === 'texture' || mode === 'binary') templateOK &&= g.exact === 0 && g.position_character_rate < .05;
}
const summary = {renderer:'texture/r037.5', generation, calls:calls.size, engine, configuration, configurations,
  tesseract_gate:ok ? 'PASS' : 'FAIL', template_gate:templateOK ? 'PASS' : 'FAIL',
  template:{engine:fixed.engine, configuration:fixed.configuration, groups}, human:'NOT_RUN', other_models:'NOT_RUN'};
const json = JSON.stringify(summary, null, 2);
fs.writeFileSync(root + '/r037-summary.json', json + '\n', {flag:'wx', mode:0o600});
console.log(json);
if (!ok || !templateOK) process.exitCode = 1;
JS
sha256sum "$root/fixed-template" "$root/data/public/manifest.json" "$root/ocr/calls.tsv" "$root/r037-summary.json"
