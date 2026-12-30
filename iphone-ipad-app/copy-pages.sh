#!/bin/sh
# Puts the phone pages from docs inside the app. Xcode runs this at each build,
# so the app and letsplayradio.com/forms come from the same files.
set -eu
docs="$SRCROOT/../docs"
to="$TARGET_BUILD_DIR/$UNLOCALIZED_RESOURCES_FOLDER_PATH/pages"
rm -rf "$to"
mkdir -p "$to/forms" "$to/fonts"
cp "$docs"/forms/*.js "$docs"/forms/*.css "$docs"/forms/index.html "$docs"/forms/*.png "$to/forms/"
rm "$to/forms/sw.js" # keeps the web page working offline; the app has the files
cp "$docs"/fonts/* "$to/fonts/"
cp "$docs/icon.svg" "$to/"
