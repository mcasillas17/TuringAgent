import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

void main() {
  test('macOS builds can connect to the backend', () {
    for (final path in [
      'macos/Runner/DebugProfile.entitlements',
      'macos/Runner/Release.entitlements',
    ]) {
      final entitlements = File(path).readAsStringSync();
      expect(
        entitlements,
        matches(
          RegExp(
            r'<key>com\.apple\.security\.network\.client</key>\s*<true\s*/>',
          ),
        ),
        reason: '$path must allow outbound backend connections',
      );
    }
  });

  test('macOS bundle identifiers and copyright use dev.turingagent.app', () {
    final appInfo = File(
      'macos/Runner/Configs/AppInfo.xcconfig',
    ).readAsStringSync();
    expect(
      appInfo,
      contains('PRODUCT_BUNDLE_IDENTIFIER = dev.turingagent.app'),
    );
    expect(appInfo, contains('TuringAgent'));
    expect(appInfo, isNot(contains('com.example')));

    final project = File(
      'macos/Runner.xcodeproj/project.pbxproj',
    ).readAsStringSync();
    expect(
      RegExp(
        r'PRODUCT_BUNDLE_IDENTIFIER = dev\.turingagent\.app\.RunnerTests;',
      ).allMatches(project),
      hasLength(3),
      reason: 'Debug, Release, and Profile RunnerTests must use the app bundle ID',
    );
    expect(project, isNot(contains('com.example')));

    final releaseEntitlements = File(
      'macos/Runner/Release.entitlements',
    ).readAsStringSync();
    expect(
      releaseEntitlements,
      contains(r'<string>$(AppIdentifierPrefix)dev.turingagent.app</string>'),
    );
    expect(releaseEntitlements, isNot(contains('com.example')));
  });
}
