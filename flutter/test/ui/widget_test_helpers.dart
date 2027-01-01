import 'package:dlbits/api/models_download.dart';
import 'package:flutter/material.dart';

DownloadItem sampleDownloadItem({
  String status = 'active',
  double progress = 42.5,
  bool canDeleteFiles = false,
  List<String> logTail = const <String>['line one', 'line two'],
}) {
  return DownloadItem(
    id: 'aria2:abc',
    source: 'https://example.com/file.bin',
    sourceKind: 'http',
    engine: 'aria2',
    title: 'file.bin',
    dir: '/downloads',
    status: status,
    totalBytes: 1000,
    completedBytes: 425,
    downloadSpeed: 1024,
    progress: progress,
    canDeleteFiles: canDeleteFiles,
    logTail: logTail,
  );
}

Widget wrapWithMaterial(Widget child) {
  return MaterialApp(home: Scaffold(body: child));
}
