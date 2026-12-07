#!/usr/bin/env bash
set -euo pipefail
[[ $(uname -s) == Linux ]] || { echo 'BLOCKED: Linux required'; exit 3; }
for tool in go node chromium; do command -v "$tool" >/dev/null || { echo "BLOCKED: missing $tool"; exit 3; }; done
[[ $(go version) == 'go version go1.27.3 linux/'* ]] || { echo 'BLOCKED: Go 1.27.3 required'; exit 3; }
root=$(cd "$(dirname "$0")/.." && pwd)
out=${1:?absolute new evidence directory required}
[[ $out == /* && ! -e $out ]] || { echo 'new absolute output path required'; exit 1; }
mkdir -p "$out"
cd "$root"
export GOTOOLCHAIN=local GOPROXY=off
run() {
 local name=$1 rc=0; shift
 printf '%q ' "$@" >> "$out/commands.txt"; printf '\n' >> "$out/commands.txt"
 "$@" > "$out/$name.txt" 2>&1 || rc=$?
 printf '%s\t%s\n' "$name" "$rc" >> "$out/commands.tsv"
 printf '%s\n' "$rc" > "$out/$name.rc"
 if (( rc != 0 )); then cat "$out/$name.txt"; echo "RESULT=FAIL SCRIPT_RC=1 CHECK=$name"; exit 1; fi
 echo "PASS $name rc=0"
}
run format bash -c 'test -z "$(gofmt -l -- *.go)"'
run vet go vet ./...
run linux-policy node --test linux-policy.test.mjs
run shell bash -n docs/r029-check.sh docs/r029-publish.sh
run unit env EPOCHA_R029_BROWSER_OUT="$out/browser-unit" go test -count=1 ./...
run race env EPOCHA_R029_BROWSER_OUT="$out/browser-race" CGO_ENABLED=1 go test -race -count=1 ./...
run javascript bash -c 'for file in web/*.js docs/r029-*.mjs; do node --check "$file" || exit; done'
run build env CGO_ENABLED=0 go build -trimpath -ldflags=-s\ -w -o "$out/epocha-foundation" .
node - "$root" "$out" <<'JS'
const fs=require('node:fs'),path=require('node:path'),[root,out]=process.argv.slice(2);
const Replace={};
for(const [virtual,source] of [['r029_frozen_renderer_test.go','experiments/visual-language/renderer_test.go.txt'],['r029_equivalence_test.go','docs/r029-equivalence_test.go.txt'],['r029_frozen_guard_test.go','experiments/visual-language/check_test.go.txt']])Replace[path.join(root,virtual)]=path.join(root,source);
fs.writeFileSync(path.join(out,'equivalence-overlay.json'),JSON.stringify({Replace}));
JS
run equivalence go test -v -count=1 -overlay "$out/equivalence-overlay.json" -run '^TestR029FrozenRendererEquivalence$|^TestVisualLab' .
sha256sum "$out/epocha-foundation" > "$out/binary.sha256"
go version > "$out/toolchain.txt"
node --version >> "$out/toolchain.txt"
chromium --version >> "$out/toolchain.txt"
uname -srm > "$out/host.txt"
cat /etc/os-release >> "$out/host.txt"
id >> "$out/host.txt"
echo 'RESULT=PASS SCRIPT_RC=0'
