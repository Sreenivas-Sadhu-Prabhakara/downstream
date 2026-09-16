import '../domain/closure.dart';
import '../domain/models.dart';
import 'api_client.dart';
import 'demo_seed.dart';
import 'reference_seed.dart';

/// The browser demonstration's service: the whole app, in the page, with nothing
/// behind it.
///
/// It carries the same corpus as db/seed/reference.sql and the same two sample
/// traces as db/seed/demo.sql, and it answers a retrace with the Dart tracer in
/// app/lib/domain/closure.dart over the graph the Go reader produced. Edits live
/// as long as the tab does and are thrown away on reload, and the interface says
/// so.
///
/// What it cannot do is open a workbook of yours. Unzipping a file and walking
/// its XML is the Go program's job, and this page does not pretend otherwise:
/// [canOpenAWorkbook] is false here for the same reason it is false against the
/// real service, so the screens are identical either way.
class DemoApiClient implements ApiClient {
  DemoApiClient() {
    for (final c in referenceConstructs) {
      _constructs[c.code] = c;
    }
    for (final s in referenceSettings) {
      _settings[s.key] = s;
    }
    var id = 1;
    for (final sample in sampleTraces) {
      _traces.add(_build(id++, sample));
    }
  }

  final Map<String, Construct> _constructs = <String, Construct>{};
  final Map<String, Setting> _settings = <String, Setting>{};
  final List<Trace> _traces = <Trace>[];

  @override
  bool get canOpenAWorkbook => false;

  Map<String, Construct> get _corpus => _constructs;

  TraceSettings get _traceSettings =>
      TraceSettings.from(_settings.values.toList(growable: false));

  /// Runs the Dart tracer over the shipped graph.
  Report _run(String selection) {
    final parsed = parseSelection(selection, sampleGraph);
    if (parsed.selection == null) {
      throw ApiException(400, parsed.errors);
    }
    return traceDownstream(sampleGraph, parsed.selection!, _corpus, _traceSettings);
  }

  Trace _build(int id, SampleTrace sample) {
    final report = _run(sample.selection);
    return Trace(
      id: id,
      reference: sample.reference,
      title: sample.title,
      workbookName: sampleGraph.workbookName,
      tracedOn: sample.tracedOn,
      selection: sample.selection,
      sheetCount: report.sheetCount,
      formulaCount: report.formulaCount,
      downstreamCount: report.downstream.length,
      unfollowedCount: report.unfollowed.length,
      terminalCount: report.terminals.length,
      hiddenCount: report.hiddenCount,
      complete: report.complete,
      isSample: sample.reference.toUpperCase().startsWith(sampleReferencePrefix),
      source: Source.user,
      findings: report.all,
    );
  }

  @override
  Future<List<Construct>> listConstructs({bool includeInactive = false}) async {
    final rows = _constructs.values
        .where((c) => includeInactive || c.active)
        .toList(growable: false)
      ..sort((a, b) => a.code.compareTo(b.code));
    return rows;
  }

  @override
  Future<Construct> updateConstruct(String code, ConstructUpdate update) async {
    final existing = _constructs[code];
    if (existing == null) {
      throw ApiException(404, <String, String>{'request': 'not found'});
    }
    final errors = update.validate();
    if (errors.isNotEmpty) {
      throw ApiException(400, errors);
    }
    final updated = existing.copyWith(
      title: update.title.trim(),
      tier: update.tier,
      leavesOpen: update.leavesOpen.trim(),
      guidance: update.guidance.trim(),
      source: Source.user,
    );
    _constructs[code] = updated;
    _rebuildSamples();
    return updated;
  }

  @override
  Future<Construct> setConstructActive(String code, {required bool active}) async {
    final existing = _constructs[code];
    if (existing == null) {
      throw ApiException(404, <String, String>{'request': 'not found'});
    }
    if (!active && !existing.switchable) {
      throw ApiException(400, <String, String>{
        'active': 'a construct the chain runs through cannot be switched off: a '
            'cell is downstream of the selection or it is not, and hiding this row '
            'would leave the chain unexplained rather than shorter',
      });
    }
    final updated = existing.copyWith(active: active, source: Source.user);
    _constructs[code] = updated;
    _rebuildSamples();
    return updated;
  }

