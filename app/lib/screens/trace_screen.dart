import 'package:flutter/material.dart';

import '../data/api_client.dart';
import '../domain/models.dart';
import '../theme.dart';
import '../widgets/error_panel.dart';
import '../widgets/finding_card.dart';
import '../widgets/provenance_chip.dart';

/// The screen that answers the question: if I change these cells, what moves?
///
/// It works on a workbook this app already has — one a saved trace was made
/// from. Opening a workbook of your own is the program's job and it is done from
/// a terminal; this screen says so rather than offering a button that cannot
/// work.
class TraceScreen extends StatefulWidget {
  const TraceScreen({
    required this.client,
    required this.corpusRevision,
    required this.onTraceSaved,
    super.key,
  });

  final ApiClient client;

  /// Bumped whenever a construct or a setting is written. A report on screen is
  /// cleared when it changes, so an answer is never left standing under a corpus
  /// that has since moved.
  final int corpusRevision;

  final VoidCallback onTraceSaved;

  @override
  State<TraceScreen> createState() => _TraceScreenState();
}

class _TraceScreenState extends State<TraceScreen> {
  final TextEditingController _selection = TextEditingController();
  final TextEditingController _reference = TextEditingController();
  final TextEditingController _title = TextEditingController();

  List<Trace>? _traces;
  Trace? _chosen;
  Report? _report;
  String? _loadError;
  Map<String, String> _errors = <String, String>{};
  bool _busy = false;
  bool _saving = false;
  String? _saved;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(TraceScreen old) {
    super.didUpdateWidget(old);
    if (old.corpusRevision != widget.corpusRevision && _report != null) {
      // The corpus moved under the answer on screen. Clearing it is the honest
      // thing: the report was produced under wording and switches that are no
      // longer what the app would use.
      setState(() => _report = null);
    }
  }

