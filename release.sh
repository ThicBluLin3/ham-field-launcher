#!/bin/sh
# Builds the Windows program and the files the launcher updates itself from.
# Usage: ./release.sh "What changed, in one sentence."
# Raise the version in main.go and winres/winres.json first. Pushing to main
# publishes it: running launchers pick it up within about four hours.
#
# To publish a signed program, run it once, sign a copy of
# dist/HamFieldLauncher.exe on Windows, then run it again with the copy named:
#   SIGNED=path/to/signed.exe ./release.sh "What changed, in one sentence."
# It stops unless the copy is this same program with only a signature added.
set -e
cd "$(dirname "$0")"
v=$(sed -n 's/^var version = "\([0-9.]*\)".*/\1/p' main.go)
[ -n "$1" ] && [ -n "$v" ] || { echo 'usage: ./release.sh "What changed."'; exit 1; }
grep -q "\"ProductVersion\":\"$v\"" winres/winres.json || { echo "winres.json is not at $v"; exit 1; }
go vet . && go test .
go run github.com/tc-hib/go-winres@v0.3.3 make --arch 386
mkdir -p dist
# Symbols stay in: stripped 32-bit Go programs are known to set off false virus
# alarms. Without the commit stamp, anyone can rebuild the same bytes.
GOOS=windows GOARCH=386 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "-H windowsgui" -o dist/HamFieldLauncher.exe .
if [ -n "$SIGNED" ]; then
  python3 samecode.py dist/HamFieldLauncher.exe "$SIGNED"
  cp "$SIGNED" dist/HamFieldLauncher.exe
fi
gzip -9nc dist/HamFieldLauncher.exe > HamFieldLauncher.exe.gz
sum=$(sha256sum dist/HamFieldLauncher.exe | cut -d' ' -f1)
NOTES="$1" V="$v" SUM="$sum" python3 - <<'PY'
import json, os, zipfile
json.dump({"version": os.environ["V"], "file": "HamFieldLauncher.exe.gz", "sha256": os.environ["SUM"], "notes": os.environ["NOTES"]}, open("latest.json", "w"), indent=1)
with zipfile.ZipFile("HamFieldLauncher.zip", "w", zipfile.ZIP_DEFLATED) as z:
    z.write("dist/HamFieldLauncher.exe", "HamFieldLauncher/HamFieldLauncher.exe")
    z.write("README.txt", "HamFieldLauncher/README.txt")
    z.write("LICENSE", "HamFieldLauncher/LICENSE.txt")
PY
[ -n "$SIGNED" ] || echo "This build is NOT signed."
echo "version $v is built. Commit and push to main to publish it."
