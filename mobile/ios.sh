#!/bin/sh
# Makes the iPhone and iPad app's Xcode project, mobile/build/ios/App/App.xcodeproj: the web player, and STORY_FOLDER as
# its default story, both as in build.sh, which says what STORY_FOLDER, APP_NAME, APP_ID and ALL_GAMES do. Needs a Mac
# with Xcode, Node 22 and a JDK (for its jar). To build for an iPhone, open the project and choose your team. See README.md.
set -eu
story=${1:-}
[ -z "$story" ] || [ "$story" = - ] || story=$(cd "$story" && pwd)
id=${APP_ID:-org.robstevens.campfire}
export NAME="${APP_NAME:-Campfires}"
printf '%s\n' "$id" | LC_ALL=C grep -qxE '[[:alpha:]][[:alnum:]-]*(\.[[:alpha:]][[:alnum:]-]*)+' || { echo "APP_ID $id is not of the form com.example.nightgarden" >&2; exit 1; }
cd "$(dirname "$0")"
[ -n "$story" ] || story=$(cd ../testdata/between-floors && pwd)

[ -d node_modules/@capacitor/ios ] || npm install --no-package-lock
mkdir -p build
: > build/none
./www.sh "$story" build/none

# the project is made anew, from Capacitor's template and the files in ios/
rm -rf build/ios && npx cap add ios
app=build/ios/App/App
cp ios/*.swift $app/
cp ios/LaunchScreen.storyboard $app/Base.lproj/
node -e '
  const [plist, project, id, build] = process.argv.slice(1);
  const put = (f, ...pairs) => fs.writeFileSync(f, pairs.reduce((t, [a, b]) => { if (!a.test(t)) throw new Error(f + " has no " + a); return t.replace(a, () => b); }, fs.readFileSync(f, "utf8")));
  const name = process.env.NAME.replace(/&/g, "&amp;").replace(/</g, "&lt;");
  // (The window is SceneDelegate.swift\x27s, not a storyboard\x27s. The key at the end: the app has no encryption of its own, which the App Store asks at each upload)
  put(plist, [/\s*<key>UISceneStoryboardFile<\/key>\s*<string>.*<\/string>/, ""], [/(?<=<key>CFBundleDisplayName<\/key>\s*)<string>.*<\/string>/, `<string>${name}</string>`], [/<\/dict>\s*<\/plist>\s*$/, "\t<key>ITSAppUsesNonExemptEncryption</key>\n\t<false/>\n</dict>\n</plist>\n"]);
  put(project, [/PRODUCT_BUNDLE_IDENTIFIER = .*;/g, `PRODUCT_BUNDLE_IDENTIFIER = "${id}";`], [/CURRENT_PROJECT_VERSION = .*;/g, `CURRENT_PROJECT_VERSION = ${build};`]);
' $app/Info.plist build/ios/App/App.xcodeproj/project.pbxproj "$id" "$(git rev-list --count HEAD)"
# the story's own icon.png, in its media folder or beside the story, in place of the campfire
icon=ios/icon.png
for own in "$story/media/icon.png" "$story/icon.png"; do
  if [ -f "$own" ]; then icon=$own; break; fi
done
# an icon for iOS is 1024 by 1024 pixels, and nothing in it is see-through: by way of a JPEG, which has no such thing
sips -s format jpeg -s formatOptions 100 -z 1024 1024 "$icon" --out build/icon.jpg > /dev/null
sips -s format png build/icon.jpg --out "$app/Assets.xcassets/AppIcon.appiconset/AppIcon-512@2x.png" > /dev/null
rm $app/Assets.xcassets/Splash.imageset/*.png
sips -z 576 576 "$icon" --out $app/Assets.xcassets/Splash.imageset/splash.png > /dev/null
echo '{"images":[{"idiom":"universal","filename":"splash.png","scale":"3x"}],"info":{"version":1,"author":"xcode"}}' > $app/Assets.xcassets/Splash.imageset/Contents.json
echo "mobile/build/ios/App/App.xcodeproj"