  @override
  void dispose() {
    _selection.dispose();
    _reference.dispose();
    _title.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loadError = null;
    });
    try {
      final traces = await widget.client.listTraces();
      if (!mounted) {
        return;
      }
      setState(() {
        _traces = traces;
        _chosen = traces.isEmpty ? null : traces.first;
        if (_chosen != null && _selection.text.isEmpty) {
          _selection.text = _chosen!.selection;
        }
      });
    } on ApiException catch (e) {
      if (mounted) {
        setState(() => _loadError = e.toString());
      }
    }
  }

  Future<void> _trace() async {
    final chosen = _chosen;
    if (chosen == null) {
      return;
    }
    setState(() {
      _busy = true;
      _errors = <String, String>{};
      _saved = null;
    });
    try {
      final report = await widget.client.retrace(chosen.id, _selection.text);
      if (!mounted) {
        return;
      }
      setState(() => _report = report);
    } on ApiException catch (e) {
      if (mounted) {
        setState(() {
          _report = null;
          _errors = e.fieldErrors;
        });
      }
    } finally {
      if (mounted) {
        setState(() => _busy = false);
      }
    }
  }

  Future<void> _save() async {
    final chosen = _chosen;
    if (chosen == null || _report == null) {
      return;
    }
    setState(() {
      _saving = true;
      _errors = <String, String>{};
    });
    try {
      final now = DateTime.now();
      final today = '${now.year.toString().padLeft(4, '0')}-'
          '${now.month.toString().padLeft(2, '0')}-'
          '${now.day.toString().padLeft(2, '0')}';
      final saved = await widget.client.createTraceFrom(
        fromTraceId: chosen.id,
        reference: _reference.text,
        title: _title.text,
        selection: _selection.text,
        tracedOn: today,
      );
      if (!mounted) {
        return;
      }
      setState(() {
        _saved = saved.reference;
        _reference.clear();
        _title.clear();
      });
      widget.onTraceSaved();
      await _load();
    } on ApiException catch (e) {
      if (mounted) {
        setState(() => _errors = e.fieldErrors);
      }
    } finally {
      if (mounted) {
        setState(() => _saving = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    if (_loadError != null) {
      return ErrorPanel(message: _loadError!, onRetry: _load);
    }
    final traces = _traces;
    if (traces == null) {
      return const Center(child: CircularProgressIndicator());
    }

    final showBanner = traces.any((t) => t.isSample);
    return Column(
      children: <Widget>[
        if (showBanner) const SampleDataBanner(),
        Expanded(
          child: ListView(
            padding: const EdgeInsets.fromLTRB(16, 16, 16, 32),
            children: <Widget>[
              Text('What is downstream of these cells?',
                  style: Theme.of(context).textTheme.headlineSmall),
              const SizedBox(height: 4),
              Text(
                'This screen works on a workbook this app already has. Opening a '
                'workbook of your own is the program\'s job: name it on the '
                'command line and it prints the same three answers there.',
                style: TextStyle(color: palette.mutedText),
              ),
              const SizedBox(height: 16),
              if (traces.isEmpty)
                Text(
                  'There is no workbook here yet. Save a trace first, from the '
                  'command line or through the service, and it can be asked '
                  'again from here.',
                  style: TextStyle(color: palette.mutedText),
                )
              else ...<Widget>[
                DropdownButtonFormField<int>(
                  initialValue: _chosen?.id,
                  decoration: const InputDecoration(
                    labelText: 'Workbook',
                    helperText: 'the workbook a saved trace was made from',
                  ),
                  items: <DropdownMenuItem<int>>[
                    for (final t in traces)
                      DropdownMenuItem<int>(
                        value: t.id,
                        child: Text('${t.workbookName} — ${t.reference}'),
                      ),
                  ],
                  onChanged: (id) {
                    if (id == null) {
                      return;
                    }
                    setState(() {
                      _chosen = traces.firstWhere((t) => t.id == id);
                      _selection.text = _chosen!.selection;
                      _report = null;
                    });
                  },
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: _selection,
                  decoration: InputDecoration(
                    labelText: 'Cells you are about to change',
                    helperText: "name the sheet: Inputs!C4, or 'Op Build'!C10:C11",
                    errorText: _errors['selection'],
                  ),
                  onSubmitted: (_) => _trace(),
                ),
                const SizedBox(height: 12),
                Row(
                  children: <Widget>[
                    FilledButton(
                      onPressed: _busy ? null : _trace,
                      child: Text(_busy ? 'Tracing…' : 'Trace'),
                    ),
                    const SizedBox(width: 12),
                    if (_errors['request'] != null)
                      Expanded(
                        child: Text(_errors['request']!,
                            style: TextStyle(color: palette.errorText)),
                      ),
                  ],
                ),
              ],
              if (_report != null) ..._reportViews(context, _report!),
            ],
          ),
        ),
      ],
    );
  }

  List<Widget> _reportViews(BuildContext context, Report report) {
    final palette = AppTheme.of(context);
    return <Widget>[
      const SizedBox(height: 20),
      Card(
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(
                report.complete
                    ? 'The answer is complete'
                    : 'The answer is incomplete',
                style: TextStyle(
                  fontWeight: FontWeight.w700,
                  color: report.complete ? palette.onSurface : palette.hidingText,
                ),
              ),
              const SizedBox(height: 4),
              Text(
                report.complete
                    ? 'Nothing in this workbook was left unread and no chain was cut.'
                    : '${report.hiddenCount} construct(s) this app would not follow '
                        'sit on cells that are not in the answer. If what any of them '
                        'reads points at your selection, that cell and everything '
                        'downstream of it is missing from the list below.',
              ),
              const SizedBox(height: 8),
              Text(
                '${report.downstream.length} downstream over ${report.sheetCount} '
                'sheet(s) and ${report.formulaCount} formula(s); '
                '${report.terminals.length} end point(s); '
                '${report.unfollowed.length} not followed',
                style: figureStyle,
              ),
              if (report.depthCapped)
                Padding(
                  padding: const EdgeInsets.only(top: 6),
                  child: Text(
                    'The chain was still growing at step ${report.depthCap}, which '
                    'is where this trace stops.',
                    style: TextStyle(color: palette.adjustedText),
                  ),
                ),
              if (report.truncated)
                Padding(
                  padding: const EdgeInsets.only(top: 6),
                  child: Text(
                    'The list stops at ${report.truncatedAt} findings, so it is not '
                    'the whole list.',
                    style: TextStyle(color: palette.adjustedText),
                  ),
                ),
            ],
          ),
        ),
      ),
      FindingSection(
        title: 'Chains this trace could not follow',
        note: 'First, on purpose: a chain that is quietly incomplete is worse '
            'than no chain.',
        emptyMessage: 'Nothing: every construct in this workbook was read.',
        findings: report.unfollowed,
      ),
      FindingSection(
        title: 'Formulas downstream of the selection',
        emptyMessage: 'Nothing: no formula in this workbook reads those cells.',
        findings: report.downstream,
      ),
      FindingSection(
        title: 'What sits at the end of the chain',
        emptyMessage: 'Nothing: no chart, pivot source, print area, workbook '
            'name, validation rule, conditional format or table covers a cell '
            'this trace reached.',
        findings: report.terminals,
      ),
      const SizedBox(height: 24),
      Text('Keep this trace', style: Theme.of(context).textTheme.titleMedium),
      const SizedBox(height: 4),
      Text(
        'Saving keeps the answer and the words it was produced under. Editing a '
        'construct later changes what the next trace says, never what this one '
        'said.',
        style: TextStyle(color: palette.mutedText),
      ),
      const SizedBox(height: 8),
      TextField(
        controller: _reference,
        decoration: InputDecoration(
          labelText: 'Reference',
          helperText: '$sampleReferencePrefix is reserved for the made-up ones',
          errorText: _errors['reference'],
        ),
      ),
      const SizedBox(height: 8),
      TextField(
        controller: _title,
        decoration: InputDecoration(
          labelText: 'What you are about to change',
          errorText: _errors['title'],
        ),
      ),
      const SizedBox(height: 8),
      Row(
        children: <Widget>[
          FilledButton(
            onPressed: _saving ? null : _save,
            child: Text(_saving ? 'Keeping…' : 'Keep it'),
          ),
          const SizedBox(width: 12),
          if (_saved != null)
            Text('Kept as $_saved', style: TextStyle(color: palette.mutedText)),
        ],
      ),
    ];
  }
}
