#!/usr/bin/env bash
if [[ "$(uname -s)" != Linux ]]; then
  echo 'BLOCKED: Linux required; Windows tests, builds and deployment previews are prohibited.' >&2
  exit 3
fi
