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
export DOCKER_HOST=${DOCKER_HOST:-unix:///var/run/docker.sock}
[[ $DOCKER_HOST == unix:///* ]] || blocked 'local Docker socket required'
export EPOCHA_OCR_IMAGE=${EPOCHA_OCR_IMAGE:-epocha-r033-ocr:rdmkumlh}
docker image inspect "$EPOCHA_OCR_IMAGE" >/dev/null 2>&1 || blocked 'approved local OCR image required'
root=$1
mkdir -m 700 -- "$root"
node - "$root/export.json" <<'JS'
const {resolve} = require('node:path'), Replace = {};
for (const id of ['r032', 'r036']) {
  Replace[resolve(id + '_export_test.go')] = resolve('docs/' + id + '-export_test.go.txt');
}
require('node:fs').writeFileSync(process.argv[2], JSON.stringify({Replace}), {flag:'wx'});
JS
EPOCHA_R036_EXPORT="$root/data" go test -mod=readonly -count=1 -overlay "$root/export.json" -run '^TestR036Export$' .
node - "$root" <<'JS'
const fs = require('node:fs'), assert = require('node:assert/strict');
const {createHash} = require('node:crypto'), {spawnSync} = require('node:child_process');
const root = process.argv[2], read = path => fs.readFileSync(root + '/' + path, 'utf8');
const batch = Object.hasOwn(process.env, 'EPOCHA_R036_REPLAY') ? 'replay' : 'fresh';
if (batch === 'replay') {
  const original = fs.readFileSync(process.env.EPOCHA_R036_REPLAY);
  assert.ok(original.equals(fs.readFileSync(root + '/data/private/inputs.json')), 'private inputs changed during replay');
}
const manifest = JSON.parse(read('data/public/manifest.json'));
const generation = JSON.parse(read('data/public/generation.json'));
const privateRows = JSON.parse(read('data/private/ground-truth.json'));
const truth = new Map(privateRows.map(r => [r.id, r.answer]));
const versions = new Map([['contour','r036.3'], ['binary','r036.3'], ['legacy','r028-r029'], ['clear','approved-font-sharp-style0']]);
const pairs = new Map(), samples = new Map();
assert.equal(generation.scheduled, 300);
assert.equal(generation.failed, 0);
assert.equal(manifest.length, 1200);
assert.equal(privateRows.length, 1200);
assert.equal(truth.size, 1200);
assert.equal(fs.readdirSync(root + '/data/public/samples').length, 1200);
for (const {id, pair_id:pair, mode, level, renderer, image, sha256} of manifest) {
  const answer = truth.get(id), file = id + '.png';
  assert.match(pair, /^[a-f0-9]{32}$/);
  assert.match(answer, /^(?=.*[A-Z])(?=.*[a-z])(?=.*[0-9])[A-Za-z0-9]{6}$/);
  if (!pairs.has(pair)) pairs.set(pair, answer);
  assert.ok(pairs.get(pair) === answer && versions.has(mode) && !samples.has(file));
  assert.equal(id, pair + '-' + mode);
  assert.equal(renderer, versions.get(mode));
  assert.equal(level, 'hell');
  assert.equal(image, 'samples/' + file);
  const path = root + '/data/public/' + image;
  assert.ok(fs.lstatSync(path).isFile());
  const png = fs.readFileSync(path);
  assert.equal(createHash('sha256').update(png).digest('hex'), sha256);
  assert.equal(png.subarray(0,8).toString('hex'), '89504e470d0a1a0a');
  assert.ok(png.readUInt32BE(16) === 264 && png.readUInt32BE(20) === 96);
  samples.set(file, {mode, answer});
}
assert.equal(pairs.size, 300);
const run = spawnSync('bash', ['experiments/visual-language/ocr/run.sh', root + '/data', root + '/ocr'],
  {stdio:['ignore','ignore','inherit']});
if (run.status !== 0) process.exit(run.status ?? 1);
const {engine, configurations} = JSON.parse(read('ocr/ocr-summary.json'));
assert.match(engine, /^tesseract 5\.3\.4\s/m);
assert.match(engine, /^[a-f0-9]{64}\s+\S+\/eng\.traineddata$/m);
const calls = new Set(), matches = new Map();
for (const row of read('ocr/calls.tsv').trimEnd().split('\n')) {
  const [file, psm, rc, ns, extra] = row.split('\t');
  assert.ok(samples.has(file) && ['7','13'].includes(psm) && extra === undefined);
  assert.match(rc, /^(0|[1-9]\d{0,2})$/);
  assert.match(ns, /^[1-9]\d*$/);
  const key = file + '.psm' + psm;
  assert.ok(!calls.has(key), 'duplicate OCR call');
  calls.add(key);
  const text = read('ocr/' + key + '.txt');
  const {mode, answer} = samples.get(file), group = 'psm' + psm + '/' + mode;
  const hit = rc === '0' && text.replace(/[^A-Za-z0-9]/g, '') === answer;
  matches.set(group, (matches.get(group) ?? 0) + Number(hit));
}
assert.equal(calls.size, 2400);
let ok = true;
for (const psm of ['psm7', 'psm13']) {
  for (const mode of versions.keys()) {
    const result = configurations[psm][mode];
    assert.equal(result.n, 300);
    result.without_separators = matches.get(psm + '/' + mode);
    assert.ok(result.without_separators >= result.exact && result.without_separators <= 300);
    ok &&= result.tool_failures === 0;
    if (mode === 'clear') ok &&= result.exact >= 120;
    if (mode === 'contour' || mode === 'binary') ok &&= result.without_separators === 0;
  }
}
const summary = {renderer:'contour/r036.3', batch, generation, calls:calls.size, engine, configurations,
  tesseract_gate:ok ? 'PASS' : 'FAIL', human:'NOT_RUN', other_models:'NOT_RUN'};
const json = JSON.stringify(summary, null, 2);
fs.writeFileSync(root + '/r036-summary.json', json + '\n', {flag:'wx', mode:0o600});
console.log(json);
if (!ok) process.exitCode = 1;
JS
sha256sum "$root/data/public/manifest.json" "$root/ocr/calls.tsv" "$root/r036-summary.json"
