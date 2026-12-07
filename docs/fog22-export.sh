#!/usr/bin/env bash
set -euo pipefail
source "$(dirname -- "${BASH_SOURCE[0]}")/../require-linux.sh"
umask 077
source_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
output=${1:?Pass a new absolute directory for private offline evidence}
[[ "$output" == /* && ! -e "$output" ]] || { echo 'New absolute output directory required' >&2; exit 1; }
[[ "$(go version)" == 'go version go1.27.3 linux/'* ]] || { echo 'BLOCKED: approved Go 1.27.3 required' >&2; exit 3; }
export GOTOOLCHAIN=local GOPROXY=off
mkdir -m 700 "$output"
node - "$source_root" "$output" <<'JS'
const fs=require('fs'),[source,out]=process.argv.slice(2);
fs.writeFileSync(out+'/overlay.json',JSON.stringify({Replace:{[source+'/fog22_export_test.go']:source+'/docs/fog22_export_test.go.txt'}}));
JS
cd "$source_root"
EPOCHA_FOG22_EXPORT_DIR="$output/samples" go test -count=1 -overlay "$output/overlay.json" -run '^TestExportFog22$' -v .
printf 'PUBLIC_SAMPLES=%s\nPRIVATE_EVIDENCE=%s\n' "$output/samples/public" "$output/samples/private"
