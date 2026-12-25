part of 'add_download_dialog.dart';

extension _AddDownloadOptionsExt on _AddDownloadDialogState {
  Widget _buildOptionsCard(
    BuildContext context,
    DetectedSource detected, {
    required bool showRename,
    required bool showOptions,
    required bool showMedia,
    required bool isMultiFile,
    required bool showFetchFormats,
    required List<String> qualityOptions,
    required bool qualitiesReady,
    required String activeQualityValue,
    required String bestLabel,
  }) {
    final scheme = Theme.of(context).colorScheme;
    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: scheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(DlBitsRadii.panel),
        border: Border.all(
          color: DlBitsSemanticColors.of(context).subtleBorder,
          width: 1,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (showRename) ...[
            LabeledField(
              label: isMultiFile ? 'Folder name' : 'File name',
              child: TextField(
                controller: _name,
                enabled: !_probing,
                onChanged: (_) => _applyState(() => _nameEdited = true),
                decoration: InputDecoration(
                  hintText: _probing
                      ? (isMultiFile ? 'Fetching folder name...' : 'Fetching file name...')
                      : (isMultiFile ? 'Auto-detected folder name' : 'Auto-detected file name'),
                  prefixIcon: Icon(
                    isMultiFile ? Icons.folder_outlined : Icons.edit_outlined,
                    size: 18,
                  ),
                  suffixIcon: _nameEdited
                      ? IconButton(
                          tooltip: 'Reset to fetched name',
                          icon: const Icon(Icons.restart_alt_rounded, size: 18),
                          onPressed: () {
                            _applyState(() {
                              _nameEdited = false;
                              _name.text = _fetchedFileName(detected);
                            });
                          },
                        )
                      : null,
                ),
              ),
            ),
            const SizedBox(height: 12),
          ],
          if (showOptions)
            LabeledField(
              label: 'Save to',
              child: TextField(
                controller: _dir,
                decoration: const InputDecoration(
                  hintText: 'Default folder',
                  prefixIcon: Icon(Icons.folder_open_outlined, size: 18),
                ),
              ),
            ),
          if (detected.isTorrentOrMagnet) ...[
            const SizedBox(height: 8),
            Text(
              detected.kind == 'magnet'
                  ? 'Fetches file names and saves contents in a folder named after the torrent.'
                  : 'Fetches torrent contents and saves them in a folder named after the torrent.',
              style: Theme.of(context).textTheme.bodySmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                  ),
            ),
          ],
          if (showMedia && !_playlist) ...[
            const SizedBox(height: 12),
            LabeledField(
              label: 'Quality',
              child: InlineOptionSelector<String>(
                value: activeQualityValue,
                enabled: qualitiesReady,
                placeholder: _probing ? 'Fetching qualities...' : 'Fetch qualities first',
                options: qualitiesReady
                    ? [
                        for (final opt in qualityOptions)
                          (
                            opt,
                            switch (opt) {
                              MediaPreset.best => bestLabel,
                              MediaPreset.audio => 'Audio',
                              MediaPreset.custom => 'Custom',
                              _ => opt,
                            },
                          ),
                      ]
                    : const <(String, String)>[],
                onChanged: (value) => _applyState(() {
                  _preset = value;
                  if (_preset != MediaPreset.custom) {
                    _videoFormatId = '';
                    _audioFormatId = '';
                  }
                }),
              ),
            ),
          ],
          if (showMedia && _playlist) ...[
            const SizedBox(height: 8),
            Text(
              'Playlist detected. Saves videos in a folder named after the playlist.',
              style: Theme.of(context).textTheme.bodySmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                  ),
            ),
          ],
          if (showFetchFormats) ...[
            const SizedBox(height: 12),
            OutlinedButton.icon(
              onPressed: (_probing || _busy) ? null : _fetchFormats,
              icon: const Icon(Icons.refresh_rounded, size: 18),
              label: Text(_probing ? 'Fetching formats...' : 'Fetch formats'),
            ),
            if (_probe != null) ...[
              const SizedBox(height: 12),
              FormatPickerSection(
                probe: _probe!,
                videoFormatId: _videoFormatId,
                audioFormatId: _audioFormatId,
                onVideoChanged: (value) => _applyState(() => _videoFormatId = value),
                onAudioChanged: (value) => _applyState(() => _audioFormatId = value),
                onQuickSelect8k: (format8k, audios) => _applyState(() {
                  _videoFormatId = format8k.formatId;
                  if (!format8k.isCombined &&
                      _audioFormatId.isEmpty &&
                      audios.isNotEmpty) {
                    _audioFormatId = audios.first.formatId;
                  }
                }),
              ),
            ],
          ],
        ],
      ),
    );
  }
}
