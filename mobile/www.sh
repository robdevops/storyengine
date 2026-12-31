#!/bin/sh
# Makes build/www, the page both apps show and its files, for build.sh and ios.sh:
#   www.sh STORY LICENCES    STORY: a story's folder, or - for none. LICENCES: a file with the words on the code only that app holds
# (app.js is what the player has in the app; see README.md.)
set -eu
story=$1 more=$2
cd "$(dirname "$0")"
rm -rf build/www && mkdir -p build/www
cp app.js build/www/
page=build/player.html
if [ "$story" != - ] && [ -z "${ALL_GAMES:-}" ]; then
  node ../scripts/storyonly.js ../web/player.html "$story" > $page
else
  node ../scripts/strip.js ../web/player.html > $page
fi
{
  echo '<script type="text/plain" id="capacitorlicence">'
  echo 'Capacitor: Copyright 2017-present Drifty Co.; its plugins 2020-present Ionic. Licensed under the MIT License.'
  cat node_modules/@capacitor/core/LICENSE
  echo '</script><script type="text/plain" id="apachelicence">'
  cat "$more"
  echo 'Apache Cordova: Copyright 2015-present The Apache Software Foundation'
  echo 'Licensed under the Apache License, Version 2.0.'
  cat node_modules/xcode/LICENSE # (a tool of Capacitor's under the same licence, whole)
  echo '</script><script src="app.js"></script>'
} > build/licences.html
awk '$0 == "<script>" { while ((getline line < "build/licences.html") > 0) print line; close("build/licences.html") } { print }' $page > build/www/index.html
node ../scripts/applock.js build/www/index.html
[ "$story" = - ] || jar -c -M -f build/www/default.zip -C "$story" .
