# Adds the test target to the project that ios.sh made: ruby add.rb PROJECT.xcodeproj AppTests.swift
# (xcodeproj is a gem that comes with CocoaPods, which GitHub's Macs have.)
require "xcodeproj"
project = Xcodeproj::Project.open(ARGV[0])
app = project.targets.first
tests = project.new_target(:ui_test_bundle, "AppTests", :ios, "15.0")
tests.add_file_references([project.main_group.new_file(File.expand_path(ARGV[1]))])
tests.add_dependency(app)
tests.build_configurations.each do |c|
  c.build_settings.merge!("PRODUCT_NAME" => "$(TARGET_NAME)", "TEST_TARGET_NAME" => app.name, "PRODUCT_BUNDLE_IDENTIFIER" => "ink.campfires.tests", "GENERATE_INFOPLIST_FILE" => "YES", "SWIFT_VERSION" => "5.0", "CODE_SIGNING_ALLOWED" => "NO")
end
project.save
scheme = Xcodeproj::XCScheme.new
scheme.configure_with_targets(app, tests)
scheme.save_as(ARGV[0], "AppTests")
