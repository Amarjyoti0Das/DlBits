String formatBytes(int value) {
  if (value <= 0) {
    return '0 B';
  }
  const units = <String>['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB', 'EiB'];
  double amount = value.toDouble();
  int index = 0;
  while (amount >= 1024 && index < units.length - 1) {
    amount /= 1024;
    index++;
  }
  if (index == 0) {
    return '$value B';
  }
  return '${amount.toStringAsFixed(1)} ${units[index]}';
}

String formatSpeed(int bytesPerSecond) {
  return '${formatBytes(bytesPerSecond)}/s';
}

String formatEta(int nanoseconds) {
  if (nanoseconds <= 0) {
    return '--';
  }
  int seconds = nanoseconds ~/ 1000000000;
  if (seconds < 1) {
    seconds = 1;
  }
  if (seconds < 60) {
    return '${seconds}s';
  }
  if (seconds < 3600) {
    return '${seconds ~/ 60}m${(seconds % 60).toString().padLeft(2, '0')}s';
  }
  if (seconds < 86400) {
    return '${seconds ~/ 3600}h${((seconds % 3600) ~/ 60).toString().padLeft(2, '0')}m';
  }
  return '${seconds ~/ 86400}d${((seconds % 86400) ~/ 3600).toString().padLeft(2, '0')}h';
}

double clampProgress(double value) {
  if (value.isNaN || value < 0) {
    return 0;
  }
  if (value > 100) {
    return 100;
  }
  return value;
}

String shortId(String id) {
  final clean = id.startsWith('aria2:') ? id.substring(6) : id;
  if (clean.length > 10) {
    return clean.substring(0, 10);
  }
  return clean;
}

String formatTimestamp(DateTime dt) {
  final local = dt.toLocal();
  final now = DateTime.now();
  final hh = local.hour.toString().padLeft(2, '0');
  final mm = local.minute.toString().padLeft(2, '0');
  final ss = local.second.toString().padLeft(2, '0');
  final timePart = '$hh:$mm:$ss';
  if (local.year == now.year && local.month == now.month && local.day == now.day) {
    return timePart;
  }
  final yyyy = local.year.toString().padLeft(4, '0');
  final mo = local.month.toString().padLeft(2, '0');
  final dd = local.day.toString().padLeft(2, '0');
  return '$yyyy-$mo-$dd $timePart';
}

String formatDuration(Duration d) {
  final totalSeconds = d.inSeconds;
  if (totalSeconds <= 0) {
    return '--';
  }
  if (totalSeconds < 60) {
    return '${totalSeconds}s';
  }
  if (totalSeconds < 3600) {
    final m = totalSeconds ~/ 60;
    final s = (totalSeconds % 60).toString().padLeft(2, '0');
    return '${m}m ${s}s';
  }
  if (totalSeconds < 86400) {
    final h = totalSeconds ~/ 3600;
    final m = ((totalSeconds % 3600) ~/ 60).toString().padLeft(2, '0');
    return '${h}h ${m}m';
  }
  final days = totalSeconds ~/ 86400;
  final h = ((totalSeconds % 86400) ~/ 3600).toString().padLeft(2, '0');
  return '${days}d ${h}h';
}

({String dir, String name}) splitFilePath(String path) {
  var trimmed = path;
  while (trimmed.length > 1 && (trimmed.endsWith('/') || trimmed.endsWith('\\'))) {
    trimmed = trimmed.substring(0, trimmed.length - 1);
  }
  final lastSlash = trimmed.lastIndexOf('/');
  final lastBack = trimmed.lastIndexOf('\\');
  final idx = lastSlash > lastBack ? lastSlash : lastBack;
  if (idx < 0) {
    return (dir: '', name: trimmed);
  }
  if (idx == 0) {
    return (dir: trimmed.substring(0, 1), name: trimmed.substring(1));
  }
  return (dir: trimmed.substring(0, idx), name: trimmed.substring(idx + 1));
}
