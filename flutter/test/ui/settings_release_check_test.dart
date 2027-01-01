import 'package:flutter_test/flutter_test.dart';

import 'package:dlbits/ui/screens/settings/settings_release_check.dart';

void main() {
  test(
      'compareReleaseTags handles prefixes, build metadata, and zero-filled parts',
      () {
    expect(compareReleaseTags('v1.2', '1.2.0+4'), 0);
    expect(compareReleaseTags('0.9.9', 'v0.10.0'), lessThan(0));
    expect(compareReleaseTags('2.0.0', 'v1.99.99'), greaterThan(0));
  });

  test('compareReleaseTags orders stable versions after prereleases', () {
    expect(compareReleaseTags('1.0.0-rc.2', 'v1.0.0-rc.10'), lessThan(0));
    expect(compareReleaseTags('1.0.0-rc.1', '1.0.0'), lessThan(0));
    expect(compareReleaseTags('1.0.0', '1.0.0-rc.1'), greaterThan(0));
  });

  test('compareReleaseTags rejects tags that are not version numbers', () {
    expect(
      () => compareReleaseTags('development', 'v1.2.3'),
      throwsFormatException,
    );
  });
}
