import 'package:material_ui/material_ui.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';

import '../../constants/app_colors.dart';
import '../../models/delegation.dart';
import '../../models/message.dart';
import '../../networking/api_client.dart';
import '../../utils/content_presence.dart';
import 'markdown_style.dart';

/// What a specialist did on a task, read-only: the task as Turing asked it,
/// then the specialist's own conversation. The framed brief the specialist
/// received is left out; its task is the header.
class DelegationTranscriptScreen extends StatefulWidget {
  const DelegationTranscriptScreen({
    super.key,
    required this.delegation,
    required this.apiClient,
  });

  final Delegation delegation;
  final TuringApi apiClient;

  @override
  State<DelegationTranscriptScreen> createState() =>
      _DelegationTranscriptScreenState();
}

class _DelegationTranscriptScreenState
    extends State<DelegationTranscriptScreen> {
  List<Message>? _messages;
  bool _failed = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  void _reload() {
    setState(() {
      _messages = null;
      _failed = false;
    });
    _load();
  }

  Future<void> _load() async {
    try {
      final messages = await widget.apiClient.listMessages(
        sessionId: widget.delegation.childSessionId,
      );
      if (mounted) setState(() => _messages = messages);
    } on Exception {
      if (mounted) setState(() => _failed = true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final palette = AppColors.of(context);
    final delegation = widget.delegation;
    final messages = _messages
        ?.where(
          (message) =>
              message.contentType != 'delegation_brief' &&
              hasDisplayableContent(message.content),
        )
        .toList();
    return Scaffold(
      appBar: AppBar(
        title: Text(delegation.specialist),
        actions: [
          IconButton(
            tooltip: 'Refresh',
            icon: const Icon(Icons.refresh),
            onPressed: _messages == null && !_failed ? null : _reload,
          ),
        ],
      ),
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(24, 20, 24, 32),
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 760),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Container(
                  padding: const EdgeInsets.all(16),
                  decoration: BoxDecoration(
                    color: palette.surface,
                    borderRadius: BorderRadius.circular(12),
                    border: Border.all(color: palette.border),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text('Task', style: theme.textTheme.labelMedium),
                      if (delegation.isBrokered) ...[
                        const SizedBox(height: 4),
                        Text(
                          'Asked by ${delegation.askedBySpecialist}',
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: palette.textMuted,
                          ),
                        ),
                      ],
                      const SizedBox(height: 6),
                      Text(
                        delegation.task.isEmpty
                            ? 'Not recorded'
                            : delegation.task,
                        style: theme.textTheme.titleMedium,
                      ),
                      if (delegation.summary.isNotEmpty) ...[
                        const SizedBox(height: 6),
                        Text(
                          delegation.summary,
                          style: theme.textTheme.bodySmall,
                        ),
                      ],
                    ],
                  ),
                ),
                const SizedBox(height: 20),
                if (_failed)
                  const Text(
                    "This task's work could not be loaded. Refresh to retry.",
                  )
                else if (messages == null)
                  const Padding(
                    padding: EdgeInsets.symmetric(vertical: 32),
                    child: Center(child: CircularProgressIndicator()),
                  )
                else if (messages.isEmpty)
                  Text(
                    'Nothing to show yet.',
                    style: TextStyle(color: palette.textMuted),
                  )
                else
                  for (final message in messages)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 14),
                      child: message.contentType == 'delegation_results'
                          ? Container(
                              padding: const EdgeInsets.all(12),
                              decoration: BoxDecoration(
                                color: palette.surface,
                                borderRadius: BorderRadius.circular(10),
                                border: Border.all(color: palette.border),
                              ),
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    'Peer specialist results',
                                    style: theme.textTheme.labelMedium
                                        ?.copyWith(color: palette.textMuted),
                                  ),
                                  const SizedBox(height: 6),
                                  MarkdownBody(
                                    data: message.content,
                                    selectable: true,
                                    styleSheet: markdownStyleSheetFromTheme(
                                      theme,
                                    ),
                                  ),
                                ],
                              ),
                            )
                          : MarkdownBody(
                              data: message.content,
                              selectable: true,
                              styleSheet: markdownStyleSheetFromTheme(theme),
                            ),
                    ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
