import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/logic/theme_logic.dart';

void main() {
  group('Android production packaging', () {
    test(
      'main AndroidManifest grants INTERNET, binds networkSecurityConfig, and disables backup',
      () {
        final manifest = File(
          'android/app/src/main/AndroidManifest.xml',
        ).readAsStringSync();

        expect(
          manifest,
          matches(
            RegExp(
              r'<uses-permission\s+android:name="android\.permission\.INTERNET"\s*/?>',
            ),
          ),
          reason: 'release Android builds require android.permission.INTERNET',
        );
        expect(
          manifest,
          matches(
            RegExp(
              r'<uses-permission\s+android:name="android\.permission\.RECORD_AUDIO"\s*/?>',
            ),
          ),
          reason: 'live push-to-talk capture requires android.permission.RECORD_AUDIO',
        );
        expect(
          manifest,
          contains('android:networkSecurityConfig="@xml/network_security_config"'),
          reason: 'Android must enforce TLS-by-default network security config',
        );
        expect(
          manifest,
          contains('android:allowBackup="false"'),
          reason: 'paired credentials must not be included in Android backups',
        );
      },
    );

    test(
      'network_security_config disallows cleartext by default and permits only loopback dev hosts',
      () {
        final config = File(
          'android/app/src/main/res/xml/network_security_config.xml',
        ).readAsStringSync();

        expect(
          config,
          contains('<base-config cleartextTrafficPermitted="false">'),
        );
        expect(config, contains('<certificates src="system" />'));
        expect(config, contains('<certificates src="user" />'));

        final cleartextBlock = RegExp(
          r'<domain-config\s+cleartextTrafficPermitted="true">([\s\S]*?)</domain-config>',
        ).firstMatch(config);
        expect(cleartextBlock, isNotNull);

        final domains = RegExp(
          r'<domain\s+includeSubdomains="false">([^<]+)</domain>',
        ).allMatches(cleartextBlock!.group(1)!).map((m) => m.group(1)).toSet();
        expect(domains, {'localhost', '127.0.0.1', '10.0.2.2'});
        expect(config, isNot(contains('includeSubdomains="true"')));
      },
    );

    test('Gradle namespace, applicationId, and MainActivity use dev.turingagent.app', () {
      final gradle = File('android/app/build.gradle.kts').readAsStringSync();
      expect(gradle, contains('namespace = "dev.turingagent.app"'));
      expect(gradle, contains('applicationId = "dev.turingagent.app"'));
      expect(gradle, isNot(contains('com.example')));

      final activity = File(
        'android/app/src/main/kotlin/dev/turingagent/app/MainActivity.kt',
      );
      expect(activity.existsSync(), isTrue);
      expect(
        activity.readAsStringSync(),
        contains('package dev.turingagent.app'),
      );
      expect(
        Directory('android/app/src/main/kotlin/com').existsSync(),
        isFalse,
      );
    });

    test(
      'AndroidManifest enables predictive back and splash resources match Beyond Void / Earth-1610 palettes',
      () {
        final manifest = File(
          'android/app/src/main/AndroidManifest.xml',
        ).readAsStringSync();
        expect(
          manifest,
          contains('android:enableOnBackInvokedCallback="true"'),
        );

        final lightColors = File(
          'android/app/src/main/res/values/colors.xml',
        ).readAsStringSync();
        final darkColors = File(
          'android/app/src/main/res/values-night/colors.xml',
        ).readAsStringSync();
        expect(lightColors, contains('#F4F3FC'));
        expect(darkColors, contains('#06070F'));

        for (final path in [
          'android/app/src/main/res/drawable/launch_background.xml',
          'android/app/src/main/res/drawable-v21/launch_background.xml',
        ]) {
          expect(
            File(path).readAsStringSync(),
            contains('@color/turing_launch_background'),
          );
        }

        for (final path in [
          'android/app/src/main/res/values-v31/styles.xml',
          'android/app/src/main/res/values-night-v31/styles.xml',
        ]) {
          final xml = File(path).readAsStringSync();
          expect(
            xml,
            contains(
              '<item name="android:windowSplashScreenBackground">@color/turing_launch_background</item>',
            ),
          );
          expect(
            xml,
            contains(
              '<item name="android:windowSplashScreenAnimatedIcon">@mipmap/launcher_icon</item>',
            ),
          );
        }
      },
    );

    test(
      'MainActivity registers Android 12+ splash night-mode channel and manifest preserves uiMode configChanges',
      () {
        final manifest = File(
          'android/app/src/main/AndroidManifest.xml',
        ).readAsStringSync();
        final configChanges = RegExp(
          r'android:configChanges="([^"]+)"',
        ).firstMatch(manifest);
        expect(configChanges, isNotNull);
        expect(
          configChanges!.group(1)!.split('|'),
          contains('uiMode'),
          reason:
              'uiMode must remain in configChanges so setApplicationNightMode '
              'does not recreate MainActivity while running',
        );

        final activity = File(
          'android/app/src/main/kotlin/dev/turingagent/app/MainActivity.kt',
        ).readAsStringSync();
        expect(
          activity,
          matches(
            RegExp(
              'THEME_CHANNEL\\s*=\\s*"${RegExp.escape(ThemeLogic.systemThemeChannelName)}"',
            ),
          ),
        );
        expect(
          activity,
          matches(
            RegExp(
              'METHOD_SET_APPLICATION_NIGHT_MODE\\s*=\\s*"${RegExp.escape(ThemeLogic.setApplicationNightModeMethod)}"',
            ),
          ),
        );
        expect(
          activity,
          matches(RegExp(r'ARG_MODE\s*=\s*"mode"')),
        );
        expect(
          activity,
          contains('super.configureFlutterEngine(flutterEngine)'),
        );
        expect(
          activity,
          matches(RegExp(r'channel\.setMethodCallHandler\s*\{')),
        );
        expect(
          activity,
          matches(RegExp(r'"dark"\s*->\s*UiModeManager\.MODE_NIGHT_YES')),
        );
        expect(
          activity,
          matches(RegExp(r'"light"\s*->\s*UiModeManager\.MODE_NIGHT_NO')),
        );
        expect(
          activity,
          matches(RegExp(r'"system"\s*->\s*UiModeManager\.MODE_NIGHT_AUTO')),
        );
        expect(
          activity,
          matches(
            RegExp(
              r'if\s*\(\s*Build\.VERSION\.SDK_INT\s*<\s*Build\.VERSION_CODES\.S\s*\)\s*\{\s*result\.success\(false\)\s*return@setMethodCallHandler\s*\}',
            ),
          ),
          reason:
              'Android < 12 (API < 31) must short-circuit to false before '
              'calling UiModeManager.setApplicationNightMode',
        );
        expect(
          activity,
          contains('uiModeManager.setApplicationNightMode(nightMode)'),
        );
        expect(
          activity,
          matches(RegExp(r'catch\s*\(\s*\w+\s*:\s*RuntimeException\s*\)')),
        );
        expect(
          activity,
          matches(
            RegExp(
              r'override fun cleanUpFlutterEngine\([\s\S]*?themeChannel\?\.setMethodCallHandler\(null\)[\s\S]*?super\.cleanUpFlutterEngine\(flutterEngine\)',
            ),
          ),
        );
      },
    );
  });

  group('iOS production packaging', () {
    test('bundle identifiers use dev.turingagent.app across all build configs', () {
      final project = File(
        'ios/Runner.xcodeproj/project.pbxproj',
      ).readAsStringSync();

      expect(
        RegExp(
          r'PRODUCT_BUNDLE_IDENTIFIER = dev\.turingagent\.app;',
        ).allMatches(project),
        hasLength(3),
        reason: 'Debug, Release, and Profile Runner configs must use dev.turingagent.app',
      );
      expect(
        RegExp(
          r'PRODUCT_BUNDLE_IDENTIFIER = dev\.turingagent\.app\.RunnerTests;',
        ).allMatches(project),
        hasLength(3),
        reason: 'Debug, Release, and Profile RunnerTests configs must use dev.turingagent.app.RunnerTests',
      );
      expect(project, isNot(contains('com.example')));
    });

    test(
      'Info.plist ATS enforces TLS for non-loopback hosts while keeping loopback usable',
      () {
        final plist = File('ios/Runner/Info.plist').readAsStringSync();

        expect(plist, contains('<key>NSAppTransportSecurity</key>'));
        expect(
          plist,
          matches(
            RegExp(r'<key>NSAllowsArbitraryLoads</key>\s*<false\s*/>'),
          ),
        );
        expect(
          plist,
          matches(
            RegExp(r'<key>NSAllowsLocalNetworking</key>\s*<false\s*/>'),
          ),
        );
        expect(plist, contains('<key>NSExceptionDomains</key>'));
        expect(plist, contains('<key>localhost</key>'));
        expect(plist, contains('<key>127.0.0.1</key>'));
        expect(
          RegExp(
            r'<key>NSExceptionAllowsInsecureHTTPLoads</key>\s*<true\s*/>',
          ).allMatches(plist),
          hasLength(2),
          reason: 'only localhost and 127.0.0.1 may allow cleartext HTTP',
        );
        expect(
          plist,
          matches(
            RegExp(r'<key>NSMicrophoneUsageDescription</key>\s*<string>[^<]+</string>'),
          ),
          reason: 'iOS live voice capture requires NSMicrophoneUsageDescription',
        );
      },
    );
  });
}
