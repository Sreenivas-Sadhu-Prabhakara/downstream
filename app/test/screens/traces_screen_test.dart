import 'package:downstream_app/data/demo_api_client.dart';
import 'package:downstream_app/screens/traces_screen.dart';
import 'package:downstream_app/widgets/provenance_chip.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/harness.dart';

void main() {
  Widget screen() => harness(TracesScreen(
        client: DemoApiClient(),
        tracesRevision: 0,
      ));

  testWidgets('every sample trace is marked as a sample', (tester) async {
    useTallSurface(tester);
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    expect(find.byType(SampleDataBanner), findsOneWidget);
    expect(find.text('SAMPLE'), findsNWidgets(2));
    expect(find.textContaining('DEMO-0001'), findsOneWidget);
  });

  testWidgets('a kept trace says whether its answer was complete',
      (tester) async {
    useTallSurface(tester);
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    expect(find.textContaining('could be hiding a chain'), findsWidgets);
  });

  testWidgets('opening a trace shows the three outputs in their fixed order',
      (tester) async {
    useTallSurface(tester, size: const Size(1400, 24000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    await tester.tap(find.textContaining('everything downstream of one input cell'));
    await tester.pumpAndSettle();

    final unfollowed = tester.getTopLeft(
        find.textContaining('Chains this trace could not follow').first);
    final downstream = tester.getTopLeft(
        find.textContaining('Formulas downstream of the selection').first);
    final terminals = tester
        .getTopLeft(find.textContaining('What sits at the end of the chain').first);
    expect(unfollowed.dy, lessThan(downstream.dy));
    expect(downstream.dy, lessThan(terminals.dy));

    // And the evidence is on screen: a finding that quotes nothing from the
    // file is a finding nobody can check.
    expect(find.text('Table1[Amount]'), findsOneWidget);
  });
}
