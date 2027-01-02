#!/bin/sh
# Builds the app that the app builder on campfires.ink (site/app.html) makes authors' apps from: mobile/base.apk, and
# mobile/base.aab, the same as an app bundle for Google Play. Both unsigned,
# with a name, id, icon and story that site/apk.js finds and puts the author's in place of. Needs what build.sh needs.
set -eu
cd "$(dirname "$0")"
story=$(mktemp -d)
trap 'rm -rf "$story"' EXIT
cp ../starter/*.twee "$story/"
cp ../web/og.png "$story/icon.png"
# (its files keep their names, so that the icon is always at the same place)
RELEASE=1 KEEP_NAMES=1 KEEP_INK=1 APP_NAME="campfire story name" APP_ID=ink.campfires.story ./build.sh "$story"
mv build/campfire-engine.apk base.apk
(cd build/android && ./gradlew -q bundleRelease)
mv build/android/app/build/outputs/bundle/release/app-release.aab base.aab
unzip -l base.apk | grep -q ' res/drawable-nodpi-v4/icon.png$' || { echo "base.sh: the icon isn't where site/apk.js looks for it" >&2; exit 1; }
unzip -l base.aab | grep -q ' base/res/drawable-nodpi-v4/icon.png$' || { echo "base.sh: the bundle's icon isn't where site/apk.js looks for it" >&2; exit 1; }
echo "mobile/base.apk mobile/base.aab"
