import 'package:flutter/material.dart';

import '../data/api_client.dart';
import '../domain/models.dart';
import '../theme.dart';
import '../widgets/error_panel.dart';
import '../widgets/finding_card.dart';
import '../widgets/provenance_chip.dart';

/// The traces that were kept.
///
/// A saved trace is a snapshot: it keeps the words the construct book had on the
/// day it was made, so editing a construct changes what the next trace says and
/// never what an old one said.
class TracesScreen extends StatefulWidget {
  const TracesScreen({
    required this.client,
    required this.tracesRevision,
    super.key,
  });

  final ApiClient client;

  /// Bumped whenever a trace is saved, so the list reloads.
  final int tracesRevision;

  @override
  State<TracesScreen> createState() => _TracesScreenState();
}

class _TracesScreenState extends State<TracesScreen> {
  List<Trace>? _traces;
  Trace? _open;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(TracesScreen old) {
    super.didUpdateWidget(old);
    if (old.tracesRevision != widget.tracesRevision) {
      _load();
    }
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final traces = await widget.client.listTraces();
      if (!mounted) {
        return;
      }
      setState(() => _traces = traces);
    } on ApiException catch (e) {
      if (mounted) {
        setState(() => _error = e.toString());
      }
    }
  }

  Future<void> _openTrace(Trace summary) async {
    try {
      final full = await widget.client.getTrace(summary.id);
      if (!mounted) {
        return;
      }
      setState(() => _open = full);
    } on ApiException catch (e) {
      if (!mounted) {
        return;
      }
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(e.toString())));
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_error != null) {
      return ErrorPanel(message: _error!, onRetry: _load);
    }
    final traces = _traces;
    if (traces == null) {
      return const Center(child: CircularProgressIndicator());
    }
    final open = _open;
    if (open != null) {
      return _TraceDetail(trace: open, onBack: () => setState(() => _open = null));
    }

    final palette = AppTheme.of(context);
    return Column(
      children: <Widget>[
        if (traces.any((t) => t.isSample)) const SampleDataBanner(),
        Expanded(
          child: ListView(
            padding: const EdgeInsets.fromLTRB(16, 16, 16, 32),
            children: <Widget>[
              Text('Traces that were kept',
                  style: Theme.of(context).textTheme.headlineSmall),
              const SizedBox(height: 4),
              Text(
                'Each one keeps the workbook it was made from and the wording the '
                'construct book had on the day, so it can be checked again later.',
                style: TextStyle(color: palette.mutedText),
              ),
              const SizedBox(height: 12),
              if (traces.isEmpty)
                Text('Nothing has been kept yet.',
                    style: TextStyle(color: palette.mutedText)),
              for (final t in traces)
                Card(
                  child: ListTile(
                    title: Row(
                      children: <Widget>[
                        Expanded(child: Text(t.title)),
                        if (t.isSample)
                          Text('SAMPLE',
                              style: TextStyle(
                                color: palette.sampleBannerText,
                                fontWeight: FontWeight.w700,
                                fontSize: 12,
                              )),
                      ],
                    ),
                    subtitle: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Text('${t.reference} · ${t.workbookName} · ${t.tracedOn}'),
                        Text('downstream of ${t.selection}'),
                        Text(
                          '${t.downstreamCount} downstream · '
                          '${t.terminalCount} end point(s) · '
                          '${t.unfollowedCount} not followed',
                          style: figureStyle,
                        ),
                        Text(
                          t.complete
                              ? 'the answer was complete'
                              : '${t.hiddenCount} of them could be hiding a chain',
                          style: TextStyle(
                            color: t.complete ? palette.mutedText : palette.hidingText,
                          ),
                        ),
                      ],
                    ),
                    isThreeLine: true,
                    onTap: () => _openTrace(t),
                  ),
                ),
            ],
          ),
        ),
      ],
    );
  }
}

class _TraceDetail extends StatelessWidget {
  const _TraceDetail({required this.trace, required this.onBack});

  final Trace trace;
  final VoidCallback onBack;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    List<TraceFinding> of(FindingKind kind) =>
        trace.findings.where((f) => f.kind == kind).toList(growable: false);

    return Column(
      children: <Widget>[
        if (trace.isSample) const SampleDataBanner(),
        Expanded(
          child: ListView(
            padding: const EdgeInsets.fromLTRB(16, 16, 16, 32),
            children: <Widget>[
              TextButton.icon(
                onPressed: onBack,
                icon: const Icon(Icons.arrow_back),
                label: const Text('All traces'),
              ),
              Text(trace.title, style: Theme.of(context).textTheme.headlineSmall),
              const SizedBox(height: 4),
              Text(
                '${trace.reference} · ${trace.workbookName} · traced on '
                '${trace.tracedOn} · downstream of ${trace.selection}',
                style: TextStyle(color: palette.mutedText),
              ),
              const SizedBox(height: 8),
              Text(
                trace.complete
                    ? 'The answer was complete when this was kept.'
                    : '${trace.hiddenCount} construct(s) this app would not follow '
                        'sat on cells outside the answer when this was kept.',
                style: TextStyle(
                  color: trace.complete ? palette.onSurface : palette.hidingText,
                  fontWeight: FontWeight.w600,
                ),
              ),
              FindingSection(
                title: 'Chains this trace could not follow',
                emptyMessage: 'Nothing: every construct in this workbook was read.',
                findings: of(FindingKind.unfollowed),
              ),
              FindingSection(
                title: 'Formulas downstream of the selection',
                emptyMessage:
                    'Nothing: no formula in this workbook reads those cells.',
                findings: of(FindingKind.downstream),
              ),
              FindingSection(
                title: 'What sits at the end of the chain',
                emptyMessage: 'Nothing covers a cell this trace reached.',
                findings: of(FindingKind.terminal),
              ),
            ],
          ),
        ),
      ],
    );
  }
}
