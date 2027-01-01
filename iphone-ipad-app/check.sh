#!/bin/bash
# Runs every check, and writes what passed and what failed to results/summary.txt.
cd "$(dirname "$0")" || exit 1
mkdir -p results
say() { echo "$*" | tee -a results/summary.txt; }
: > results/summary.txt
say "$(xcodebuild -version | tr '\n' ' ')"
say "$(xcrun simctl list devices available | grep -E "^--|iPhone|iPad" | head -40)"
say "List of parks: $(curl -sS --max-time 60 -o /dev/null -w '%{size_download} bytes compressed, %{http_code}' --compressed https://pota.app/all_parks_ext.csv 2>&1)"

if xcodebuild build -project LetsPlayRadio.xcodeproj -scheme LetsPlayRadio -configuration Release -destination 'generic/platform=iOS' -derivedDataPath build CODE_SIGNING_ALLOWED=NO > results/release.log 2>&1; then
  say "PASSED: release build"
else
  say "FAILED: release build"
  grep -E "error:" results/release.log | sort -u | head -40 | tee -a results/summary.txt
fi

if ./try.sh; then say "PASSED: tests"; else say "FAILED: tests"; fi
for d in iPhone iPad; do
  grep -hE "error:|Test Case .*(passed|failed)" "results/$d.log" 2>/dev/null | sort -u | head -40 | sed "s/^/$d: /" >> results/summary.txt
done
cat results/summary.txt
exit 0
