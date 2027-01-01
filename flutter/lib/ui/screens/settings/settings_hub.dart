import 'package:flutter/material.dart';

import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import 'settings_form_controller.dart';
import 'settings_search.dart';
import 'settings_section_meta.dart';

class SettingsDesktopSidebar extends StatefulWidget {
  const SettingsDesktopSidebar({
    super.key,
    required this.controller,
    required this.form,
    required this.selected,
    required this.embedded,
    required this.onSelect,
  });

  final DlBitsController controller;
  final SettingsFormController form;
  final SettingsSection selected;
  final bool embedded;
  final ValueChanged<SettingsSection> onSelect;

  @override
  State<SettingsDesktopSidebar> createState() => _SettingsDesktopSidebarState();
}

class _SettingsDesktopSidebarState extends State<SettingsDesktopSidebar> {
  final TextEditingController _search = TextEditingController();
  String _query = '';

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  void _clearSearch() {
    _search.clear();
    setState(() => _query = '');
  }

  Widget _buildItem(BuildContext context, SettingsSection section) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final isSelected = widget.selected == section;
    final radius = BorderRadius.circular(DlBitsRadii.tile);

    return Padding(
      padding: const EdgeInsets.only(bottom: DlBitsSpacing.xs),
      child: Material(
        color: isSelected ? scheme.primaryContainer.withValues(alpha: 0.55) : Colors.transparent,
        borderRadius: radius,
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          borderRadius: radius,
          onTap: () => widget.onSelect(section),
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 10),
            decoration: BoxDecoration(
              borderRadius: radius,
              border: Border.all(
                color: isSelected ? scheme.primary.withValues(alpha: 0.3) : Colors.transparent,
                width: 1,
              ),
            ),
            child: Row(
              children: [
                Container(
                  width: 32,
                  height: 32,
                  decoration: BoxDecoration(
                    color: isSelected
                        ? scheme.primary.withValues(alpha: 0.14)
                        : scheme.surfaceContainerHighest.withValues(alpha: 0.45),
                    borderRadius: BorderRadius.circular(DlBitsRadii.tile),
                  ),
                  child: Icon(
                    section.icon,
                    size: DlBitsIconSizes.md,
                    color: isSelected ? scheme.primary : scheme.onSurfaceVariant,
                  ),
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        section.title,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: text.titleSmall?.copyWith(
                          color: isSelected ? scheme.primary : scheme.onSurface,
                          fontWeight: isSelected ? FontWeight.w700 : FontWeight.w600,
                        ),
                      ),
                      const SizedBox(height: 1),
                      Text(
                        section.summary(widget.controller, widget.form),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: text.bodySmall?.copyWith(
                          color: scheme.onSurfaceVariant,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildSearchTile(BuildContext context, SettingsSearchEntry entry) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final radius = BorderRadius.circular(DlBitsRadii.tile);

    return Padding(
      padding: const EdgeInsets.only(bottom: DlBitsSpacing.xs),
      child: Material(
        color: scheme.surfaceContainerHighest.withValues(alpha: 0.25),
        borderRadius: radius,
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          borderRadius: radius,
          onTap: () {
            _clearSearch();
            widget.onSelect(entry.section);
          },
          child: Padding(
            padding: const EdgeInsets.symmetric(
              horizontal: 10,
              vertical: DlBitsSpacing.sm,
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        entry.title,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: text.titleSmall?.copyWith(fontWeight: FontWeight.w600),
                      ),
                    ),
                    const SizedBox(width: DlBitsSpacing.xs),
                    Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: DlBitsSpacing.xs + DlBitsSpacing.xxs,
                        vertical: DlBitsSpacing.xxs,
                      ),
                      decoration: BoxDecoration(
                        color: scheme.primaryContainer.withValues(alpha: 0.65),
                        borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                      ),
                      child: Text(
                        entry.section.title,
                        style: text.labelSmall?.copyWith(
                          color: scheme.onPrimaryContainer,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: DlBitsSpacing.xxs),
                Text(
                  entry.subtitle,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final trimmed = _query.trim();
    final matches = trimmed.isEmpty
        ? const <SettingsSearchEntry>[]
        : filterSettingsEntries(trimmed);

    return SizedBox(
      width: 260,
      child: ColoredBox(
        color: scheme.surfaceContainerLow,
        child: ListView(
          padding: const EdgeInsets.fromLTRB(
            DlBitsSpacing.md,
            DlBitsSpacing.lg,
            DlBitsSpacing.md,
            DlBitsSpacing.xxl,
          ),
          children: [
            if (widget.embedded)
              Padding(
                padding: const EdgeInsets.fromLTRB(6, 0, 6, DlBitsSpacing.md),
                child: Text(
                  'Settings',
                  style: text.titleMedium?.copyWith(fontWeight: FontWeight.w700),
                ),
              ),
            SettingsSearchField(
              controller: _search,
              onChanged: (value) => setState(() => _query = value),
              onClear: _clearSearch,
            ),
            const SizedBox(height: DlBitsSpacing.md),
            if (trimmed.isNotEmpty)
              if (matches.isEmpty)
                Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: DlBitsSpacing.sm,
                    vertical: DlBitsSpacing.lg,
                  ),
                  child: Text(
                    'No matching settings',
                    textAlign: TextAlign.center,
                    style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                  ),
                )
              else
                for (final entry in matches) _buildSearchTile(context, entry)
            else
              for (final section in SettingsSection.values) _buildItem(context, section),
          ],
        ),
      ),
    );
  }
}

class SettingsHubView extends StatefulWidget {
  const SettingsHubView({
    super.key,
    required this.controller,
    required this.form,
    required this.onSelect,
  });

  final DlBitsController controller;
  final SettingsFormController form;
  final ValueChanged<SettingsSection> onSelect;

  @override
  State<SettingsHubView> createState() => _SettingsHubViewState();
}

class _SettingsHubViewState extends State<SettingsHubView> {
  final TextEditingController _search = TextEditingController();
  String _query = '';

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  void _clearSearch() {
    _search.clear();
    setState(() => _query = '');
  }

  Widget _categoryTile(BuildContext context, SettingsSection section) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return InkWell(
      onTap: () => widget.onSelect(section),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: DlBitsSpacing.md),
        child: Row(
          children: [
            Container(
              width: 40,
              height: 40,
              decoration: BoxDecoration(
                color: scheme.primaryContainer,
                borderRadius: BorderRadius.circular(DlBitsRadii.tile),
                border: Border.all(
                  color: scheme.primary.withValues(alpha: 0.22),
                  width: 1,
                ),
              ),
              child: Icon(section.icon, color: scheme.primary, size: DlBitsIconSizes.lg),
            ),
            const SizedBox(width: 14),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(section.title, style: text.titleSmall),
                  const SizedBox(height: DlBitsSpacing.xxs),
                  Text(
                    section.summary(widget.controller, widget.form),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                  ),
                ],
              ),
            ),
            Icon(Icons.chevron_right_rounded, color: scheme.onSurfaceVariant),
          ],
        ),
      ),
    );
  }

  Widget _searchResultTile(BuildContext context, SettingsSearchEntry entry) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return InkWell(
      onTap: () {
        _clearSearch();
        widget.onSelect(entry.section);
      },
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: DlBitsSpacing.md),
        child: Row(
          children: [
            Container(
              width: 36,
              height: 36,
              decoration: BoxDecoration(
                color: scheme.surfaceContainerHighest.withValues(alpha: 0.55),
                borderRadius: BorderRadius.circular(DlBitsRadii.tile),
              ),
              child: Icon(entry.section.icon, color: scheme.primary, size: DlBitsIconSizes.md),
            ),
            const SizedBox(width: DlBitsSpacing.md),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    entry.title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: text.titleSmall,
                  ),
                  const SizedBox(height: DlBitsSpacing.xxs),
                  Text(
                    entry.subtitle,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                  ),
                ],
              ),
            ),
            const SizedBox(width: DlBitsSpacing.sm),
            Container(
              padding: const EdgeInsets.symmetric(
                horizontal: DlBitsSpacing.sm,
                vertical: DlBitsSpacing.xxs,
              ),
              decoration: BoxDecoration(
                color: scheme.primaryContainer.withValues(alpha: 0.65),
                borderRadius: BorderRadius.circular(DlBitsRadii.badge),
              ),
              child: Text(
                entry.section.title,
                style: text.labelSmall?.copyWith(
                  color: scheme.onPrimaryContainer,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _groupCard(BuildContext context, List<Widget> tiles, {double indent = 68}) {
    final semantics = DlBitsSemanticColors.of(context);
    final children = <Widget>[];
    for (var i = 0; i < tiles.length; i++) {
      if (i > 0) {
        children.add(Divider(height: 1, indent: indent, color: semantics.subtleBorder));
      }
      children.add(tiles[i]);
    }
    return Card(
      margin: EdgeInsets.zero,
      clipBehavior: Clip.antiAlias,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: children,
      ),
    );
  }

  Widget _groupHeader(BuildContext context, String title, {bool first = false}) {
    return Padding(
      padding: EdgeInsets.fromLTRB(4, first ? 6 : 18, 4, DlBitsSpacing.sm),
      child: Text(
        title.toUpperCase(),
        style: Theme.of(context).textTheme.labelSmall?.copyWith(
              color: Theme.of(context).colorScheme.primary,
              fontWeight: FontWeight.w700,
              letterSpacing: 0.7,
            ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final trimmed = _query.trim();
    final matches = trimmed.isEmpty
        ? const <SettingsSearchEntry>[]
        : filterSettingsEntries(trimmed);

    return ListView(
      padding: const EdgeInsets.fromLTRB(
        DlBitsSpacing.lg,
        DlBitsSpacing.xs,
        DlBitsSpacing.lg,
        32,
      ),
      children: [
        Padding(
          padding: const EdgeInsets.only(bottom: DlBitsSpacing.md),
          child: SettingsSearchField(
            controller: _search,
            onChanged: (value) => setState(() => _query = value),
            onClear: _clearSearch,
          ),
        ),
        if (trimmed.isNotEmpty)
          if (matches.isEmpty)
            Card(
              margin: EdgeInsets.zero,
              child: Padding(
                padding: const EdgeInsets.all(DlBitsSpacing.xl),
                child: Text(
                  'No matching settings',
                  textAlign: TextAlign.center,
                  style: text.bodyMedium?.copyWith(color: scheme.onSurfaceVariant),
                ),
              ),
            )
          else
            _groupCard(
              context,
              <Widget>[
                for (final entry in matches) _searchResultTile(context, entry),
              ],
              indent: 62,
            )
        else ...[
          _groupHeader(context, 'Downloads & Network', first: true),
          _groupCard(context, <Widget>[
            _categoryTile(context, SettingsSection.downloads),
            _categoryTile(context, SettingsSection.network),
            _categoryTile(context, SettingsSection.media),
          ]),
          _groupHeader(context, 'App & System'),
          _groupCard(context, <Widget>[
            _categoryTile(context, SettingsSection.appearance),
            _categoryTile(context, SettingsSection.system),
            _categoryTile(context, SettingsSection.about),
          ]),
        ],
      ],
    );
  }
}
