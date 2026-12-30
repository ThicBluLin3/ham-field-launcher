#!/bin/bash
# Runs the tests on the newest simulated iPhone and iPad, or the one named, and
# gets the pictures out.
set -uo pipefail
cd "$(dirname "$0")"
mkdir -p results
bad=0
[ $# -gt 0 ] || set -- iPhone iPad
for kind in "$@"; do
  id=$(xcrun simctl list devices available -j | python3 -c '
import json, sys
kind, found = sys.argv[1], []
for system, devices in json.load(sys.stdin)["devices"].items():
    if ".iOS-" in system:
        n = [int(x) for x in system.split(".iOS-")[1].split("-")]
        found += [(n, "Pro" in d["name"], d["name"], d["udid"]) for d in devices if d["name"].startswith(kind)]
print(max(found)[3])' "$kind") || exit 1
  echo "== $kind $id"
  xcodebuild test -project LetsPlayRadio.xcodeproj -scheme LetsPlayRadio -destination "id=$id" -derivedDataPath build -resultBundlePath "build/$kind.xcresult" -parallel-testing-enabled NO CODE_SIGNING_ALLOWED=NO 2>&1 | tee "results/$kind.log" | grep -E "error:|warning: .*swift|Test Case|\*\* TEST|XCTAssert" || true
  grep -q "\*\* TEST SUCCEEDED" "results/$kind.log" || bad=1
  xcrun xcresulttool export attachments --path "build/$kind.xcresult" --output-path "results/$kind" || true
done
exit $bad
