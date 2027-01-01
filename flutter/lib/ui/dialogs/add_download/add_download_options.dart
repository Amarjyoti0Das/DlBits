part of 'add_download_dialog.dart';

extension _AddDownloadOptions on _AddDownloadDialogState {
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
    final semantics = DlBitsSemanticColors.of(context);
    return Container(
      padding: const EdgeInsets.all(DlBitsSpacing.md),
      decoration: BoxDecoration(
        color: scheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(DlBitsRadii.panel),
        border: Border.all(
          color: semantics.subtleBorder,
          width: 1,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (showMedia && !_playlist) ...[
            LabeledField(
              label: DlBitsLabels.quality,
              child: InlineOptionSelector<String>(
                value: activeQualityValue,
                enabled: qualitiesReady,
                placeholder: _probing ? 'Fetching qualities...' : 'Fetch qualities first',
                options: qualitiesReady
                    ? [
                        for (final opt in qualityOptions)
                          (
                            opt,
                            formatQualityOptionLabel(
                              opt,
                              _probe,
                              bestLabel: bestLabel,
                              audioFormat: _configuredAudioFormat(),
                            ),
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
            if (showRename || showOptions) const SizedBox(height: DlBitsSpacing.sm),
          ],
          if (showMedia && _playlist) ...[
            Text(
              'Playlist detected. Saves videos in a folder named after the playlist.',
              style: Theme.of(context).textTheme.bodySmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                  ),
            ),
            if (showRename || showOptions) const SizedBox(height: DlBitsSpacing.sm),
          ],
          if (detected.isTorrentOrMagnet) ...[
            Text(
              detected.kind == 'magnet'
                  ? 'Fetches file names and saves contents in a folder named after the torrent.'
                  : 'Fetches torrent contents and saves them in a folder named after the torrent.',
              style: Theme.of(context).textTheme.bodySmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                  ),
            ),
            if (showRename || showOptions) const SizedBox(height: DlBitsSpacing.sm),
          ],
          if (showFetchFormats) ...[
            const SizedBox(height: DlBitsSpacing.sm),
            OutlinedButton.icon(
              onPressed: (_probing || _busy) ? null : _fetchFormats,
              icon: const Icon(Icons.refresh_rounded, size: DlBitsIconSizes.md),
              label: Text(_probing ? DlBitsLabels.fetchingFormats : DlBitsLabels.fetchFormats),
            ),
            if (_probe != null) ...[
              const SizedBox(height: DlBitsSpacing.md),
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
            if (showRename || showOptions) const SizedBox(height: DlBitsSpacing.sm),
          ],
          if (showRename || showOptions)
            InkWell(
              borderRadius: BorderRadius.circular(DlBitsRadii.badge),
              onTap: () => _applyState(() => _showMoreOptions = !_showMoreOptions),
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: DlBitsSpacing.xs),
                child: Row(
                  children: [
                    Icon(
                      _showMoreOptions ? Icons.expand_less_rounded : Icons.expand_more_rounded,
                      size: DlBitsIconSizes.md,
                      color: scheme.onSurfaceVariant,
                    ),
                    const SizedBox(width: DlBitsSpacing.xs),
                    Text(
                      _showMoreOptions ? 'Hide options' : 'More options',
                      style: Theme.of(context).textTheme.labelMedium?.copyWith(
                            color: scheme.onSurfaceVariant,
                            fontWeight: FontWeight.w600,
                          ),
                    ),
                  ],
                ),
              ),
            ),
          if (_showMoreOptions) ...[
            if (showRename) ...[
              const SizedBox(height: DlBitsSpacing.sm),
              LabeledField(
                label: isMultiFile ? DlBitsLabels.folderName : DlBitsLabels.fileName,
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
                      size: DlBitsIconSizes.md,
                    ),
                    suffixIcon: _nameEdited
                        ? IconButton(
                            tooltip: 'Reset to fetched name',
                            icon: const Icon(Icons.restart_alt_rounded, size: DlBitsIconSizes.md),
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
            ],
            if (showOptions) ...[
              const SizedBox(height: DlBitsSpacing.md),
              LabeledField(
                label: DlBitsLabels.saveTo,
                child: TextField(
                  controller: _dir,
                  decoration: const InputDecoration(
                    hintText: 'Default folder',
                    prefixIcon: Icon(Icons.folder_open_outlined, size: DlBitsIconSizes.md),
                  ),
                ),
              ),
            ],
          ],
        ],
      ),
    );
  }
}
