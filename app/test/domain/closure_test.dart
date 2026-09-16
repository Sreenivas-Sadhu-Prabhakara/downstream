import 'package:downstream_app/data/demo_seed.dart';
import 'package:downstream_app/data/reference_seed.dart';
import 'package:downstream_app/domain/closure.dart';
import 'package:downstream_app/domain/models.dart';
import 'package:flutter_test/flutter_test.dart';

/// The Dart tracer, over the graph the Go reader produced.
///
/// app/test/data/seed_parity_test.dart already holds this to the findings
/// db/seed/demo.sql stores, finding for finding. These are the cases either side
/// of that: the rules the tracer has to get right, and the degenerate inputs
/// that must render a neutral state rather than a verdict.
void main() {
  final corpus = <String, Construct>{
    for (final c in referenceConstructs) c.code: c,
  };
  final settings = TraceSettings.from(referenceSettings);

  Report trace(String selection, {Map<String, Construct>? using, TraceSettings? with_}) {
    final parsed = parseSelection(selection, sampleGraph);
    expect(parsed.selection, isNotNull, reason: '${parsed.errors}');
    return traceDownstream(
        sampleGraph, parsed.selection!, using ?? corpus, with_ ?? settings);
  }

  group('rectangles', () {
    test('a whole column contains the cells in it and no others', () {
      const column = Ref(0, 1, 3, maxRow, 3);
      expect(column.contains(4, 3), isTrue);
      expect(column.contains(999999, 3), isTrue);
      expect(column.contains(4, 4), isFalse);
      expect(column.wholeColumn, isTrue);
      expect(column.toString(), 'C:C');
    });

    test('rectangles on different sheets never overlap', () {
      expect(const Ref(0, 1, 1, 9, 9).overlaps(const Ref(1, 1, 1, 9, 9)), isFalse);
      expect(const Ref(0, 1, 1, 9, 9).overlaps(const Ref(0, 9, 9, 20, 20)), isTrue);
      expect(const Ref(0, 1, 1, 9, 9).overlaps(const Ref(0, 10, 10, 20, 20)), isFalse);
    });

    test('a cell address renders the way a spreadsheet writes it', () {
      expect(cellName(1, 1), 'A1');
      expect(cellName(12, 28), 'AB12');
      expect(cellName(maxRow, maxCol), 'XFD1048576');
      expect(columnNumber('XFE'), isNull);
      expect(columnNumber('A'), 1);
      expect(columnNumber('AA'), 27);
    });
  });

  group('a selection has to name a sheet of this workbook', () {
    for (final bad in <String>['', '   ', 'C4', 'Ledger!C4', 'Inputs!the top one']) {
      test('"$bad" is refused', () {
        final parsed = parseSelection(bad, sampleGraph);
        expect(parsed.selection, isNull);
        expect(parsed.errors['selection'], isNotNull);
      });
    }

    test('several ranges are read, quoted names included', () {
      final parsed = parseSelection("Inputs!C4, 'Model'!A2:A3", sampleGraph);
      expect(parsed.selection, isNotNull);
      expect(parsed.selection!.refs.length, 2);
      expect(parsed.selection!.refs[0], const Ref(0, 4, 3, 4, 3));
      expect(parsed.selection!.refs[1], const Ref(1, 2, 1, 3, 1));
    });

    test('a whole column and a whole row are both read', () {
      expect(parseSelection('Inputs!C:C', sampleGraph).selection!.refs.first,
          const Ref(0, 1, 3, maxRow, 3));
      expect(parseSelection('Inputs!4:4', sampleGraph).selection!.refs.first,
          const Ref(0, 4, 1, 4, maxCol));
    });
  });

  test('the sample trace finds the chain, the end points and the gaps', () {
    final report = trace('Inputs!C4');

    expect(
      report.downstream.map((f) => f.location).toList(),
      <String>[
        'Inputs!D4',
        'Inputs!E4',
        'Inputs!G4',
        'Inputs!R4',
        'Inputs!E5',
        'Inputs!E6',
        'Inputs!E7',
        'Model!A2',
        'Model!A3',
        'Model!A5',
        'Inputs!D5',
        'Model!A4',
        'Summary!B2',
      ],
    );
    expect(report.terminals.map((f) => f.constructCode).toList(), <String>[
      ConstructCodes.chartSeries,
      ConstructCodes.conditionalFormat,
      ConstructCodes.dataValidation,
      ConstructCodes.nameRangeTarget,
      ConstructCodes.pivotSource,
      ConstructCodes.printArea,
      ConstructCodes.printTitles,
      ConstructCodes.tableRange,
    ]);
    expect(report.unfollowed.length, 13);
    expect(report.hiddenCount, 12);
    expect(report.complete, isFalse);
  });

  test('the three shared siblings are in the chain, not just their master', () {
    final report = trace('Inputs!C4');
    final shared = report.downstream
        .where((f) => f.constructCode == ConstructCodes.sharedSibling)
        .toList();
    expect(shared.map((f) => f.location).toList(),
        <String>['Inputs!E5', 'Inputs!E6', 'Inputs!E7']);
    for (final f in shared) {
      expect(f.detail, contains('derived from the shared group'));
    }
  });

  test('a decline on a cell already in the answer is not hiding anything', () {
    final report = trace('Inputs!C4');
    final offset =
        report.unfollowed.firstWhere((f) => f.constructCode == ConstructCodes.offset);
    final indirect = report.unfollowed
        .firstWhere((f) => f.constructCode == ConstructCodes.indirect);
    expect(offset.hidden, isFalse);
    expect(indirect.hidden, isTrue);

    // And the ones that could be hiding a chain come first.
    var seenCovered = false;
    for (final f in report.unfollowed) {
      if (!f.hidden) {
        seenCovered = true;
        continue;
      }
      expect(seenCovered, isFalse,
          reason: '${f.location} is hiding a chain and is listed after one that is not');
    }
  });

  // Whether a cell is downstream is decided by what reads it, and the readers of
  // a named cell are found from the selection itself. So a construct this app
  // will not follow, sitting on a cell that was named, hides nothing — and the
  // report must not say that cell is not in the answer.
  test('a decline on a cell of the selection is not hiding anything', () {
    final report = trace('Inputs!G4');
    final offset =
        report.unfollowed.firstWhere((f) => f.constructCode == ConstructCodes.offset);
    expect(offset.cellRef, 'G4');
    expect(offset.hidden, isFalse);
    expect(offset.detail, contains('one of the cells you named'));
    expect(offset.detail, isNot(contains('this cell is not in the answer')));
  });

  test('a selection nothing reads produces an empty chain, not a verdict', () {
    final report = trace('Summary!D9');
    expect(report.downstream, isEmpty);
    expect(report.terminals.map((f) => f.constructCode).toList(),
        <String>[ConstructCodes.printArea]);
    expect(report.hiddenCount, report.unfollowed.length);
  });

  test('switching a construct off stops its findings and leaves the chain alone',
      () {
    final edited = <String, Construct>{
      for (final c in referenceConstructs)
        c.code: c.code == ConstructCodes.chartSeries ||
                c.code == ConstructCodes.indirect
            ? c.copyWith(active: false)
            : c,
    };
    final report = trace('Inputs!C4', using: edited);
    expect(report.terminals.where((f) => f.constructCode == ConstructCodes.chartSeries),
        isEmpty);
    expect(report.unfollowed.where((f) => f.constructCode == ConstructCodes.indirect),
        isEmpty);
    expect(report.downstream.length, 13);
  });

  test('the step limit is reported where the chain was still growing', () {
    final report = trace('Inputs!C4', with_: const TraceSettings(maxDepth: 1));
    expect(report.depthCapped, isTrue);
    final cut = report.unfollowed
        .where((f) => f.constructCode == ConstructCodes.depthCap)
        .toList();
    expect(cut.length, 3);
    expect(report.complete, isFalse);
  });

  test('the step limit is silent when the chain ended anyway', () {
    final report = trace('Inputs!C4', with_: const TraceSettings(maxDepth: 2));
    expect(report.depthCapped, isFalse);
  });

  test('findings are numbered across all three outputs in report order', () {
    final report = trace('Inputs!C4');
    final all = report.all;
    for (var i = 0; i < all.length; i++) {
      expect(all[i].findingNo, i + 1);
    }
    expect(report.unfollowed.first.findingNo, 1);
    expect(report.downstream.first.findingNo, report.unfollowed.length + 1);
    expect(report.terminals.first.findingNo,
        report.unfollowed.length + report.downstream.length + 1);
  });
}
