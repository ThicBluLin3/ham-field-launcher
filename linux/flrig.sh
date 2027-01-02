#!/bin/bash
# Builds a working flrig for Ubuntu 26.04 and Linux Mint 27. Run it as root on a
# throwaway Ubuntu 26.04. Ubuntu's own build (2.0.05-1build1) crashes before its
# window opens: it is built with link-time optimization, which changes the order
# flrig's parts are set up in, and one then reads another that is still empty.
# This is Ubuntu's own source, unchanged, built without that option. The version
# sorts below Ubuntu's next one, so a repaired flrig from Ubuntu replaces it.
set -euo pipefail
out=${1:-dist}; mkdir -p "$out"; out=$(realpath "$out")
export DEBIAN_FRONTEND=noninteractive DEB_BUILD_MAINT_OPTIONS=optimize=-lto
. /etc/os-release
[ "$VERSION_CODENAME" = resolute ] || { echo "this needs Ubuntu 26.04"; exit 1; }
printf 'Types: deb-src\nURIs: http://archive.ubuntu.com/ubuntu\nSuites: resolute\nComponents: universe\nSigned-By: /usr/share/keyrings/ubuntu-archive-keyring.gpg\n' > /etc/apt/sources.list.d/flrig-src.sources
apt-get update -q
apt-get install -y -q dpkg-dev
apt-get build-dep -y -q flrig=2.0.05-1build1
W=$(mktemp -d); chmod 755 "$W"; cd "$W"
apt-get source -q flrig=2.0.05-1build1
cd flrig-2.0.05
{
  printf "flrig (2.0.05-1build1+lpr1) resolute; urgency=medium\n\n  * Built for Let's Play Radio without link-time optimization, which made\n    flrig crash at the start. The source is otherwise unchanged.\n\n -- Let's Play Radio <noreply@letsplayradio.com>  Sat, 02 Jan 2027 09:00:00 +0000\n\n"
  cat debian/changelog
} > changelog.new && mv changelog.new debian/changelog
DEB_BUILD_OPTIONS="parallel=$(nproc) noautodbgsym" dpkg-buildpackage -b -uc -us
cp ../flrig_*.deb "$out/"
