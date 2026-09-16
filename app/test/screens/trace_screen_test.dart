import 'package:downstream_app/data/demo_api_client.dart';
import 'package:downstream_app/screens/trace_screen.dart';
import 'package:downstream_app/widgets/finding_card.dart';
import 'package:downstream_app/widgets/provenance_chip.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/harness.dart';

void main() {
  Widget screen() => harness(TraceScreen(
        client: DemoApiClient(),
        corpusRevision: 0,
        onTraceSaved: () {},
      ));

  testWidgets('it says plainly that it cannot open a workbook of your own',
      (tester) async {
    useTallSurface(tester);
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    expect(
      find.textContaining('Opening a workbook of your own is the program'),
      findsOneWidget,
    );
  });

  testWidgets('the sample banner is up while the sample traces are',
      (tester) async {
    useTallSurface(tester);
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    expect(find.byType(SampleDataBanner), findsOneWidget);
    expect(find.textContaining('made up'), findsWidgets);
  });

  testWidgets('what could not be followed is the first section on the page',
      (tester) async {
    useTallSurface(tester, size: const Size(1400, 24000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Trace'));
    await tester.pumpAndSettle();

    final unfollowed = tester.getTopLeft(
        find.textContaining('Chains this trace could not follow').first);
    final downstream = tester.getTopLeft(
        find.textContaining('Formulas downstream of the selection').first);
    final terminals = tester
        .getTopLeft(find.textContaining('What sits at the end of the chain').first);

    expect(unfollowed.dy, lessThan(downstream.dy));
    expect(downstream.dy, lessThan(terminals.dy));
  });

  testWidgets('an incomplete answer says so before it lists anything',
      (tester) async {
    useTallSurface(tester, size: const Size(1400, 24000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Trace'));
    await tester.pumpAndSettle();

    expect(find.text('The answer is incomplete'), findsOneWidget);
    expect(
      find.textContaining('sit on cells that are not in the answer'),
      findsOneWidget,
    );
    // And the two kinds of decline are told apart on screen, not left to the
    // reader.
    expect(find.text(HidingChip.hidingLabel), findsWidgets);
    expect(find.text(HidingChip.coveredLabel), findsWidgets);
  });

  testWidgets('a selection naming no sheet is refused against its own field',
      (tester) async {
    useTallSurface(tester);
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    await tester.enterText(
        find.widgetWithText(TextField, 'Cells you are about to change'), 'C4');
    await tester.tap(find.widgetWithText(FilledButton, 'Trace'));
    await tester.pumpAndSettle();

    expect(find.textContaining('does not name cells on a sheet'), findsOneWidget);
  });

  testWidgets('a selection nothing reads renders a neutral state, not a verdict',
      (tester) async {
    useTallSurface(tester, size: const Size(1400, 12000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    await tester.enterText(
        find.widgetWithText(TextField, 'Cells you are about to change'),
        'Summary!D9');
    await tester.tap(find.widgetWithText(FilledButton, 'Trace'));
    await tester.pumpAndSettle();

    expect(
      find.text('Nothing: no formula in this workbook reads those cells.'),
      findsOneWidget,
    );
  });
}