  @override
  Future<List<Setting>> listSettings() async {
    final rows = _settings.values.toList(growable: false)
      ..sort((a, b) => a.key.compareTo(b.key));
    return rows;
  }

  @override
  Future<Setting> updateSetting(String key, int valueInt) async {
    final existing = _settings[key];
    if (existing == null) {
      throw ApiException(404, <String, String>{'request': 'not found'});
    }
    final errors = _validateSettingValue(key, valueInt);
    if (errors.isNotEmpty) {
      throw ApiException(400, errors);
    }
    final updated = existing.copyWith(valueInt: valueInt, source: Source.user);
    _settings[key] = updated;
    _rebuildSamples();
    return updated;
  }

  /// The same bounds backend/domain enforces, so the demonstration refuses
  /// exactly what the product refuses.
  Map<String, String> _validateSettingValue(String key, int value) {
    if (value <= 0) {
      return <String, String>{'valueInt': 'the value must be greater than zero'};
    }
    final limit = switch (key) {
      SettingKeys.maxWorkbookBytes => 4000000,
      SettingKeys.maxFormulaCells => 2000000,
      SettingKeys.maxDepth => 500,
      SettingKeys.maxFindings => 100000,
      _ => 0,
    };
    if (limit > 0 && value > limit) {
      return <String, String>{'valueInt': 'the largest this can be is $limit'};
    }
    return <String, String>{};
  }

  @override
  Future<List<Trace>> listTraces({int limit = 0}) async {
    // Newest first, by the date it was traced and then by the order it was
    // saved — the same order the service's own query uses, so the two clients
    // put the same trace at the top of the list.
    final rows = _traces.toList()
      ..sort((a, b) {
        final byDate = b.tracedOn.compareTo(a.tracedOn);
        return byDate != 0 ? byDate : b.id.compareTo(a.id);
      });
    if (limit > 0 && rows.length > limit) {
      return rows.sublist(0, limit);
    }
    return rows;
  }

  @override
  Future<Trace> getTrace(int id) async {
    for (final t in _traces) {
      if (t.id == id) {
        return t;
      }
    }
    throw ApiException(404, <String, String>{'request': 'not found'});
  }

  @override
  Future<Report> retrace(int traceId, String selection) async {
    await getTrace(traceId);
    return _run(selection);
  }

  @override
  Future<Trace> createTraceFrom({
    required int fromTraceId,
    required String reference,
    required String title,
    required String selection,
    required String tracedOn,
  }) async {
    await getTrace(fromTraceId);
    final errors = <String, String>{};
    final ref = reference.trim();
    if (ref.isEmpty) {
      errors['reference'] = 'a reference is needed so the trace can be found again';
    } else if (ref.toUpperCase().startsWith(sampleReferencePrefix)) {
      errors['reference'] = 'a reference starting with $sampleReferencePrefix is '
          'reserved for the sample traces, which are made up';
    } else if (_traces.any((t) => t.reference == ref)) {
      errors['reference'] = 'a saved trace with this reference already exists';
    }
    if (title.trim().isEmpty) {
      errors['title'] = 'the title must be between 1 and 120 characters';
    }
    if (errors.isNotEmpty) {
      throw ApiException(400, errors);
    }

    final report = _run(selection);
    final trace = Trace(
      id: _traces.length + 1,
      reference: ref,
      title: title.trim(),
      workbookName: sampleGraph.workbookName,
      tracedOn: tracedOn,
      selection: selection.trim(),
      sheetCount: report.sheetCount,
      formulaCount: report.formulaCount,
      downstreamCount: report.downstream.length,
      unfollowedCount: report.unfollowed.length,
      terminalCount: report.terminals.length,
      hiddenCount: report.hiddenCount,
      complete: report.complete,
      isSample: false,
      source: Source.user,
      findings: report.all,
    );
    _traces.add(trace);
    return trace;
  }

  /// Re-derives the sample traces after a corpus or settings edit.
  ///
  /// A trace saved through the app keeps the words it was produced under, just
  /// as it does in the product; the two SHIPPED samples are re-derived instead,
  /// so that switching a construct off on this page visibly changes what the
  /// sample reports rather than leaving a stale answer on screen.
  void _rebuildSamples() {
    for (var i = 0; i < sampleTraces.length && i < _traces.length; i++) {
      _traces[i] = _build(_traces[i].id, sampleTraces[i]);
    }
  }
}
