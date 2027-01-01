import 'dart:io';

import 'package:dlbits/state/theme_persistence.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('readLocalDesktopConfigTheme returns normalized theme or null', () async {
    final dir = await Directory.systemTemp.createTemp('dlbits_theme_test_');
    addTearDown(() async {
      if (await dir.exists()) {
        await dir.delete(recursive: true);
      }
    });

    final missing = '${dir.path}/missing.json';
    expect(await readLocalDesktopConfigTheme(configPath: missing), isNull);

    final valid = File('${dir.path}/config.json');
    await valid.writeAsString('{"theme":"  Nord  "}');
    expect(await readLocalDesktopConfigTheme(configPath: valid.path), 'nord');

    final emptyTheme = File('${dir.path}/empty.json');
    await emptyTheme.writeAsString('{"theme":"   "}');
    expect(await readLocalDesktopConfigTheme(configPath: emptyTheme.path), isNull);

    final corrupt = File('${dir.path}/corrupt.json');
    await corrupt.writeAsString('{not json');
    expect(await readLocalDesktopConfigTheme(configPath: corrupt.path), isNull);
  });
}
