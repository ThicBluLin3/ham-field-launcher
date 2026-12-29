#!/bin/bash
# Installs the disk image on a throwaway Mac, with real ham programs beside it,
# and checks that the launcher starts, finds them and opens them.
set -euo pipefail
cd "$(dirname "$0")/.."
out=$PWD/dist/try; mkdir -p "$out"
data="$HOME/Library/Application Support/HamFieldLauncher"
mount() { hdiutil attach -nobrowse -readonly "$1" < <(yes) | grep -o '/Volumes/.*' | tail -1; }
trap 'cp "$data/launcher.log" "$out/" 2>/dev/null || true' EXIT

d=$(mount dist/LetsPlayRadio-*-mac.dmg)
cp -R "$d/Let's Play Radio.app" /Applications/
hdiutil detach -quiet "$d"

# A real flrig and fldigi from their maker, when SourceForge answers.
real=""
for p in flrig/flrig-2.1.00 fldigi/fldigi-4.2.13; do
  f=/tmp/$(basename $p).dmg
  if curl -fsSL -m 120 -o "$f" "https://downloads.sourceforge.net/project/fldigi/$p.dmg" && d=$(mount "$f"); then
    ls "$d"; cp -R "$d"/*.app /Applications/ && real="$real ${p%%/*}"
    hdiutil detach -quiet "$d" || true
  else echo "could not get $p"; fi
done

open "/Applications/Let's Play Radio.app"
for _ in $(seq 40); do [ -s "$data/running.txt" ] && break; sleep .5; done
url=$(cat "$data/running.txt"); base=${url%%/\?t=*}; token=${url##*=}
hello=$(curl -fsS "$base/hello?t=$token"); echo "$hello"
api() { curl -fsS -b "hfl=$token" -H "X-HFL: 1" "$@"; }
sleep 6
screencapture -x "$out/window.png" || echo "no picture of the screen"
echo "--- copies running"; pgrep -lx LetsPlayRadio
[ "$(pgrep -x LetsPlayRadio | wc -l | tr -d ' ')" = 1 ]

echo "--- a second click opens the same copy"
open "/Applications/Let's Play Radio.app"; sleep 4
pages() { ps -axww -o args= | grep -c -- "--type=renderer.*HamFieldLauncher/window" || true; }
echo "browser pages: $(pages)"; tail -5 "$data/launcher.log"
[ "$(cat "$data/running.txt")" = "$url" ]
[ "$(pgrep -x LetsPlayRadio | wc -l | tr -d ' ')" = 1 ]

echo "--- it survives its icon being taken away"
mv "/Applications/Let's Play Radio.app" /tmp/; sleep 3
curl -fsS -m 5 "$base/hello?t=$token"; echo
mv "/tmp/Let's Play Radio.app" /Applications/

echo "--- programs"
api "$base/api/programs" > "$out/programs.json"
for p in $real; do
  jq -e --arg p "$p" '.[] | select(.id==$p) | .found' "$out/programs.json"
  api -d "{\"id\":\"$p\"}" "$base/api/launch"; sleep 6
  api "$base/api/programs" | jq -e --arg p "$p" '.[] | select(.id==$p) | .running'
done
screencapture -x "$out/programs-open.png" || true
api -d '{}' "$base/api/updates/check" | tee "$out/updates.json" | jq -c '.items[]|{id,installed,latest,state,can}, .errors?' || true
api "$base/api/help" | jq -r . > "$out/report.txt"; head -20 "$out/report.txt"
api "$base/app.js" | grep -c "Everything on this Mac"

echo "--- it ends by itself"
pkill -f "HamFieldLauncher/window" || true
for _ in $(seq 60); do pgrep -x LetsPlayRadio >/dev/null || { echo ended; exit 0; }; sleep 5; done
echo "still running 5 minutes after its window closed"; exit 1
