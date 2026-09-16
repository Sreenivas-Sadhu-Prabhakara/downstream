import 'package:downstream_app/data/demo_api_client.dart';
import 'package:downstream_app/domain/models.dart';
import 'package:downstream_app/screens/construct_book_screen.dart';
import 'package:downstream_app/widgets/provenance_chip.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/harness.dart';

void main() {
  Widget screen() => harness(ConstructBookScreen(
        client: DemoApiClient(),
        onChanged: () {},
      ));

  testWidgets('every shipped row is marked as a default and says so in words',
      (tester) async {
    useTallSurface(tester, size: const Size(1400, 40000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    expect(find.text(ProvenanceChip.defaultLabel), findsWidgets);
    expect(find.text(ProvenanceChip.ownLabel), findsNothing);
    expect(find.text(ProvenanceChip.defaultExplanation), findsWidgets);
    // Every row says it, and so does the heading: an uncited default that is
    // not labelled as one is a guess a reader can mistake for research.
    expect(find.textContaining('nothing here is quoted from a specification'),
        findsWidgets);
  });

  testWidgets('every row says what it leaves open', (tester) async {
    useTallSurface(tester, size: const Size(1400, 40000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    final rows = find.textContaining('Leaves open:');
    expect(tester.widgetList(rows).length, ConstructCodes.all.length);
  });

  testWidgets('a construct the chain runs through cannot be switched off',
      (tester) async {
    useTallSurface(tester, size: const Size(1400, 40000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    final followed = find.ancestor(
      of: find.text(ConstructCodes.cellFormula),
      matching: find.byType(Card),
    );
    expect(find.descendant(of: followed, matching: find.byType(Switch)),
        findsNothing);
    expect(find.descendant(of: followed, matching: find.text('always in use')),
        findsOneWidget);

    final declined = find.ancestor(
      of: find.text(ConstructCodes.indirect),
      matching: find.byType(Card),
    );
    expect(find.descendant(of: declined, matching: find.byType(Switch)),
        findsOneWidget);
  });

  testWidgets('editing a row marks it as the reader own wording', (tester) async {
    useTallSurface(tester, size: const Size(1400, 40000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    final card = find.ancestor(
      of: find.text(ConstructCodes.indirect),
      matching: find.byType(Card),
    );
    await tester.tap(
        find.descendant(of: card, matching: find.text('Change the wording')));
    await tester.pumpAndSettle();

    await tester.enterText(find.widgetWithText(TextField, 'What it leaves open'),
        'In our models this only ever points at the rate table.');
    await tester.tap(find.widgetWithText(FilledButton, 'Save'));
    await tester.pumpAndSettle();

    expect(find.text(ProvenanceChip.ownLabel), findsOneWidget);
    expect(
      find.textContaining('In our models this only ever points at the rate table.'),
      findsOneWidget,
    );
  });

  testWidgets('an edit that empties a required field is refused by the form',
      (tester) async {
    useTallSurface(tester, size: const Size(1400, 40000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    final card = find.ancestor(
      of: find.text(ConstructCodes.indirect),
      matching: find.byType(Card),
    );
    await tester.tap(
        find.descendant(of: card, matching: find.text('Change the wording')));
    await tester.pumpAndSettle();

    await tester.enterText(
        find.widgetWithText(TextField, 'What it leaves open'), '   ');
    await tester.tap(find.widgetWithText(FilledButton, 'Save'));
    await tester.pumpAndSettle();

    expect(find.textContaining('what it leaves open must be between'),
        findsOneWidget);
  });

  testWidgets('the four operational defaults are shown as defaults',
      (tester) async {
    useTallSurface(tester, size: const Size(1400, 40000));
    await tester.pumpWidget(screen());
    await tester.pumpAndSettle();

    expect(find.text('What the tracer will do'), findsOneWidget);
    expect(find.textContaining('drawn from nothing'), findsOneWidget);
    expect(find.text('Most steps the trace walks forward'), findsOneWidget);
  });
}
