#!/bin/sh
set -eu
umask 077
cp /TOOL_FINGERPRINT.txt /output/tool-fingerprint.txt
for file in /samples/*.png; do
 name=${file##*/}
 for psm in 7 13; do
  start=$(date +%s%N)
  set +e
  timeout 15 tesseract "$file" stdout -l eng --oem 1 --psm "$psm" -c tessedit_char_whitelist=ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789 > "/output/$name.psm$psm.txt" 2> "/output/$name.psm$psm.stderr"
  rc=$?
  set -e
  end=$(date +%s%N)
  printf '%s\t%s\t%s\t%s\n' "$name" "$psm" "$rc" "$((end-start))" >> /output/calls.tsv
  { printf '%s psm%s\n' "$name" "$psm"; times; } >> /output/cumulative-cpu-times.txt
 done
done
for metric in memory.peak memory.max cpu.stat; do
 if [ -r "/sys/fs/cgroup/$metric" ]; then cat "/sys/fs/cgroup/$metric" > "/output/cgroup-$metric.txt"; fi
done
