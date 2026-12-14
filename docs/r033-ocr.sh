#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ $(uname -s) == Linux ]] || { printf 'BLOCKED: Linux required\n'; exit 3; }
export GOTOOLCHAIN=local GOPROXY=off
[[ $(go version) == 'go version go1.27.3 linux/'* ]] || exit 3
root=${1:?new absolute evaluation directory required}
[[ $root == /* && ! -e $root ]]
mkdir "$root"
node - "$root/export.json" <<'JS'
const fs = require('node:fs'), path = require('node:path'), Replace = {};
for (const id of ['r032', 'r033']) {
  Replace[path.resolve(id + '_export_test.go')] = path.resolve('docs/' + id + '-export_test.go.txt');
}
fs.writeFileSync(process.argv[2], JSON.stringify({Replace}), {flag:'wx'});
JS
EPOCHA_R033_EXPORT="$root/data" go test -count=1 -overlay "$root/export.json" -run '^TestR033Export$' -v .
test -s "$root/data/public/manifest.json"
bash experiments/visual-language/ocr/run.sh "$root/data" "$root/ocr"
node - "$root" <<'JS'
const fs = require('node:fs'), assert = require('node:assert/strict');
const read = name => fs.readFileSync(process.argv[2] + '/' + name, 'utf8');
const manifest = JSON.parse(read('data/public/manifest.json'));
const calls = new Set(read('ocr/calls.tsv').trim().split('\n').map(line => line.split('\t').slice(0, 2).join('/')));
assert.equal(manifest.length, 1500);
assert.equal(calls.size, 3000);
for (const row of manifest) for (const psm of [7, 13]) {
  const file = row.image.split('/').at(-1);
  assert.ok(calls.delete(file + '/' + psm));
  read('ocr/' + file + '.psm' + psm + '.txt');
}
const {configurations} = JSON.parse(read('ocr/ocr-summary.json'));
for (const psm of ['psm7', 'psm13']) {
  for (const mode of ['adaptive-negative', 'relief', 'clear']) {
    const result = configurations[psm][mode];
    assert.equal(result.n, 500);
    assert.equal(result.tool_failures, 0);
  }
  assert.ok(configurations[psm].clear.exact > 0, 'no readable control');
}
JS
sha256sum "$root/data/public/manifest.json" "$root/ocr/ocr-summary.json"
