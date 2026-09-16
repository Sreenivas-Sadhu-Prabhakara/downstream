import 'package:flutter/material.dart';

import '../data/api_client.dart';
import '../domain/models.dart';
import '../theme.dart';
import '../widgets/error_panel.dart';
import '../widgets/provenance_chip.dart';

/// The construct book: everything this app can meet inside a workbook, what it
/// does with each one, and what each one leaves a reader not knowing.
///
/// It is the product. The reader can notice a hundred things about a workbook,
/// but it reports only what this book carries a row for, so switching a row off
/// here stops the findings for it on the very next trace.
class ConstructBookScreen extends StatefulWidget {
  const ConstructBookScreen({
    required this.client,
    required this.onChanged,
    super.key,
  });

  final ApiClient client;
  final VoidCallback onChanged;

  @override
  State<ConstructBookScreen> createState() => _ConstructBookScreenState();
}

class _ConstructBookScreenState extends State<ConstructBookScreen> {
  List<Construct>? _constructs;
  List<Setting>? _settings;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final constructs = await widget.client.listConstructs(includeInactive: true);
      final settings = await widget.client.listSettings();
      if (!mounted) {
        return;
      }
      setState(() {
        _constructs = constructs;
        _settings = settings;
      });
    } on ApiException catch (e) {
      if (mounted) {
        setState(() => _error = e.toString());
      }
    }
  }

  Future<void> _toggle(Construct c, bool active) async {
    try {
      await widget.client.setConstructActive(c.code, active: active);
      widget.onChanged();
      await _load();
    } on ApiException catch (e) {
      if (!mounted) {
        return;
      }
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(e.toString())));
    }
  }

  Future<void> _edit(Construct c) async {
    final updated = await showDialog<ConstructUpdate>(
      context: context,
      builder: (context) => _EditConstructDialog(construct: c),
    );
    if (updated == null) {
      return;
    }
    try {
      await widget.client.updateConstruct(c.code, updated);
      widget.onChanged();
      await _load();
    } on ApiException catch (e) {
      if (!mounted) {
        return;
      }
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(e.toString())));
    }
  }

  Future<void> _editSetting(Setting s) async {
    final value = await showDialog<int>(
      context: context,
      builder: (context) => _EditSettingDialog(setting: s),
    );
    if (value == null) {
      return;
    }
    try {
      await widget.client.updateSetting(s.key, value);
      widget.onChanged();
      await _load();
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
    final palette = AppTheme.of(context);
    if (_error != null) {
      return ErrorPanel(message: _error!, onRetry: _load);
    }
    final constructs = _constructs;
    final settings = _settings;
    if (constructs == null || settings == null) {
      return const Center(child: CircularProgressIndicator());
    }

    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 16, 16, 32),
      children: <Widget>[
        Text('The construct book',
            style: Theme.of(context).textTheme.headlineSmall),
        const SizedBox(height: 4),
        Text(
          '${constructs.where((c) => c.active).length} of ${constructs.length} '
          'rows are in use. Every row is an editable default with no citation: '
          'nothing here is quoted from a specification and nothing claims to be. '
          'The only thing this app quotes is your own workbook.',
          style: TextStyle(color: palette.mutedText),
        ),
        const SizedBox(height: 12),
        for (final c in constructs) _ConstructCard(
          construct: c,
          onEdit: () => _edit(c),
          onToggle: (v) => _toggle(c, v),
        ),
        const SizedBox(height: 24),
        Text('What the tracer will do',
            style: Theme.of(context).textTheme.titleMedium),
        const SizedBox(height: 4),
        Text(
          'Four round numbers, chosen so a trace finishes and a report stays '
          'readable. They are drawn from nothing.',
          style: TextStyle(color: palette.mutedText),
        ),
        const SizedBox(height: 8),
        for (final s in settings)
          Card(
            child: ListTile(
              title: Text(s.label),
              subtitle: Row(
                children: <Widget>[
                  Text('${s.valueInt} ${s.unit}', style: figureStyle),
                  const SizedBox(width: 8),
                  ProvenanceChip(source: s.source),
                ],
              ),
              trailing: IconButton(
                icon: const Icon(Icons.edit_outlined),
                tooltip: 'Change ${s.label}',
                onPressed: () => _editSetting(s),
              ),
            ),
          ),
      ],
    );
  }
}

class _ConstructCard extends StatelessWidget {
  const _ConstructCard({
    required this.construct,
    required this.onEdit,
    required this.onToggle,
  });

