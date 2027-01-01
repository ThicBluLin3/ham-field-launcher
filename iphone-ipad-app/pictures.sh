#!/bin/bash
# Takes the pictures for the store page, in the sizes Apple asks for: an iPhone
# Pro and a 13-inch iPad. They go in store/iPhone and store/iPad.
set -uo pipefail
cd "$(dirname "$0")"
rm -rf store && mkdir -p store
bad=0
for kind in "iPhone \d+ Pro" "iPad Pro 13-inch.*"; do
  id=$(xcrun simctl list devices available -j | python3 -c '
import json, re, sys
found = []
for system, devices in json.load(sys.stdin)["devices"].items():
    m = re.search(r"[.]iOS-(\d+)-(\d+)$", system)
    if m:
        found += [(int(m[1]), int(m[2]), d["name"], d["udid"]) for d in devices if re.fullmatch(sys.argv[1], d["name"])]
print(max(found)[-1])' "$kind") || { echo "No simulator for $kind"; bad=1; continue; }
  name=${kind%% *}
  xcrun simctl bootstatus "$id" -b | tail -1
  xcrun simctl status_bar "$id" override --time 9:41 --batteryState charged --batteryLevel 100 --wifiBars 3 --cellularBars 4
  xcodebuild test -project LetsPlayRadio.xcodeproj -scheme LetsPlayRadio -destination "id=$id" -derivedDataPath build -resultBundlePath "build/store-$name.xcresult" -parallel-testing-enabled NO -only-testing:UITests/StorePictures CODE_SIGNING_ALLOWED=NO > "store/$name.log" 2>&1 || bad=1
  grep -E "error:|Test Case" "store/$name.log"
  xcrun xcresulttool export attachments --path "build/store-$name.xcresult" --output-path "store/$name"
  # Apple doesn't take pictures with transparency, and the names should say what they show.
  python3 - "store/$name" <<'P'
import json, os, sys
d = sys.argv[1]
for t in json.load(open(f"{d}/manifest.json")):
    for a in t["attachments"]:
        if a["exportedFileName"].endswith(".png"):
            os.rename(f"{d}/{a['exportedFileName']}", f"{d}/{a['suggestedHumanReadableName'].split('_')[0]}.png")
P
  sips -g pixelWidth -g pixelHeight -g hasAlpha store/"$name"/*.png
  xcrun simctl shutdown "$id" || true
done
exit $bad
