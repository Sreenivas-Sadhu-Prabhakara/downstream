import 'package:downstream_app/data/demo_api_client.dart';
import 'package:downstream_app/main.dart';
import 'package:downstream_app/screens/construct_book_screen.dart';
import 'package:downstream_app/screens/trace_screen.dart';
import 'package:downstream_app/screens/traces_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'support/harness.dart';

/// The whole app, end to end against the in-memory adapter: the three screens
/// exist, switching between them keeps a half-typed selection, and switching a
/// construct off in the book reaches the trace rather than leaving a stale
/// answer behind it.
void main() {
  testWidgets('the app opens on the trace screen', (tester) async {
    useTallSurface(tester);
    await tester.pumpWidget(DownstreamApp(client: DemoApiClient()));
    await tester.pumpAndSettle();

    expect(find.byType(TraceScreen), findsOneWidget);
    expect(find.text('What is downstream of these cells?'), findsOneWidget);
  });

  testWidgets('each destination reaches its screen', (tester) async {
    useTallSurface(tester);
    await tester.pumpWidget(DownstreamApp(client: DemoApiClient()));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Construct book'));
    await tester.pumpAndSettle();
    expect(find.byType(ConstructBookScreen), findsOneWidget);

    await tester.tap(find.text('Kept traces'));
    await tester.pumpAndSettle();
    expect(find.byType(TracesScreen), findsOneWidget);
  });

  testWidgets('a half-typed selection survives a trip to the construct book',
      (tester) async {
    useTallSurface(tester);
    await tester.pumpWidget(DownstreamApp(client: DemoApiClient()));
    await tester.pumpAndSettle();

    await tester.enterText(
        find.widgetWithText(TextField, 'Cells you are about to change'),
        'Model!A2');

    await tester.tap(find.text('Construct book'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Trace').last);
    await tester.pumpAndSettle();

    expect(find.text('Model!A2'), findsOneWidget);
  });

  testWidgets('switching a construct off stops its findings on the next trace',
      (tester) async {
    // A whole report is a long page: thirteen constructs that were not
    // followed, thirteen steps and eight end points, each with the sentence
    // saying what it leaves open. A list only builds what fits, so the surface
    // has to be tall enough to hold the end points at the bottom of it.
    useTallSurface(tester, size: const Size(1400, 24000));
    await tester.pumpWidget(DownstreamApp(client: DemoApiClient()));
    await tester.pumpAndSettle();

    await tester.tap(find.widgetWithText(FilledButton, 'Trace'));
    await tester.pumpAndSettle();
    expect(find.text('CHART-SERIES'), findsWidgets);

    await tester.tap(find.text('Construct book'));
    await tester.pumpAndSettle();
    final card = find.ancestor(
      of: find.text('CHART-SERIES'),
      matching: find.byType(Card),
    );
    await tester.tap(find.descendant(of: card, matching: find.byType(Switch)));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Trace').last);
    await tester.pumpAndSettle();
    // The report on screen was produced under a corpus that has since moved, so
    // it is cleared rather than left standing.
    expect(find.text('CHART-SERIES'), findsNothing);

    await tester.tap(find.widgetWithText(FilledButton, 'Trace'));
    await tester.pumpAndSettle();
    expect(find.text('CHART-SERIES'), findsNothing);
    // And the chain itself is untouched: switching a row off changes what is
    // reported, never what reads what.
    expect(find.text('Inputs!D4'), findsOneWidget);
  });
}
