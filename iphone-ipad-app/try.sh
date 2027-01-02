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
import json, re, sys
kind, found = sys.argv[1], []
for system, devices in json.load(sys.stdin)["devices"].items():
    m = re.search(r"[.]iOS-(\d+)-(\d+)(.*)$", system) # some are made for one device only
    if m:
        found += [(not m[3], int(m[1]), int(m[2]), "Pro" in d["name"], d["name"], d["udid"]) for d in devices if d["name"].startswith(kind)]
print(max(found)[-1])' "$kind") || exit 1
  echo "== $kind $id"
  # A simulated device can take over five minutes to start the first time, and
  # tests that begin before that fail for no fault of the app.
  xcrun simctl bootstatus "$id" -b | tail -1
  xcodebuild test -project LetsPlayRadio.xcodeproj -scheme LetsPlayRadio -destination "id=$id" -derivedDataPath build -resultBundlePath "build/$kind.xcresult" -parallel-testing-enabled NO -skip-testing:UITests/StorePictures CODE_SIGNING_ALLOWED=NO 2>&1 | tee "results/$kind.log" | grep -E "error:|warning: .*swift|Test Case|\*\* TEST|XCTAssert" || true
  grep -q "\*\* TEST SUCCEEDED" "results/$kind.log" || bad=1
  xcrun xcresulttool export attachments --path "build/$kind.xcresult" --output-path "results/$kind" || true
  xcrun simctl shutdown "$id" || true # two at once are too much for a small Mac
done
exit $bad