  final Construct construct;
  final VoidCallback onEdit;
  final ValueChanged<bool> onToggle;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Wrap(
              spacing: 8,
              runSpacing: 6,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: <Widget>[
                Text(construct.code,
                    style: TextStyle(
                        color: palette.primary, fontWeight: FontWeight.w700)),
                Text(construct.disposition.label,
                    style: TextStyle(color: palette.mutedText)),
                ProvenanceChip(source: construct.source),
                if (!construct.active)
                  Text('switched off',
                      style: TextStyle(
                          color: palette.adjustedText,
                          fontWeight: FontWeight.w600)),
              ],
            ),
            const SizedBox(height: 6),
            Text(construct.title),
            const SizedBox(height: 6),
            Text('Costs: ${construct.tier.label}',
                style: TextStyle(color: palette.mutedText)),
            const SizedBox(height: 6),
            Text('Leaves open: ${construct.leavesOpen}'),
            const SizedBox(height: 4),
            Text('By hand: ${construct.guidance}',
                style: TextStyle(color: palette.mutedText)),
            if (construct.source.isDefault)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Text(
                  ProvenanceChip.defaultExplanation,
                  style: TextStyle(color: palette.mutedText, fontSize: 12),
                ),
              ),
            const SizedBox(height: 4),
            Row(
              children: <Widget>[
                TextButton.icon(
                  onPressed: onEdit,
                  icon: const Icon(Icons.edit_outlined, size: 18),
                  label: const Text('Change the wording'),
                ),
                const Spacer(),
                if (construct.switchable)
                  Switch(
                    value: construct.active,
                    onChanged: onToggle,
                  )
                else
                  Tooltip(
                    message: 'A construct the chain runs through cannot be '
                        'switched off: a cell is downstream of your selection or '
                        'it is not.',
                    child: Text('always in use',
                        style: TextStyle(color: palette.mutedText)),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _EditConstructDialog extends StatefulWidget {
  const _EditConstructDialog({required this.construct});

  final Construct construct;

  @override
  State<_EditConstructDialog> createState() => _EditConstructDialogState();
}

class _EditConstructDialogState extends State<_EditConstructDialog> {
  late final TextEditingController _title =
      TextEditingController(text: widget.construct.title);
  late final TextEditingController _leavesOpen =
      TextEditingController(text: widget.construct.leavesOpen);
  late final TextEditingController _guidance =
      TextEditingController(text: widget.construct.guidance);
  late int _tier = widget.construct.tier.value;
  Map<String, String> _errors = <String, String>{};

  @override
  void dispose() {
    _title.dispose();
    _leavesOpen.dispose();
    _guidance.dispose();
    super.dispose();
  }

  void _submit() {
    final update = ConstructUpdate(
      title: _title.text,
      tier: Tier(_tier),
      leavesOpen: _leavesOpen.text,
      guidance: _guidance.text,
    );
    final errors = update.validate();
    if (errors.isNotEmpty) {
      setState(() => _errors = errors);
      return;
    }
    Navigator.of(context).pop(update);
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text(widget.construct.code),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text(
              'What this app does with it — ${widget.construct.disposition.label} '
              '— is not editable: it is a fact about what the reader can follow, '
              'not a preference.',
              style: TextStyle(color: AppTheme.of(context).mutedText),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _title,
              decoration: InputDecoration(
                  labelText: 'What it is', errorText: _errors['title']),
              maxLines: 2,
            ),
            const SizedBox(height: 8),
            DropdownButtonFormField<int>(
              initialValue: _tier,
              decoration: InputDecoration(
                  labelText: 'What it costs the answer',
                  errorText: _errors['tier']),
              items: <DropdownMenuItem<int>>[
                for (var t = Tier.lowest; t <= Tier.highest; t++)
                  DropdownMenuItem<int>(value: t, child: Text('$t — ${Tier(t).label}')),
              ],
              onChanged: (v) => setState(() => _tier = v ?? _tier),
            ),
            const SizedBox(height: 8),
            TextField(
              controller: _leavesOpen,
              decoration: InputDecoration(
                  labelText: 'What it leaves open',
                  errorText: _errors['leavesOpen']),
              maxLines: 4,
            ),
            const SizedBox(height: 8),
            TextField(
              controller: _guidance,
              decoration: InputDecoration(
                  labelText: 'What to do about it by hand',
                  errorText: _errors['guidance']),
              maxLines: 3,
            ),
          ],
        ),
      ),
      actions: <Widget>[
        TextButton(
            onPressed: () => Navigator.of(context).pop(), child: const Text('Cancel')),
        FilledButton(onPressed: _submit, child: const Text('Save')),
      ],
    );
  }
}

class _EditSettingDialog extends StatefulWidget {
  const _EditSettingDialog({required this.setting});

  final Setting setting;

  @override
  State<_EditSettingDialog> createState() => _EditSettingDialogState();
}

class _EditSettingDialogState extends State<_EditSettingDialog> {
  late final TextEditingController _value =
      TextEditingController(text: '${widget.setting.valueInt}');
  String? _error;

  @override
  void dispose() {
    _value.dispose();
    super.dispose();
  }

  void _submit() {
    final parsed = int.tryParse(_value.text.trim());
    if (parsed == null || parsed <= 0) {
      setState(() => _error = 'the value must be a whole number greater than zero');
      return;
    }
    Navigator.of(context).pop(parsed);
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text(widget.setting.label),
      content: TextField(
        controller: _value,
        keyboardType: TextInputType.number,
        decoration: InputDecoration(
          labelText: widget.setting.unit,
          helperText: 'an editable default, drawn from nothing',
          errorText: _error,
        ),
      ),
      actions: <Widget>[
        TextButton(
            onPressed: () => Navigator.of(context).pop(), child: const Text('Cancel')),
        FilledButton(onPressed: _submit, child: const Text('Save')),
      ],
    );
  }
}
