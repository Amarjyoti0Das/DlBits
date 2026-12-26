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

String formatEta(int seconds) {
  if (seconds <= 0) {
    return '--';
  }
  if (seconds < 60) {
    return '${seconds}s';
  }
  if (seconds < 3600) {
    return '${seconds ~/ 60}m${(seconds % 60).toString().padLeft(2, '0')}s';
  }
  return '${seconds ~/ 3600}h${((seconds % 3600) ~/ 60).toString().padLeft(2, '0')}m';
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
  if (id.length > 10) {
    return id.substring(0, 10);
  }
  return id;
}
