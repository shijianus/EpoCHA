#!/usr/bin/env bash
set -euo pipefail
[[ $(uname -s) == Linux ]] || { echo 'BLOCKED: Linux required'; exit 3; }
r=${1:?absolute new evidence directory}
[[ $r == /* && ! -e $r ]] || exit 1
mkdir -p "$r"
for tool in go node chromium make; do command -v "$tool" >/dev/null || { echo "BLOCKED: missing $tool"; exit 3; }; done
[[ $(go version) == 'go version go1.27.3 linux/'* ]] || exit 3
export GOTOOLCHAIN=local GOPROXY=off
run(){ local name=$1 rc=0;shift;printf '%q ' "$@" >> "$r/commands.txt";printf '\n' >> "$r/commands.txt";"$@" > "$r/$name.txt" 2>&1 || rc=$?;printf '%s\t%s\n' "$name" "$rc" >> "$r/commands.tsv";printf '%s\n' "$rc" > "$r/$name.rc";if (( rc!=0 ));then cat "$r/$name.txt";echo "RESULT=FAIL SCRIPT_RC=1 CHECK=$name";exit 1;fi;echo "PASS $name rc=0";}
run format bash -c 'test -z "$(gofmt -l -- *.go)"'
run vet go vet ./...
run linux-policy node --test linux-policy.test.mjs
run shell bash -c 'for f in *.sh docs/*.sh experiments/visual-language/*.sh experiments/visual-language/ocr/*.sh;do bash -n "$f" || exit;done'
run javascript bash -c 'for f in web/*.js docs/*.mjs;do node --check "$f" || exit;done'
run scoring node --test docs/r030-score.test.mjs docs/r032-score.test.mjs
run visual-ui node --test r032-ui-contract.test.mjs
run unit env EPOCHA_R029_BROWSER_OUT="$r/browser-unit" go test -count=1 ./...
run race env EPOCHA_R029_BROWSER_OUT="$r/browser-race" CGO_ENABLED=1 go test -race -count=1 ./...
run build env CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$r/epocha-foundation" .
node - "$PWD" "$r" <<'JS'
const fs=require('fs'),path=require('path'),[root,out]=process.argv.slice(2),Replace={};
for(const [v,s]of [['r029_frozen_renderer_test.go','experiments/visual-language/renderer_test.go.txt'],['r029_equivalence_test.go','docs/r029-equivalence_test.go.txt'],['r029_frozen_guard_test.go','experiments/visual-language/check_test.go.txt']])Replace[path.join(root,v)]=path.join(root,s);
fs.writeFileSync(path.join(out,'equivalence-overlay.json'),JSON.stringify({Replace}));
JS
run historical-equivalence go test -v -count=1 -overlay "$r/equivalence-overlay.json" -run '^TestR029FrozenRendererEquivalence$|^TestVisualLab' .
go version > "$r/toolchain.txt";node --version >> "$r/toolchain.txt";chromium --version >> "$r/toolchain.txt"
uname -srm > "$r/host.txt";cat /etc/os-release >> "$r/host.txt";id >> "$r/host.txt"
sha256sum "$r/epocha-foundation" > "$r/binary.sha256"
echo 'RESULT=PASS SCRIPT_RC=0'
