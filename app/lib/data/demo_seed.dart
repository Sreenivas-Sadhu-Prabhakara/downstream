import '../domain/closure.dart';

/// The sample workbook, as the Go reader read it.
///
/// The browser demonstration cannot open a workbook: unzipping a file and
/// walking its XML lives in the Go program, not in this page, and the page says
/// so rather than pretending otherwise. What it carries instead is this — the
/// graph the Go reader produced from db/seed/demo.sql's workbook, written out
/// cell by cell.
///
/// Nothing here is typed by hand. It is generated from backend/domain's own
/// reader, and app/test/domain/closure_test.dart holds the Dart trace over this
/// graph to the findings db/seed/demo.sql stores, so the page and the product
/// cannot drift apart about what is downstream of what.

/// One of the traces the demonstration opens with.
class SampleTrace {
  const SampleTrace({
    required this.reference,
    required this.title,
    required this.tracedOn,
    required this.selection,
  });

  final String reference;
  final String title;
  final String tracedOn;
  final String selection;
}

const Graph sampleGraph = Graph(
  workbookName: 'sample-model.xlsx',
  sheets: <GraphSheet>[
    GraphSheet(index: 0, name: 'Inputs', part: 'xl/worksheets/sheet1.xml'),
    GraphSheet(index: 1, name: 'Model', part: 'xl/worksheets/sheet2.xml'),
    GraphSheet(index: 2, name: 'Summary', part: 'xl/worksheets/sheet3.xml'),
  ],
  cells: <GraphCell>[
    GraphCell(sheet: 0, row: 4, col: 4, text: 'C4*2',
        construct: 'CELL-FORMULA',
        precedents: <Ref>[Ref(0, 4, 3, 4, 3)]),
    GraphCell(sheet: 0, row: 4, col: 5, text: '\$C\$4*2',
        construct: 'SHARED-MASTER',
        precedents: <Ref>[Ref(0, 4, 3, 4, 3)]),
    GraphCell(sheet: 0, row: 4, col: 6, text: 'INDIRECT("Inputs!C"&4)',
        construct: 'CELL-FORMULA', incomplete: true,
        precedents: <Ref>[]),
    GraphCell(sheet: 0, row: 4, col: 7, text: 'OFFSET(\$C\$4,0,0)',
        construct: 'CELL-FORMULA', incomplete: true,
        precedents: <Ref>[Ref(0, 4, 3, 4, 3)]),
    GraphCell(sheet: 0, row: 4, col: 11, text: '[1]Prices!\$A\$1',
        construct: 'CELL-FORMULA', incomplete: true,
        precedents: <Ref>[]),
    GraphCell(sheet: 0, row: 4, col: 12, text: 'Inputs:Summary!A1',
        construct: 'CELL-FORMULA', incomplete: true,
        precedents: <Ref>[]),
    GraphCell(sheet: 0, row: 4, col: 13, text: 'SUM(Table1[Amount])',
        construct: 'CELL-FORMULA', incomplete: true,
        precedents: <Ref>[]),
    GraphCell(sheet: 0, row: 4, col: 14, text: 'SUM(Q4#)',
        construct: 'CELL-FORMULA', incomplete: true,
        precedents: <Ref>[Ref(0, 4, 17, 4, 17)]),
    GraphCell(sheet: 0, row: 4, col: 15, text: '_xlfn.LET(x,1,x*2)',
        construct: 'CELL-FORMULA', incomplete: true,
        precedents: <Ref>[]),
    GraphCell(sheet: 0, row: 4, col: 16, text: '_xlfn.LAMBDA(a,a*2)(1)',
        construct: 'CELL-FORMULA', incomplete: true,
        precedents: <Ref>[]),
    GraphCell(sheet: 0, row: 4, col: 18, text: 'BaseInput+1',
        construct: 'CELL-FORMULA',
        precedents: <Ref>[Ref(0, 4, 3, 4, 3)]),
    GraphCell(sheet: 0, row: 4, col: 19, text: 'GrowthGuess',
        construct: 'CELL-FORMULA', incomplete: true,
        precedents: <Ref>[]),
    GraphCell(sheet: 0, row: 5, col: 4, text: 'D4+1',
        construct: 'CELL-FORMULA',
        precedents: <Ref>[Ref(0, 4, 4, 4, 4)]),
    GraphCell(sheet: 0, row: 5, col: 5, text: '\$C\$4*2',
        construct: 'SHARED-SIBLING', derived: true, masterRow: 4, masterCol: 5,
        precedents: <Ref>[Ref(0, 4, 3, 4, 3)]),
    GraphCell(sheet: 0, row: 6, col: 5, text: '\$C\$4*2',
        construct: 'SHARED-SIBLING', derived: true, masterRow: 4, masterCol: 5,
        precedents: <Ref>[Ref(0, 4, 3, 4, 3)]),
    GraphCell(sheet: 0, row: 7, col: 5, text: '\$C\$4*2',
        construct: 'SHARED-SIBLING', derived: true, masterRow: 4, masterCol: 5,
        precedents: <Ref>[Ref(0, 4, 3, 4, 3)]),
    GraphCell(sheet: 1, row: 2, col: 1, text: 'Inputs!C4+Inputs!D4',
        construct: 'CELL-FORMULA',
        precedents: <Ref>[Ref(0, 4, 3, 4, 3), Ref(0, 4, 4, 4, 4)]),
    GraphCell(sheet: 1, row: 3, col: 1, text: 'SUM(Inputs!C:C)',
        construct: 'CELL-FORMULA',
        precedents: <Ref>[Ref(0, 1, 3, maxRow, 3)]),
    GraphCell(sheet: 1, row: 4, col: 1, text: 'A2*2',
        construct: 'CELL-FORMULA',
        precedents: <Ref>[Ref(1, 2, 1, 2, 1)]),
    GraphCell(sheet: 1, row: 5, col: 1, text: 'IF(Inputs!C4<100,1,0)',
        construct: 'CELL-FORMULA',
        precedents: <Ref>[Ref(0, 4, 3, 4, 3)]),
    GraphCell(sheet: 2, row: 2, col: 2, text: 'Model!A2*3',
        construct: 'CELL-FORMULA',
        precedents: <Ref>[Ref(1, 2, 1, 2, 1)]),
  ],
  terminals: <GraphTerminal>[
    GraphTerminal(code: 'CHART-SERIES', name: 'series in chart1.xml',
        part: 'xl/charts/chart1.xml', evidence: 'Summary!\$B\$2:\$B\$5',
        ref: Ref(2, 2, 2, 5, 2)),
    GraphTerminal(code: 'CONDITIONAL-FORMAT', name: 'conditional format on Model',
        part: 'xl/worksheets/sheet2.xml', evidence: 'sqref="A2:A5"',
        ref: Ref(1, 2, 1, 5, 1)),
    GraphTerminal(code: 'DATA-VALIDATION', name: 'validation rule on Model',
        part: 'xl/worksheets/sheet2.xml', evidence: 'sqref="A2"',
        ref: Ref(1, 2, 1, 2, 1)),
    GraphTerminal(code: 'NAME-RANGE-TARGET', name: 'BaseInput',
        part: 'xl/workbook.xml', evidence: 'Inputs!\$C\$4',
        ref: Ref(0, 4, 3, 4, 3)),
    GraphTerminal(code: 'PIVOT-SOURCE', name: 'pivot source in pivotCacheDefinition1.xml',
        part: 'xl/pivotCache/pivotCacheDefinition1.xml', evidence: 'ref="A1:D20" sheet="Model"',
        ref: Ref(1, 1, 1, 20, 4)),
    GraphTerminal(code: 'PRINT-AREA', name: '_xlnm.Print_Area on Summary',
        part: 'xl/workbook.xml', evidence: 'Summary!\$A\$1:\$D\$10',
        ref: Ref(2, 1, 1, 10, 4)),
    GraphTerminal(code: 'PRINT-TITLES', name: '_xlnm.Print_Titles on Model',
        part: 'xl/workbook.xml', evidence: 'Model!\$A:\$A',
        ref: Ref(1, 1, 1, maxRow, 1)),
    GraphTerminal(code: 'TABLE-RANGE', name: 'Table1',
        part: 'xl/tables/table1.xml', evidence: 'ref="A2:B6"',
        ref: Ref(1, 2, 1, 6, 2)),
  ],
  declines: <GraphDecline>[
    GraphDecline(code: 'EXTERNAL-LINK-PART', sheet: -1, row: 0, col: 0,
        part: 'xl/externalLinks/externalLink1.xml', evidence: 'xl/externalLinks/externalLink1.xml'),
    GraphDecline(code: 'NAME-FORMULA', sheet: -1, row: 0, col: 0,
        part: 'xl/workbook.xml', evidence: 'Inputs!\$C\$4*1.1',
        detail: 'the name GrowthGuess is defined by an expression, not by a range'),
    GraphDecline(code: 'INDIRECT', sheet: 0, row: 4, col: 6,
        part: 'xl/worksheets/sheet1.xml', evidence: 'INDIRECT('),
    GraphDecline(code: 'OFFSET', sheet: 0, row: 4, col: 7,
        part: 'xl/worksheets/sheet1.xml', evidence: 'OFFSET('),
    GraphDecline(code: 'ARRAY-FORMULA', sheet: 0, row: 4, col: 8,
        part: 'xl/worksheets/sheet1.xml', evidence: 'SUM(\$C\$4:\$C\$6)',
        detail: 'entered over the block H4:H6'),
    GraphDecline(code: 'DATA-TABLE-FORMULA', sheet: 0, row: 4, col: 9,
        part: 'xl/worksheets/sheet1.xml', evidence: 'I4'),
    GraphDecline(code: 'EXTERNAL-REF', sheet: 0, row: 4, col: 11,
        part: 'xl/worksheets/sheet1.xml', evidence: '[1]Prices!\$A\$1'),
    GraphDecline(code: 'THREE-D-REF', sheet: 0, row: 4, col: 12,
        part: 'xl/worksheets/sheet1.xml', evidence: 'Inputs:Summary!A1'),
    GraphDecline(code: 'TABLE-REF', sheet: 0, row: 4, col: 13,
        part: 'xl/worksheets/sheet1.xml', evidence: 'Table1[Amount]'),
    GraphDecline(code: 'SPILL-REF', sheet: 0, row: 4, col: 14,
        part: 'xl/worksheets/sheet1.xml', evidence: 'Q4#'),
    GraphDecline(code: 'LET-FORMULA', sheet: 0, row: 4, col: 15,
        part: 'xl/worksheets/sheet1.xml', evidence: '_xlfn.LET('),
    GraphDecline(code: 'LAMBDA-FORMULA', sheet: 0, row: 4, col: 16,
        part: 'xl/worksheets/sheet1.xml', evidence: '_xlfn.LAMBDA('),
    GraphDecline(code: 'NAME-FORMULA', sheet: 0, row: 4, col: 19,
        part: 'xl/worksheets/sheet1.xml', evidence: 'GrowthGuess'),
  ],
);

/// The selections the shipped sample traces were made from.
///
/// They are the same two selections db/seed/demo.sql stores, so the browser
/// demonstration opens on the same answer the product produces.
const List<SampleTrace> sampleTraces = <SampleTrace>[
  SampleTrace(reference: 'DEMO-0001', title: 'Sample: everything downstream of one input cell',
      tracedOn: '2026-02-12', selection: 'Inputs!C4'),
  SampleTrace(reference: 'DEMO-0002', title: 'Sample: a cell no formula reads',
      tracedOn: '2026-02-11', selection: 'Summary!D9'),
];
