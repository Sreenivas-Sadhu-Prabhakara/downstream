import 'package:downstream_app/data/api_client.dart';
import 'package:downstream_app/data/demo_api_client.dart';
import 'package:downstream_app/domain/models.dart';
import 'package:flutter_test/flutter_test.dart';

/// The in-memory adapter the published page runs on.
///
/// What matters here is that it refuses exactly what the service refuses. A
/// demonstration that accepts something the product rejects teaches a visitor
/// something untrue about the app.
void main() {
  test('it says it cannot open a workbook of your own', () {
    expect(DemoApiClient().canOpenAWorkbook, isFalse);
  });

  test('it opens with the two sample traces, newest first', () async {
    final traces = await DemoApiClient().listTraces();
    expect(traces.length, 2);
    expect(traces.first.reference, 'DEMO-0001');
    expect(traces.every((t) => t.isSample), isTrue);
    expect(traces.every((t) => t.source == Source.user), isTrue,
        reason: 'a sample trace stands for somebody own entry, not a shipped default');
  });

  test('a real trace cannot wear the sample marker', () async {
    final client = DemoApiClient();
    await expectLater(
      client.createTraceFrom(
        fromTraceId: 1,
        reference: '${sampleReferencePrefix}9999',
        title: 'Mine',
        selection: 'Inputs!C4',
        tracedOn: '2026-03-02',
      ),
      throwsA(isA<ApiException>()
          .having((e) => e.forField('reference'), 'reference', isNotNull)),
    );
  });

  test('a duplicate reference is refused', () async {
    final client = DemoApiClient();
    await client.createTraceFrom(
      fromTraceId: 1,
      reference: 'MINE-1',
      title: 'Mine',
      selection: 'Inputs!C4',
      tracedOn: '2026-03-02',
    );
    await expectLater(
      client.createTraceFrom(
        fromTraceId: 1,
        reference: 'MINE-1',
        title: 'Mine again',
        selection: 'Inputs!C4',
        tracedOn: '2026-03-02',
      ),
      throwsA(isA<ApiException>()
          .having((e) => e.forField('reference'), 'reference', isNotNull)),
    );
  });

  test('a construct the chain runs through cannot be switched off', () async {
    final client = DemoApiClient();
    await expectLater(
      client.setConstructActive(ConstructCodes.cellFormula, active: false),
      throwsA(isA<ApiException>()
          .having((e) => e.forField('active'), 'active', isNotNull)),
    );
    final switched =
        await client.setConstructActive(ConstructCodes.chartSeries, active: false);
    expect(switched.active, isFalse);
    expect(switched.source, Source.user);
  });

  test('an edit marks the row as the reader own, permanently', () async {
    final client = DemoApiClient();
    final before = (await client.listConstructs())
        .firstWhere((c) => c.code == ConstructCodes.indirect);
    expect(before.source, Source.seed);

    final after = await client.updateConstruct(
      ConstructCodes.indirect,
      const ConstructUpdate(
        title: 'INDIRECT, which we do not allow',
        tier: Tier.chainCut,
        leavesOpen: 'Everything.',
        guidance: 'Rewrite the formula.',
      ),
    );
    expect(after.source, Source.user);
    expect(after.title, 'INDIRECT, which we do not allow');
    // The disposition is not editable and is unchanged by a write.
    expect(after.disposition, before.disposition);
  });

  test('a setting value the app could not honour is refused', () async {
    final client = DemoApiClient();
    for (final bad in <int>[0, -1, 5000000]) {
      await expectLater(
        client.updateSetting(SettingKeys.maxWorkbookBytes, bad),
        throwsA(isA<ApiException>()
            .having((e) => e.forField('valueInt'), 'valueInt', isNotNull)),
      );
    }
    final ok = await client.updateSetting(SettingKeys.maxDepth, 5);
    expect(ok.valueInt, 5);
    expect(ok.source, Source.user);
  });

  test('a selection that does not read is refused against its own field',
      () async {
    await expectLater(
      DemoApiClient().retrace(1, 'Ledger!A1'),
      throwsA(isA<ApiException>()
          .having((e) => e.forField('selection'), 'selection', isNotNull)),
    );
  });

  test('switching a construct off changes what the sample trace reports',
      () async {
    final client = DemoApiClient();
    final before = await client.getTrace(1);
    expect(
      before.findings.any((f) => f.constructCode == ConstructCodes.chartSeries),
      isTrue,
    );

    await client.setConstructActive(ConstructCodes.chartSeries, active: false);
    final after = await client.getTrace(1);
    expect(
      after.findings.any((f) => f.constructCode == ConstructCodes.chartSeries),
      isFalse,
    );
    // And the chain is the same length: switching a row off changes what is
    // reported, never what reads what.
    expect(
      after.findings.where((f) => f.kind == FindingKind.downstream).length,
      before.findings.where((f) => f.kind == FindingKind.downstream).length,
    );
  });
}
