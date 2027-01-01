import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/inline_error_banner.dart';
import '../../widgets/common/labeled_field.dart';

class ConnectionScreen extends StatefulWidget {
  const ConnectionScreen({super.key, required this.controller});

  final DlBitsController controller;

  @override
  State<ConnectionScreen> createState() => _ConnectionScreenState();
}

class _ConnectionScreenState extends State<ConnectionScreen> {
  late final TextEditingController _url;
  late final TextEditingController _token;

  @override
  void initState() {
    super.initState();
    _url = TextEditingController(
      text: widget.controller.url.isEmpty ? AppDefaults.defaultRemoteUrl : widget.controller.url,
    );
    _token = TextEditingController(text: widget.controller.token);
  }

  @override
  void dispose() {
    _url.dispose();
    _token.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;
    final isRemote = controller.mode == ConnectionMode.remote;
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    return Center(
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(24),
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: DlBitsBreakpoints.connectionMaxWidth),
          child: Card(
            child: Padding(
              padding: const EdgeInsets.all(22),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Row(
                    children: [
                      Container(
                        width: 44,
                        height: 44,
                        decoration: BoxDecoration(
                          color: isRemote ? scheme.errorContainer : scheme.primaryContainer,
                          borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                          border: Border.all(
                            color: (isRemote ? scheme.error : scheme.primary).withValues(alpha: 0.25),
                          ),
                        ),
                        child: Icon(
                          isRemote ? Icons.cloud_off_rounded : Icons.dns_outlined,
                          size: 23,
                          color: isRemote ? scheme.onErrorContainer : scheme.primary,
                        ),
                      ),
                      const SizedBox(width: 14),
                      Expanded(
                        child: Text(
                          isRemote ? 'Connection failed' : 'DlBits daemon unavailable',
                          style: text.titleLarge,
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 12),
                  Text(
                    isRemote
                        ? 'Could not reach the remote server${controller.url.isNotEmpty ? ' at ${controller.url}' : ''}. Check the URL, token, and network connection.'
                        : 'DlBits runs its own local daemon by default. Retry starting it, or connect to a separate dlbits server.',
                    style: text.bodyMedium?.copyWith(color: scheme.onSurfaceVariant),
                  ),
                  InlineErrorBanner(
                    message: controller.error ?? '',
                    margin: const EdgeInsets.only(top: 12),
                    padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
                    backgroundAlpha: 0.7,
                    borderAlpha: 0.25,
                    iconSize: 18,
                  ),
                  const SizedBox(height: 18),
                  if (isRemote) ...[
                    FilledButton.icon(
                      onPressed: () => controller.connectRemote(_url.text.trim(), token: _token.text.trim()),
                      icon: const Icon(Icons.refresh_rounded, size: 18),
                      label: const Text('Retry remote'),
                    ),
                    const SizedBox(height: 10),
                    OutlinedButton(
                      onPressed: () => controller.connectLocalManaged(),
                      child: const Text('Use local daemon'),
                    ),
                  ] else
                    FilledButton.icon(
                      onPressed: () => controller.connectLocalManaged(),
                      icon: const Icon(Icons.play_arrow_rounded, size: 19),
                      label: const Text('Start local daemon'),
                    ),
                  const SizedBox(height: 14),
                  Container(
                    decoration: BoxDecoration(
                      color: scheme.surfaceContainerHighest.withValues(alpha: 0.35),
                      borderRadius: BorderRadius.circular(DlBitsRadii.panel),
                      border: Border.all(color: semantics.subtleBorder, width: 1),
                    ),
                    clipBehavior: Clip.antiAlias,
                    child: ExpansionTile(
                      initiallyExpanded: isRemote,
                      leading: Icon(Icons.lan_outlined, size: 19, color: scheme.onSurfaceVariant),
                      shape: const Border(),
                      collapsedShape: const Border(),
                      tilePadding: const EdgeInsets.symmetric(horizontal: 14, vertical: 2),
                      childrenPadding: const EdgeInsets.fromLTRB(14, 0, 14, 14),
                      title: Text(
                        'Connect to separate server',
                        style: text.titleSmall,
                      ),
                      children: [
                        const SizedBox(height: 4),
                        LabeledField(
                          label: 'Server URL',
                          child: TextField(
                            controller: _url,
                            decoration: const InputDecoration(
                              hintText: AppDefaults.defaultRemoteUrl,
                            ),
                          ),
                        ),
                        const SizedBox(height: 14),
                        LabeledField(
                          label: 'Token',
                          child: TextField(
                            controller: _token,
                            obscureText: true,
                            decoration: const InputDecoration(
                              hintText: 'Optional',
                            ),
                          ),
                        ),
                        const SizedBox(height: 14),
                        SizedBox(
                          width: double.infinity,
                          child: OutlinedButton(
                            onPressed: () => controller.connectRemote(_url.text.trim(), token: _token.text.trim()),
                            child: const Text('Connect remote'),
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
      ),
    );
  }
}

