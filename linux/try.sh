#!/bin/bash
# Tries the installed package the way a user would, on a throwaway Ubuntu with
# the ham programs and no screen. Run it as root, after installing the package.
# A stand-in answers for the password window, which needs a real desktop.
set -euo pipefail
out=${1:-dist/try-linux}; mkdir -p "$out"; out=$(realpath "$out")
id ham >/dev/null 2>&1 || useradd -m ham
W=/tmp/try-linux; mkdir -p $W/bin $W/run; chmod 755 $W $W/bin; chown ham $W/run; chmod 700 $W/run
printf '#!/bin/sh\nexec sudo -n PKEXEC_UID=$(id -u) "$@"\n' > $W/bin/pkexec; chmod 755 $W/bin/pkexec
echo 'ham ALL=(root) NOPASSWD:SETENV: /usr/lib/lets-play-radio/admin' > /etc/sudoers.d/ham
printf 'export DISPLAY=:77 HOME=/home/ham PATH=%s/bin:/usr/bin:/bin XDG_RUNTIME_DIR=%s/run\nopenbox & sleep 1\nlets-play-radio >%s/run/out.txt 2>&1 &\nwait\n' $W $W $W > $W/session.sh
chmod 644 $W/session.sh
export DISPLAY=:77
Xvfb :77 -screen 0 1400x900x24 >/dev/null 2>&1 & x=$!
data=/home/ham/.config/HamFieldLauncher
rm -f $data/running.txt # an earlier try can leave one
trap 'pkill -u ham || true; kill $x; cp $data/launcher.log "$out/" || true; rm -f /etc/sudoers.d/ham' EXIT
sleep 1
(cd /home/ham && sudo -u ham -H dbus-run-session bash $W/session.sh >/dev/null 2>&1) &
for _ in $(seq 60); do [ -s $data/running.txt ] && break; sleep .25; done
url=$(cat $data/running.txt); base=${url%%/\?t=*}; token=${url##*=}
api() { curl -fsS -b "hfl=$token" -H "X-HFL: 1" "$@"; }
prog() { api "$base/api/programs" | jq -r --arg p "$1" ".[] | select(.id==\$p) | .$2"; }
pic() { import -window root "$out/$1.png"; }
windows() { xwininfo -root -tree | grep -c '"lets-play-radio" "lets-play-radio"' || true; }
ok() { echo "ok: $1"; }
sleep 4; pic window
[ "$(windows)" = 1 ]; ok "its own window is open"

sudo -u ham -H env DISPLAY=:77 timeout 5 lets-play-radio; sleep 1
[ "$(windows)" = 1 ]; [ "$(pgrep -xc lets-play-radio)" = 1 ]; ok "a second start shows the same window"

[ "$(api "$base/api/ports")" = '"ask"' ]
[ "$(api -d '{}' "$base/api/ports")" = '"restart"' ]
id -nG ham | grep -qw dialout; ok "USB ports can be allowed"

[ "$(prog flwrap found)" = false ]
api -d '{"id":"flwrap"}' "$base/api/programs/install" >/dev/null
[ "$(prog flwrap found)" = true ]; ok "a program can be installed"

# Ubuntu 26.04's flrig crashes, so there the launcher must offer its repair.
if [ "$(dpkg-query -W -f '${Version}' flrig)" = 2.0.05-1build1 ]; then
  api -d '{"id":"flrig"}' "$base/api/launch" | grep -q 'Updates page'; ok "a crashing flrig is explained"
  api -d '{}' "$base/api/updates/check" >/dev/null
  api -d '{"id":"flrig"}' "$base/api/updates/install" >/dev/null
  [ "$(dpkg-query -W -f '${Version}' flrig)" = 2.0.05-1build1+lpr1 ]; ok "flrig is repaired"
fi

for p in flrig fldigi flmsg flamp tqsl js8call chirp gpredict; do
  [ "$(prog $p found)" = true ] || { echo "$p was not found"; exit 1; }
done; ok "the installed programs are found"
api -d '{"callsign":"W1AW"}' "$base/api/settings" >/dev/null
api -d '{"kit":"RACES"}' "$base/api/launch"; echo; sleep 3; pic kit
for p in flrig fldigi flmsg flamp pat; do
  [ "$(prog $p running)" = true ] || { echo "$p is not running"; exit 1; }
done; ok "the RACES kit starts"

api -d '{}' "$base/api/updates/check" | jq -r '.items[] | [.id,.installed,.latest,.state,.can] | @tsv'
api "$base/api/help" | jq -r . | head -30
xdotool search --class lets-play-radio windowclose >/dev/null 2>&1 || true
for _ in $(seq 20); do pgrep -x lets-play-radio >/dev/null || break; sleep .5; done
! pgrep -x lets-play-radio; ok "it ends with its window"
pgrep -x flrig >/dev/null; ok "the programs it started stay open"
