#!/bin/sh
# Builds the Mac version. It has to run on a Mac.
# Usage: mac/build.sh
# Result: dist/LetsPlayRadio-<version>-mac.dmg, for Apple silicon and Intel.
#
# Without SIGN_AS the program has no Apple signature, and macOS blocks it until
# the user allows it by hand. With an Apple Developer ID, set
#   SIGN_AS="Developer ID Application: Name (TEAMID)"
#   NOTARY_PROFILE=name   (saved before with: xcrun notarytool store-credentials)
set -e
cd "$(dirname "$0")/.."
v=$(sed -n 's/^var version = "\([0-9.]*\)".*/\1/p' main.go)
v=${VERSION:-$v} # a test build can claim another
[ -n "$v" ] || { echo "no version in main.go"; exit 1; }
out=dist/mac
app="$out/disk/Let's Play Radio.app"
rm -rf "$out"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
for a in arm64 amd64; do
  GOOS=darwin GOARCH=$a CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "-X main.version=$v" -o "$out/$a" .
done
lipo -create -output "$app/Contents/MacOS/launcher" "$out/arm64" "$out/amd64"
clang -arch arm64 -arch x86_64 -mmacosx-version-min=13.0 -O2 -Wall -Werror -fobjc-arc \
  -framework Cocoa -framework WebKit -framework CoreLocation \
  -o "$app/Contents/MacOS/LetsPlayRadio" mac/window.m
sed "s/VERSION/$v/" mac/Info.plist > "$app/Contents/Info.plist"
plutil -lint "$app/Contents/Info.plist"
cp mac/icon.icns "$app/Contents/Resources/icon.icns"
cp LICENSE "$app/Contents/Resources/LICENSE.txt"
if [ -n "$SIGN_AS" ]; then
  sign() { codesign --force --options runtime --timestamp --sign "$SIGN_AS" "$@"; }
else
  sign() { codesign --force --sign - "$@"; }
fi
sign --identifier com.letsplayradio.launcher.program "$app/Contents/MacOS/launcher"
sign --entitlements mac/window.entitlements "$app"
codesign --verify --strict --verbose=2 "$app"
cp mac/README.txt "$out/disk/Read me first.txt"
[ -n "$SIGN_AS" ] || cp mac/unsigned.txt "$out/disk/If macOS blocks it.txt"
ln -s /Applications "$out/disk/Applications"
dmg="dist/LetsPlayRadio-$v-mac.dmg"
rm -f "$dmg"
hdiutil create -quiet -volname "Let's Play Radio" -srcfolder "$out/disk" -format UDZO "$dmg"
if [ -n "$SIGN_AS" ]; then
  codesign --timestamp --sign "$SIGN_AS" "$dmg"
  xcrun notarytool submit "$dmg" --keychain-profile "$NOTARY_PROFILE" --wait
  xcrun stapler staple "$dmg"
else
  echo "This build is NOT signed by Apple's rules."
fi
echo "built $dmg"
