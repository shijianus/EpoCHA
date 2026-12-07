#!/usr/bin/env bash
set -euo pipefail
[[ $(uname -s) == Linux ]] || { echo 'BLOCKED: Linux required'; exit 3; }
umask 077
dataset=${1:?absolute dataset directory required}
out=${2:?new absolute output directory required}
image=${EPOCHA_OCR_IMAGE:-epocha-visual-ocr:r028}
[[ $dataset == /* && -d $dataset/public/samples && $out == /* && ! -e $out ]] || exit 1
if ! command -v docker >/dev/null; then echo 'BLOCKED: Docker unavailable; see OCR-PLAN.md'; exit 3; fi
if ! docker image inspect "$image" >/dev/null 2>&1; then
 printf 'BLOCKED: OCR image %s is absent. No image pulled, packages installed or samples recognized. See OCR-PLAN.md.\n' "$image"
 exit 3
fi
mkdir -m 700 "$out"
docker image inspect "$image" > "$out/image-inspect.json"
# Only public PNGs enter the recognizer. The private answer directory is never
# mounted. Limits are an evaluation budget, not measured resource consumption.
docker run --rm --pull never --network none --read-only --cap-drop ALL --security-opt no-new-privileges \
 --cpus 1 --memory 512m --pids-limit 64 --tmpfs /tmp:rw,noexec,nosuid,size=32m \
 --user "$(id -u):$(id -g)" \
 --mount "type=bind,src=$dataset/public/samples,dst=/samples,readonly" \
 --mount "type=bind,src=$out,dst=/output" "$image"
node "$(dirname -- "${BASH_SOURCE[0]}")/score.mjs" "$dataset" "$out"
