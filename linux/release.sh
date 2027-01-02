#!/bin/sh
# Makes the files that people download for Linux, from the repaired flrig in
# dist/ (linux/flrig.sh) and this source. Raise linux/version first.
# Put the same version in docs/index.html too.
# Usage: linux/release.sh "What changed, in one sentence."
# Pushing to main publishes it.
set -e
cd "$(dirname "$0")/.."
[ -n "$1" ] || { echo 'usage: linux/release.sh "What changed."'; exit 1; }
[ -f dist/flrig_*+lpr1_amd64.deb ] || { echo "run linux/flrig.sh on Ubuntu 26.04 first"; exit 1; }
v=$(cat linux/version)
linux/build.sh amd64
cp "dist/lets-play-radio_${v}_amd64.deb" lets-play-radio_amd64.deb
NOTES="$1" V="$v" SUM="$(sha256sum lets-play-radio_amd64.deb | cut -d' ' -f1)" python3 - <<'PY'
import json, os
json.dump({"version": os.environ["V"], "file": "lets-play-radio_amd64.deb", "sha256": os.environ["SUM"], "notes": os.environ["NOTES"]}, open("latest-linux.json", "w"), indent=1)
PY
go vet . && go vet -tags app . && go test -count=1 . # also checks docs/index.html
echo "version $v is ready. Commit and push to main to publish it."
