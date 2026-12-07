#!/usr/bin/env bash
set -euo pipefail
[[ $(uname -s) == Linux ]] || { echo 'BLOCKED: Linux required'; exit 3; }
umask 077
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd -P)
out=${1:?new absolute evidence directory required}
[[ $out == /* && ! -e $out ]] || { echo 'new absolute evidence directory required'; exit 1; }
export GOTOOLCHAIN=local GOPROXY=off
[[ $(go version) == 'go version go1.27.3 linux/'* ]] || { echo 'BLOCKED: Go 1.27.3 required'; exit 3; }
mkdir -m 700 "$out"
node - "$root" "$out" <<'JS'
const fs=require('fs'),[root,out]=process.argv.slice(2),Replace={};
for(const name of ['renderer','check','export']) Replace[root+'/lab_'+name+'_test.go']=root+'/experiments/visual-language/'+name+'_test.go.txt';
fs.writeFileSync(out+'/overlay.json',JSON.stringify({Replace}));
JS
cd "$root"
go test -count=1 -overlay "$out/overlay.json" -run '^TestVisualLab(Structures|GuardRejectsDamage)$' .
EPOCHA_VISUAL_LAB_OUT="$out/dataset" go test -count=1 -overlay "$out/overlay.json" -run '^TestVisualLabExport$' -v .
node experiments/visual-language/prepare-blind.mjs "$out/dataset"
cp experiments/visual-language/gallery/* "$out/dataset/public/"
