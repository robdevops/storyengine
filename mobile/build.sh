#!/bin/sh
# Builds the Android app: the web player, and STORY_FOLDER as its default story (none: the example between-floors; -: no
# story, so that the app opens with the player's file picker). An app with a story of its own leaves out the player's
# parts for commercial games (scripts/storyonly.js), and the other skins if the story locks its own; ALL_GAMES=1 keeps them. With RELEASE=1 the build is left unsigned, for
# .github/workflows/nightly.yml to sign; else it is a test build, signed with this computer's own test key. Needs
# Node 22, a JDK 21 and ANDROID_HOME. APP_NAME and APP_ID are the app's name and id, if not those of Campfires. See README.md.
set -eu
story=${1:-}
[ -z "$story" ] || [ "$story" = - ] || story=$(cd "$story" && pwd)
id=${APP_ID:-org.robstevens.campfire} name=${APP_NAME:-Campfires}
printf '%s\n' "$id" | LC_ALL=C grep -qxE '[[:alpha:]]\w*(\.[[:alpha:]]\w*)+' || { echo "APP_ID $id is not of the form com.example.nightgarden" >&2; exit 1; }
cd "$(dirname "$0")"
[ -n "$story" ] || story=$(cd ../testdata/between-floors && pwd)

[ -d node_modules ] || npm install --no-package-lock
rm -rf build/www && mkdir -p build/www
cp app.js build/www/
licences=build/licences.html
{
  echo '<script type="text/plain" id="capacitorlicence">'
  echo 'Capacitor: Copyright 2017-present Drifty Co.; its plugins 2020-present Ionic. Licensed under the MIT License.'
  cat node_modules/@capacitor/core/LICENSE
  echo '</script><script type="text/plain" id="apachelicence">'
  echo 'AndroidX: Copyright The Android Open Source Project'
  echo 'Kotlin: Copyright 2010-present JetBrains s.r.o. and Kotlin Programming Language contributors'
  echo 'Apache Cordova: Copyright 2015-present The Apache Software Foundation'
  echo 'Licensed under the Apache License, Version 2.0.'
  cat node_modules/xcode/LICENSE # (a tool of Capacitor's under the same licence, whole)
  echo '</script><script src="app.js"></script>'
} > $licences
page=build/player.html
if [ "$story" != - ] && [ -z "${ALL_GAMES:-}" ]; then
  node ../scripts/storyonly.js ../web/player.html "$story" > $page
else
  node ../scripts/strip.js ../web/player.html > $page
fi
sed "/^<script>\$/e cat $licences" $page > build/www/index.html
# our own app goes by its name in the page too
[ "$id" != org.robstevens.campfire ] || sed -i "s/campfire engine/$(printf '%s' "$name" | sed 's/[&/\\]/\\&/g')/g" build/www/index.html
node ../scripts/applock.js build/www/index.html
[ "$story" = - ] || jar -c -M -f build/www/default.zip -C "$story" .

# the project is made anew, from Capacitor's template and the files in android/
rm -rf build/android && npx cap add android
app=build/android/app/src/main
rm -rf $app/java $app/res/drawable* $app/res/mipmap* $app/res/values/styles.xml $app/res/values/ic_launcher_background.xml $app/res/layout $app/res/xml/file_paths.xml
cp -r android/* $app/
# an app with an id of its own has nothing of ours in its code's name either
[ "$id" = org.robstevens.campfire ] || sed -i '/<!-- links:/,/<!-- links end -->/d' $app/AndroidManifest.xml
[ "$id" = org.robstevens.campfire ] || grep -rlF org.robstevens.campfire build/android/app/build.gradle $app | xargs sed -i 's/org\.robstevens\.campfire/ink.campfires.app/g'
sed -i "s/applicationId .*/applicationId \"$id\"/" build/android/app/build.gradle
NAME=$name node -e '
  const f = process.argv[1], name = process.env.NAME.replace(/[\\"\x27]/g, "\\$&").replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/^[@?]/, "\\$&");
  fs.writeFileSync(f, fs.readFileSync(f, "utf8").replace(/Campfires/g, () => name));
' $app/res/values/strings.xml
# the story's own icon.png, in its media folder or beside the story, in place of the campfire
for icon in "$story/media/icon.png" "$story/icon.png"; do
  [ -f "$icon" ] || continue
  mkdir -p $app/res/drawable-nodpi
  cp "$icon" $app/res/drawable-nodpi/icon.png
  # Android shows the middle two thirds of an icon's layer
  echo '<inset xmlns:android="http://schemas.android.com/apk/res/android" android:drawable="@drawable/icon" android:inset="16.67%" />' > $app/res/drawable/campfire.xml
  break
done
sed -i "s/versionCode 1\$/versionCode $(git rev-list --count HEAD)/" build/android/app/build.gradle
sed -i 's/minSdkVersion = .*/minSdkVersion = 26/' build/android/variables.gradle
[ -z "${KEEP_NAMES:-}" ] || echo android.enableResourceOptimizations=false >> build/android/gradle.properties # (for base.sh)
if [ -n "${RELEASE:-}" ]; then
  (cd build/android && ./gradlew -q assembleRelease)
  cp build/android/app/build/outputs/apk/release/app-release-unsigned.apk build/campfire-engine.apk
else
  (cd build/android && ./gradlew -q assembleDebug)
  cp build/android/app/build/outputs/apk/debug/app-debug.apk build/campfire-engine.apk
fi
echo "mobile/build/campfire-engine.apk"
