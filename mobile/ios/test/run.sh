#!/bin/bash
# run.sh TEST NAME runs one of AppTests.swift in the simulator of the phone $PHONE, with its result in $RUNNER_TEMP/NAME.xcresult.
# GitHub's Macs are slow at times and miss a screenshot or a tap, so a test that failed has a second go on a phone wiped clean:
# one that fails twice has failed. What the first go said is printed.
set -euo pipefail
test=$1 out=$RUNNER_TEMP/$2
go() {
  xcodebuild test -project mobile/build/ios/App/App.xcodeproj -scheme AppTests -only-testing:AppTests/AppTests/"$test" \
    -destination "platform=iOS Simulator,name=$PHONE" -derivedDataPath "$out.build" -resultBundlePath "$out.xcresult" -quiet
}
go && exit
echo "$test failed; once more on a clean phone"
xcrun xcresulttool get test-results summary --path "$out.xcresult" | cut -c1-6000 || true
rm -rf "$out.xcresult"
xcrun simctl shutdown all || true
xcrun simctl erase "$PHONE"
go
