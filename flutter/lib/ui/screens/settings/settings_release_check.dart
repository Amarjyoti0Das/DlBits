import 'dart:convert';
import 'dart:io';

import '../../../core/protocol.dart';
import '../../../core/timings.dart';

Future<String> fetchLatestDlBitsReleaseTag() async {
  final client = HttpClient()
    ..connectionTimeout = DlBitsTimings.releaseCheckTimeout;
  try {
    final request = await client
        .getUrl(Uri.https('api.github.com',
            '/repos/${DlBitsAppIdentity.repo}/releases/latest'))
        .timeout(DlBitsTimings.releaseCheckTimeout);
    request.headers
      ..set(HttpHeaders.acceptHeader, 'application/vnd.github+json')
      ..set(HttpHeaders.userAgentHeader, DlBitsAppIdentity.appName);
    final response =
        await request.close().timeout(DlBitsTimings.releaseCheckTimeout);
    if (response.statusCode != HttpStatus.ok) {
      throw HttpException('GitHub returned HTTP ${response.statusCode}');
    }
    final body = await response
        .transform(utf8.decoder)
        .join()
        .timeout(DlBitsTimings.releaseCheckTimeout);
    final decoded = jsonDecode(body);
    if (decoded is! Map<String, dynamic>) {
      throw const FormatException('GitHub release response is not an object');
    }
    final tag = decoded['tag_name'];
    if (tag is! String || tag.trim().isEmpty) {
      throw const FormatException('GitHub release response has no tag');
    }
    return tag.trim();
  } finally {
    client.close(force: true);
  }
}

int compareReleaseTags(String current, String latest) {
  final currentVersion = _parseReleaseTag(current);
  final latestVersion = _parseReleaseTag(latest);
  final coreLength = currentVersion.core.length > latestVersion.core.length
      ? currentVersion.core.length
      : latestVersion.core.length;

  for (var i = 0; i < coreLength; i++) {
    final currentPart =
        i < currentVersion.core.length ? currentVersion.core[i] : BigInt.zero;
    final latestPart =
        i < latestVersion.core.length ? latestVersion.core[i] : BigInt.zero;
    final comparison = currentPart.compareTo(latestPart);
    if (comparison != 0) {
      return comparison;
    }
  }

  final currentPre = currentVersion.prerelease;
  final latestPre = latestVersion.prerelease;
  if (currentPre == null || latestPre == null) {
    if (currentPre == latestPre) {
      return 0;
    }
    return currentPre == null ? 1 : -1;
  }
  final preLength = currentPre.length > latestPre.length
      ? currentPre.length
      : latestPre.length;
  for (var i = 0; i < preLength; i++) {
    if (i >= currentPre.length) {
      return -1;
    }
    if (i >= latestPre.length) {
      return 1;
    }
    final currentId = currentPre[i];
    final latestId = latestPre[i];
    final currentNumeric = RegExp(r'^\d+$').hasMatch(currentId);
    final latestNumeric = RegExp(r'^\d+$').hasMatch(latestId);
    if (currentNumeric && latestNumeric) {
      final comparison =
          BigInt.parse(currentId).compareTo(BigInt.parse(latestId));
      if (comparison != 0) {
        return comparison;
      }
    } else if (currentNumeric) {
      return -1;
    } else if (latestNumeric) {
      return 1;
    } else {
      final comparison = currentId.compareTo(latestId);
      if (comparison != 0) {
        return comparison;
      }
    }
  }
  return 0;
}

({List<BigInt> core, List<String>? prerelease}) _parseReleaseTag(String tag) {
  final match = RegExp(
    r'^[vV]?(\d+(?:\.\d+)*)(?:-([0-9A-Za-z.-]+))?(?:\+[0-9A-Za-z.-]+)?$',
  ).firstMatch(tag.trim());
  if (match == null) {
    throw FormatException('Invalid release tag: $tag');
  }
  return (
    core: match.group(1)!.split('.').map(BigInt.parse).toList(),
    prerelease: match.group(2)?.split('.'),
  );
}
