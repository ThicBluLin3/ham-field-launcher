#!/bin/sh
# Builds the Linux version: one installer file for Debian, Ubuntu and Mint.
# Usage: linux/build.sh [amd64|arm64]
# Result: dist/lets-play-radio_<version>_<kind>.deb
# It needs go, dpkg-deb and rsvg-convert (package librsvg2-bin).
set -e
cd "$(dirname "$0")/.."
arch=${1:-amd64}
v=$(cat linux/version) # Linux versions come out on their own days
v=${VERSION:-$v} # a test build can claim another
[ -n "$v" ] || { echo "no version in linux/version"; exit 1; }
root=dist/linux-$arch
rm -rf "$root"
umask 022
lib=$root/usr/lib/lets-play-radio
icons=$root/usr/share/icons/hicolor
mkdir -p "$root/DEBIAN" "$root/usr/bin" "$lib" "$root/usr/share/applications" "$root/usr/share/polkit-1/actions" "$root/usr/share/doc/lets-play-radio" "$icons/scalable/apps"
GOOS=linux GOARCH=$arch CGO_ENABLED=0 go build -tags app -trimpath -buildvcs=false -ldflags "-s -w -X main.version=$v" -o "$root/usr/bin/lets-play-radio" .
install -m 755 linux/admin "$lib/admin"
# The repaired flrig for Ubuntu 26.04 and Mint 27, when linux/flrig.sh made it.
if [ -f "dist/flrig_2.0.05-1build1+lpr1_$arch.deb" ]; then
  install -m 644 "dist/flrig_2.0.05-1build1+lpr1_$arch.deb" "$lib/flrig.deb"
else
  echo "without the repaired flrig for $arch"
fi
install -m 644 linux/window.py "$lib/window.py"
install -m 644 linux/com.letsplayradio.policy "$root/usr/share/polkit-1/actions/"
install -m 644 linux/lets-play-radio.desktop "$root/usr/share/applications/"
install -m 644 linux/copyright "$root/usr/share/doc/lets-play-radio/copyright"
install -m 644 web/icon.svg "$icons/scalable/apps/lets-play-radio.svg"
for s in 48 64 128 256; do
  mkdir -p "$icons/${s}x$s/apps"
  rsvg-convert -w $s -h $s web/icon.svg -o "$icons/${s}x$s/apps/lets-play-radio.png"
done
cat > "$root/DEBIAN/control" <<END
Package: lets-play-radio
Version: $v
Architecture: $arch
Maintainer: Let's Play Radio <noreply@letsplayradio.com>
Installed-Size: $(du -sk "$root/usr" | cut -f1)
Depends: python3, python3-gi, gir1.2-gtk-3.0, gir1.2-webkit2-4.1, pkexec | policykit-1, xdg-utils, zenity
Recommends: libglib2.0-bin, xdg-user-dirs
Section: hamradio
Priority: optional
Homepage: https://letsplayradio.com
Description: ham radio made easy: one window that starts ham radio programs
 Finds, installs and starts ham radio programs, and shows time, weather, band
 conditions and POTA spots. It has a getting started plan, a radio setup
 guide, contact and net logs, and ICS forms, and it keeps working offline.
END
dpkg-deb --root-owner-group -Zxz --build "$root" "dist/lets-play-radio_${v}_$arch.deb"
