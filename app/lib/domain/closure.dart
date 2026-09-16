/// The trace, in Dart.
///
/// This is the one deliberate duplication in the app. The browser demonstration
/// has no Go binary behind it, so the calculation it needs is here as well as in
/// backend/domain, and app/test/domain/closure_test.dart holds the two to the
/// same answers over the same fixtures.
///
/// It is only the calculation. Reading a workbook — unzipping it, walking its
/// XML, resolving shared formula groups — stays in the Go program, and the
/// demonstration says so plainly rather than pretending it can open a file.
/// What it carries instead is a graph the Go reader already produced.
library;

import 'models.dart';

/// The grid a worksheet offers, which is what a whole-column reference has to be
/// given bounds from.
const int maxRow = 1048576;
const int maxCol = 16384;

/// The sheet index of a reference whose sheet could not be resolved.
const int sheetUnknown = -1;

/// A rectangle of cells on one sheet, in 1-based rows and columns, both ends
/// included. One rectangle covers every shape a reference takes: a cell, a
/// range, a whole column.
class Ref {
  const Ref(this.sheet, this.r1, this.c1, this.r2, this.c2);

  factory Ref.ordered(int sheet, int r1, int c1, int r2, int c2) {
    final rowA = r1 <= r2 ? r1 : r2;
    final rowB = r1 <= r2 ? r2 : r1;
    final colA = c1 <= c2 ? c1 : c2;
    final colB = c1 <= c2 ? c2 : c1;
    return Ref(sheet, rowA, colA, rowB, colB);
  }

  factory Ref.cell(int sheet, int row, int col) => Ref(sheet, row, col, row, col);

  final int sheet;
  final int r1;
  final int c1;
  final int r2;
  final int c2;

  bool get valid =>
      sheet >= 0 &&
      r1 >= 1 &&
      c1 >= 1 &&
      r2 <= maxRow &&
      c2 <= maxCol &&
      r1 <= r2 &&
      c1 <= c2;

  bool get single => r1 == r2 && c1 == c2;

  bool get wholeColumn => r1 == 1 && r2 == maxRow;

  bool get wholeRow => c1 == 1 && c2 == maxCol;

  int get width => c2 - c1 + 1;

  bool contains(int row, int col) =>
      row >= r1 && row <= r2 && col >= c1 && col <= c2;

  bool overlaps(Ref other) {
    if (sheet != other.sheet || sheet == sheetUnknown) {
      return false;
    }
    return r1 <= other.r2 && other.r1 <= r2 && c1 <= other.c2 && other.c1 <= c2;
  }

  @override
  String toString() {
    if (wholeColumn && wholeRow) {
      return 'A1:${columnName(maxCol)}$maxRow';
    }
    if (wholeColumn) {
      return '${columnName(c1)}:${columnName(c2)}';
    }
    if (wholeRow) {
      return '$r1:$r2';
    }
    if (single) {
      return cellName(r1, c1);
    }
    return '${cellName(r1, c1)}:${cellName(r2, c2)}';
  }

  @override
  bool operator ==(Object other) =>
      other is Ref &&
      other.sheet == sheet &&
      other.r1 == r1 &&
      other.c1 == c1 &&
      other.r2 == r2 &&
      other.c2 == c2;

  @override
  int get hashCode => Object.hash(sheet, r1, c1, r2, c2);
}

/// Renders a 1-based column number as its letters: 1 is A, 27 is AA. The
/// alphabet is bijective — there is no zero digit — which is why one is taken
/// off before each division.
String columnName(int col) {
  if (col < 1) {
    return '';
  }
  var n = col;
  final buf = <int>[];
  while (n > 0) {
    n--;
    buf.insert(0, 'A'.codeUnitAt(0) + n % 26);
    n = n ~/ 26;
  }
  return String.fromCharCodes(buf);
}

String cellName(int row, int col) => '${columnName(col)}$row';

/// Reads column letters back to a 1-based number, or null for anything that is
/// not one to three letters inside the grid.
int? columnNumber(String letters) {
  if (letters.isEmpty || letters.length > 3) {
    return null;
  }
  var n = 0;
  for (var i = 0; i < letters.length; i++) {
    var c = letters.codeUnitAt(i);
    if (c >= 0x61 && c <= 0x7a) {
      c -= 32;
    }
    if (c < 0x41 || c > 0x5a) {
      return null;
    }
    n = n * 26 + (c - 0x41) + 1;
  }
  return (n >= 1 && n <= maxCol) ? n : null;
}

int? rowNumber(String digits) {
  if (digits.isEmpty || digits.length > 7) {
    return null;
  }
  final n = int.tryParse(digits);
  if (n == null || n < 1 || n > maxRow) {
    return null;
  }
  return n;
}

/// One worksheet of the graph.
class GraphSheet {
  const GraphSheet({required this.index, required this.name, required this.part});

  final int index;
  final String name;
  final String part;
}

/// One formula cell, with the rectangles it reads.
class GraphCell {
  const GraphCell({
    required this.sheet,
    required this.row,
    required this.col,
    required this.text,
    required this.construct,
    required this.precedents,
    this.derived = false,
    this.masterRow = 0,
    this.masterCol = 0,
    this.incomplete = false,
  });

  final int sheet;
  final int row;
  final int col;
  final String text;
  final String construct;
  final List<Ref> precedents;

  /// True when the formula was worked out from a shared group's master rather
  /// than stored on this cell.
  final bool derived;
  final int masterRow;
  final int masterCol;

  /// True when something else in this cell's formula was not followed.
  final bool incomplete;

  String get address => cellName(row, col);
}

/// Something that reads cells without being a formula, so a chain can end in it.
class GraphTerminal {
  const GraphTerminal({
    required this.code,
    required this.name,
    required this.part,
    required this.evidence,
    required this.ref,
  });

  final String code;
  final String name;
  final String part;
  final String evidence;
  final Ref ref;
}

/// One construct the reader would not follow.
class GraphDecline {
  const GraphDecline({
    required this.code,
    required this.sheet,
    required this.part,
    required this.evidence,
    this.row = 0,
    this.col = 0,
    this.detail = '',
  });

  final String code;
  final int sheet;
  final int row;
  final int col;
  final String part;
  final String evidence;
  final String detail;

  bool get onCell => sheet >= 0 && row > 0 && col > 0;

  String get address => onCell ? cellName(row, col) : '';
}

/// A workbook as the Go reader read it: the sheets, every formula cell with the
/// rectangles it reads, the end points, and everything it would not follow.
class Graph {
  const Graph({
    required this.workbookName,
    required this.sheets,
    required this.cells,
    required this.terminals,
    required this.declines,
  });

  final String workbookName;
  final List<GraphSheet> sheets;
  final List<GraphCell> cells;
  final List<GraphTerminal> terminals;
  final List<GraphDecline> declines;

  String sheetName(int index) {
    if (index < 0 || index >= sheets.length) {
      return '';
    }
    return sheets[index].name;
  }

  String sheetPart(int index) {
    if (index < 0 || index >= sheets.length) {
      return 'xl/workbook.xml';
    }
    return sheets[index].part;
  }

  int? sheetIndex(String name) {
    final wanted = name.toLowerCase();
    for (final s in sheets) {
      if (s.name.toLowerCase() == wanted) {
        return s.index;
      }
    }
    return null;
  }
}

/// The cells somebody asked about.
class Selection {
  const Selection(this.text, this.refs);

  final String text;
  final List<Ref> refs;
}

/// The longest selection this app accepts.
const int maxSelectionChars = 400;

/// What a selection failed on, keyed by field so a form can show it against the
/// input that caused it.
typedef FieldErrors = Map<String, String>;

/// Reads a selection written the way a spreadsheet writes one: one or more
/// sheet-qualified ranges separated by commas.
///
/// The sheet name is required. Defaulting an unqualified reference to the first
/// sheet would answer a different question from the one that was asked, quietly,
/// and quietly answering a different question is the failure this app is built
/// against.
({Selection? selection, FieldErrors errors}) parseSelection(String text, Graph graph) {
  final errors = <String, String>{};
  final trimmed = text.trim();
  if (trimmed.isEmpty) {
    errors['selection'] =
        'name the cells you are about to change, for example Sheet1!B2:B10';
    return (selection: null, errors: errors);
  }
  if (trimmed.length > maxSelectionChars) {
    errors['selection'] = 'the selection must be $maxSelectionChars characters or fewer';
    return (selection: null, errors: errors);
  }

  final refs = <Ref>[];
  for (final piece in _splitTopLevel(trimmed, ',')) {
    final part = piece.trim();
    if (part.isEmpty) {
      continue;
    }
    final ref = _parseQualifiedRef(part, graph);
    if (ref == null) {
      errors['selection'] = '"$part" does not name cells on a sheet of this '
          'workbook; write it as SheetName!A1 or SheetName!A1:B9';
      return (selection: null, errors: errors);
    }
    refs.add(ref);
  }
  if (refs.isEmpty) {
    errors['selection'] =
        'name the cells you are about to change, for example Sheet1!B2:B10';
    return (selection: null, errors: errors);
  }
  return (selection: Selection(trimmed, refs), errors: errors);
}

List<String> _splitTopLevel(String s, String sep) {
  final out = <String>[];
  var start = 0;
  var i = 0;
  while (i < s.length) {
    final c = s[i];
    if (c == "'") {
      i = _skipQuoted(s, i);
      continue;
    }
    if (c == sep) {
      out.add(s.substring(start, i));
      i++;
      start = i;
      continue;
    }
    i++;
  }
  out.add(s.substring(start));
  return out;
}

int _skipQuoted(String s, int i) {
  var j = i + 1;
  while (j < s.length) {
    if (s[j] == "'") {
      if (j + 1 < s.length && s[j + 1] == "'") {
        j += 2;
        continue;
      }
      return j + 1;
    }
    j++;
  }
  return s.length;
}

/// Reads exactly one Sheet!Range and nothing else.
Ref? _parseQualifiedRef(String s, Graph graph) {
  if (s.isEmpty) {
    return null;
  }
  String sheetName;
  int i;
  if (s[0] == "'") {
    final end = _skipQuoted(s, 0);
    if (end > s.length || end <= 1) {
      return null;
    }
    sheetName = s.substring(1, end - 1).replaceAll("''", "'");
    i = end;
  } else {
    var j = 0;
    while (j < s.length && _isIdentByte(s.codeUnitAt(j))) {
      j++;
    }
    if (j == 0) {
      return null;
    }
    sheetName = s.substring(0, j);
    i = j;
  }
  if (i >= s.length || s[i] != '!') {
    return null;
  }
  if (sheetName.contains(':') || sheetName.startsWith('[')) {
    return null;
  }
  final index = graph.sheetIndex(sheetName);
  if (index == null) {
    return null;
  }
  return _matchRefBody(s.substring(i + 1), index);
}

bool _isIdentByte(int c) =>
    (c >= 0x41 && c <= 0x5a) ||
    (c >= 0x61 && c <= 0x7a) ||
    (c >= 0x30 && c <= 0x39) ||
    c == 0x5f ||
    c == 0x2e ||
    c >= 0x80;

/// Reads a reference body, which must be the whole of what it is given: A1,
/// A1:B9, A:A or 3:3, with or without dollar signs.
Ref? _matchRefBody(String s, int sheet) {
  final parts = s.split(':');
  if (parts.length == 1) {
    final one = _address(parts[0]);
    if (one == null || one.row == null || one.col == null) {
      return null;
    }
    return Ref.cell(sheet, one.row!, one.col!);
  }
  if (parts.length != 2) {
    return null;
  }
  final a = _address(parts[0]);
  final b = _address(parts[1]);
  if (a == null || b == null) {
    return null;
  }
  if (a.row != null && a.col != null && b.row != null && b.col != null) {
    return Ref.ordered(sheet, a.row!, a.col!, b.row!, b.col!);
  }
  if (a.row == null && b.row == null && a.col != null && b.col != null) {
    return Ref.ordered(sheet, 1, a.col!, maxRow, b.col!);
  }
  if (a.col == null && b.col == null && a.row != null && b.row != null) {
    return Ref.ordered(sheet, a.row!, 1, b.row!, maxCol);
  }
  return null;
}

class _Address {
  const _Address(this.row, this.col);
  final int? row;
  final int? col;
}

_Address? _address(String text) {
  final buf = StringBuffer();
  for (var i = 0; i < text.length; i++) {
    if (text[i] != r'$') {
      buf.write(text[i]);
    }
  }
  final s = buf.toString();
  if (s.isEmpty) {
    return null;
  }
  var split = 0;
  while (split < s.length && !(s.codeUnitAt(split) >= 0x30 && s.codeUnitAt(split) <= 0x39)) {
    split++;
  }
  final letters = s.substring(0, split);
  final digits = s.substring(split);
  for (var i = 0; i < letters.length; i++) {
    final c = letters.codeUnitAt(i);
    if (!((c >= 0x41 && c <= 0x5a) || (c >= 0x61 && c <= 0x7a))) {
      return null;
    }
  }
  for (var i = 0; i < digits.length; i++) {
    final c = digits.codeUnitAt(i);
    if (c < 0x30 || c > 0x39) {
      return null;
    }
  }
  final col = letters.isEmpty ? null : columnNumber(letters);
  final row = digits.isEmpty ? null : rowNumber(digits);
  if (letters.isNotEmpty && col == null) {
    return null;
  }
  if (digits.isNotEmpty && row == null) {
    return null;
  }
  if (col == null && row == null) {
    return null;
  }
  return _Address(row, col);
}

/// One cell of the answer, keyed for the maps below.
class _CellKey {
  const _CellKey(this.sheet, this.row, this.col);
  final int sheet;
  final int row;
  final int col;

  @override
  bool operator ==(Object other) =>
      other is _CellKey && other.sheet == sheet && other.row == row && other.col == col;

  @override
  int get hashCode => Object.hash(sheet, row, col);
}

/// One step of the chain, before the corpus wording is joined to it.
class _Hop {
  _Hop(this.cell, this.depth, this.via, this.viaRow, this.viaCol);
  final GraphCell cell;
  final int depth;
  final Ref via;
  final int viaRow;
  final int viaCol;
}

/// Walks forward from a selection and produces the three outputs together.
///
/// It answers the same question as backend/domain's tracer, over a graph that
/// tracer produced, and app/test/domain/closure_test.dart holds the two to the
/// same findings for the same selections.
Report traceDownstream(
  Graph graph,
  Selection selection,
  Map<String, Construct> corpus,
  TraceSettings settings,
) {
  final maxDepth = settings.maxDepth > 0 ? settings.maxDepth : 25;
  final maxFindings = settings.maxFindings > 0 ? settings.maxFindings : 2000;

  final used = List<bool>.filled(graph.cells.length, false);
  final inAnswer = <_CellKey, int>{};
  final hops = <_Hop>[];
  final extraDeclines = <GraphDecline>[];

  // A cell of the selection that carries a formula is not downstream of itself:
  // it is what was asked about.
  for (var i = 0; i < graph.cells.length; i++) {
    final c = graph.cells[i];
    for (final s in selection.refs) {
      if (s.sheet == c.sheet && s.contains(c.row, c.col)) {
        used[i] = true;
        break;
      }
    }
  }

  var frontier = <_CellKey>[];
  void addHop(int index, Ref via, int depth, int viaRow, int viaCol) {
    final c = graph.cells[index];
    hops.add(_Hop(c, depth, via, viaRow, viaCol));
    final key = _CellKey(c.sheet, c.row, c.col);
    inAnswer[key] = depth;
    frontier.add(key);
  }

  // Wave one: every formula whose reference overlaps something selected.
  for (final s in selection.refs) {
    if (!s.valid) {
      continue;
    }
    for (var i = 0; i < graph.cells.length; i++) {
      if (used[i]) {
        continue;
      }
      for (final p in graph.cells[i].precedents) {
        if (p.overlaps(s)) {
          used[i] = true;
          final row = p.r1 > s.r1 ? p.r1 : s.r1;
          final col = p.c1 > s.c1 ? p.c1 : s.c1;
          addHop(i, p, 1, row, col);
          break;
        }
      }
    }
  }
  var depthReached = 0;
  if (hops.isNotEmpty) {
    depthReached = 1;
  }

  var depth = 2;
  while (frontier.isNotEmpty && depth <= maxDepth) {
    final wave = frontier;
    frontier = <_CellKey>[];
    for (final k in wave) {
      for (var i = 0; i < graph.cells.length; i++) {
        if (used[i]) {
          continue;
        }
        for (final p in graph.cells[i].precedents) {
          if (p.sheet == k.sheet && p.contains(k.row, k.col)) {
            used[i] = true;
            addHop(i, p, depth, k.row, k.col);
            break;
          }
        }
      }
    }
    if (frontier.isNotEmpty) {
      depthReached = depth;
    }
    depth++;
  }

  // The limit was reached. That is only worth reporting if the chain was still
  // growing when it stopped.
  var depthCapped = false;
  for (final k in frontier) {
    for (var i = 0; i < graph.cells.length; i++) {
      if (used[i]) {
        continue;
      }
      for (final p in graph.cells[i].precedents) {
        if (p.sheet == k.sheet && p.contains(k.row, k.col)) {
          used[i] = true;
          depthCapped = true;
          final c = graph.cells[i];
          extraDeclines.add(GraphDecline(
            code: ConstructCodes.depthCap,
            sheet: c.sheet,
            row: c.row,
            col: c.col,
            part: graph.sheetPart(c.sheet),
            evidence: c.text,
            detail: 'it reads ${cellName(k.row, k.col)}, which is already '
                '$maxDepth steps from the selection, and the trace stops at $maxDepth',
          ));
          break;
        }
      }
    }
  }

  hops.sort((a, b) {
    if (a.depth != b.depth) {
      return a.depth.compareTo(b.depth);
    }
    if (a.cell.sheet != b.cell.sheet) {
      return a.cell.sheet.compareTo(b.cell.sheet);
    }
    if (a.cell.row != b.cell.row) {
      return a.cell.row.compareTo(b.cell.row);
    }
    return a.cell.col.compareTo(b.cell.col);
  });
  var truncated = false;
  var kept = hops;
  if (hops.length > maxFindings) {
    kept = hops.sublist(0, maxFindings);
    truncated = true;
  }

  final unfollowed = _rankDeclines(<GraphDecline>[...graph.declines, ...extraDeclines],
      selection, inAnswer, corpus, graph);
  final terminals = _terminalsOn(graph, selection, inAnswer, corpus);
  final downstream = _hopsToFindings(graph, kept, corpus);

  var hiddenCount = 0;
  for (final f in unfollowed) {
    if (f.hidden) {
      hiddenCount++;
    }
  }
  final complete = !truncated && !depthCapped && hiddenCount == 0;

  // Numbered across all three outputs in one run, in the order they are
  // reported, exactly as backend/domain numbers them. It is done here, before
  // the report is built, rather than inside the constructor call: relying on the
  // order named arguments are evaluated in to number rows would be a very quiet
  // thing to get wrong.
  var number = 0;
  List<TraceFinding> numbered(List<TraceFinding> list) => list
      .map((f) => TraceFinding(
            findingNo: ++number,
            kind: f.kind,
            constructCode: f.constructCode,
            sheetName: f.sheetName,
            cellRef: f.cellRef,
            depth: f.depth,
            hidden: f.hidden,
            detail: f.detail,
            evidence: f.evidence,
            part: f.part,
            tier: f.tier,
            constructTitle: f.constructTitle,
            leavesOpen: f.leavesOpen,
            guidance: f.guidance,
          ))
      .toList(growable: false);
  final numberedUnfollowed = numbered(unfollowed);
  final numberedDownstream = numbered(downstream);
  final numberedTerminals = numbered(terminals);

  return Report(
    workbookName: graph.workbookName,
    selection: selection.text,
    sheets: graph.sheets.map((s) => s.name).toList(growable: false),
    unfollowed: numberedUnfollowed,
    downstream: numberedDownstream,
    terminals: numberedTerminals,
    sheetCount: graph.sheets.length,
    formulaCount: graph.cells.length,
    depthReached: depthReached,
    depthCap: maxDepth,
    depthCapped: depthCapped,
    cellsCapped: false,
    truncated: truncated,
    truncatedAt: maxFindings,
    tooLarge: false,
    sizeBytes: 0,
    limitBytes: settings.maxWorkbookBytes,
    hiddenCount: hiddenCount,
    complete: complete,
  );
}

/// Ranks the reader's declines, with the ones that could be hiding part of the
/// answer first, exactly as backend/domain's rankUnfollowed does.
///
/// A decline on a cell of the selection is never hiding anything: whether a cell
/// is downstream is decided by what reads it, and the readers of a named cell
/// are found by scanning every formula against the selection's rectangles, never
/// by looking at the named cell's own formula. Such a decline leaves open only
/// what that cell itself reads, which is upstream of the question.
List<TraceFinding> _rankDeclines(
  List<GraphDecline> declines,
  Selection selection,
  Map<_CellKey, int> inAnswer,
  Map<String, Construct> corpus,
  Graph graph,
) {
  bool onSelection(GraphDecline d) {
    if (!d.onCell) {
      return false;
    }
    for (final s in selection.refs) {
      if (s.sheet == d.sheet && s.contains(d.row, d.col)) {
        return true;
      }
    }
    return false;
  }

  final rows = <({GraphDecline decline, bool hidden, bool inSelection})>[];
  for (final d in declines) {
    final row = corpus[d.code];
    if (row == null || !row.active) {
      continue;
    }
    final inSelection = onSelection(d);
    var hidden = true;
    if (inSelection ||
        (d.onCell && inAnswer.containsKey(_CellKey(d.sheet, d.row, d.col)))) {
      hidden = false;
    }
    rows.add((decline: d, hidden: hidden, inSelection: inSelection));
  }
  rows.sort((a, b) {
    if (a.hidden != b.hidden) {
      // The ones that could be hiding a chain come first.
      if (a.hidden) {
        return -1;
      }
      return 1;
    }
    if (a.decline.sheet != b.decline.sheet) {
      return a.decline.sheet.compareTo(b.decline.sheet);
    }
    if (a.decline.row != b.decline.row) {
      return a.decline.row.compareTo(b.decline.row);
    }
    if (a.decline.col != b.decline.col) {
      return a.decline.col.compareTo(b.decline.col);
    }
    if (a.decline.code != b.decline.code) {
      return a.decline.code.compareTo(b.decline.code);
    }
    return a.decline.evidence.compareTo(b.decline.evidence);
  });

  return rows.map((r) {
    final row = corpus[r.decline.code]!;
    final detail = r.decline.detail.isNotEmpty
        ? r.decline.detail
        : _defaultDeclineDetail(r.decline, r.hidden, r.inSelection);
    return TraceFinding(
      findingNo: 0,
      kind: FindingKind.unfollowed,
      constructCode: r.decline.code,
      sheetName: graph.sheetName(r.decline.sheet),
      cellRef: r.decline.address,
      depth: 0,
      hidden: r.hidden,
      detail: detail,
      evidence: r.decline.evidence,
      part: r.decline.part,
      tier: row.tier,
      constructTitle: row.title,
      leavesOpen: row.leavesOpen,
      guidance: row.guidance,
    );
  }).toList(growable: false);
}

String _defaultDeclineDetail(GraphDecline d, bool hidden, bool inSelection) {
  if (!d.onCell) {
    return 'found in ${d.part}, which is not a cell of any sheet';
  }
  if (inSelection) {
    return 'this cell is one of the cells you named, so it is in the answer '
        'whatever this construct reads, and what reads it was found from the '
        'selection itself; this construct leaves open only what this cell reads';
  }
  if (hidden) {
    return 'this cell is not in the answer, so if what this construct reads '
        'points at your selection, this cell and everything downstream of it is missing';
  }
  return 'this cell is in the answer already, through a reference that was '
      'followed, so this construct cannot be hiding it';
}

List<TraceFinding> _hopsToFindings(
    Graph graph, List<_Hop> hops, Map<String, Construct> corpus) {
  return hops.map((h) {
    final row = corpus[h.cell.construct] ??
        Construct(
          code: h.cell.construct,
          title: h.cell.construct,
          disposition: Disposition.followed,
          tier: Tier.plain,
          leavesOpen: '',
          guidance: '',
          active: true,
          source: Source.seed,
        );
    final detail = StringBuffer()
      ..write('reads ')
      ..write(graph.sheetName(h.via.sheet))
      ..write('!')
      ..write(h.via.toString())
      ..write(', which covers ')
      ..write(cellName(h.viaRow, h.viaCol));
    if (h.cell.derived) {
      detail
        ..write("; the formula shown is derived from the shared group's master at ")
        ..write(cellName(h.cell.masterRow, h.cell.masterCol));
    }
    if (h.cell.incomplete) {
      detail.write('; something else in this formula was not followed');
    }
    return TraceFinding(
      findingNo: 0,
      kind: FindingKind.downstream,
      constructCode: h.cell.construct,
      sheetName: graph.sheetName(h.cell.sheet),
      cellRef: h.cell.address,
      depth: h.depth,
      hidden: false,
      detail: detail.toString(),
      evidence: h.cell.text,
      part: graph.sheetPart(h.cell.sheet),
      tier: row.tier,
      constructTitle: row.title,
      leavesOpen: row.leavesOpen,
      guidance: row.guidance,
    );
  }).toList(growable: false);
}

List<TraceFinding> _terminalsOn(
  Graph graph,
  Selection selection,
  Map<_CellKey, int> inAnswer,
  Map<String, Construct> corpus,
) {
  final hits = <({GraphTerminal terminal, int depth, int row, int col})>[];
  for (final t in graph.terminals) {
    if (!t.ref.valid) {
      continue;
    }
    final row = corpus[t.code];
    if (row == null || !row.active) {
      continue;
    }
    var hit = false;
    var depth = 0;
    var hitRow = 0;
    var hitCol = 0;
    for (final s in selection.refs) {
      if (t.ref.overlaps(s)) {
        hitRow = t.ref.r1 > s.r1 ? t.ref.r1 : s.r1;
        hitCol = t.ref.c1 > s.c1 ? t.ref.c1 : s.c1;
        hit = true;
        break;
      }
    }
    if (!hit) {
      var best = -1;
      inAnswer.forEach((k, d) {
        if (k.sheet != t.ref.sheet || !t.ref.contains(k.row, k.col)) {
          return;
        }
        if (best < 0 ||
            d < best ||
            (d == best && (k.row < hitRow || (k.row == hitRow && k.col < hitCol)))) {
          best = d;
          hitRow = k.row;
          hitCol = k.col;
        }
      });
      if (best < 0) {
        continue;
      }
      hit = true;
      depth = best;
    }
    if (hit) {
      hits.add((terminal: t, depth: depth, row: hitRow, col: hitCol));
    }
  }
  hits.sort((a, b) {
    if (a.terminal.code != b.terminal.code) {
      return a.terminal.code.compareTo(b.terminal.code);
    }
    if (a.terminal.name != b.terminal.name) {
      return a.terminal.name.compareTo(b.terminal.name);
    }
    if (a.terminal.ref.sheet != b.terminal.ref.sheet) {
      return a.terminal.ref.sheet.compareTo(b.terminal.ref.sheet);
    }
    if (a.terminal.ref.r1 != b.terminal.ref.r1) {
      return a.terminal.ref.r1.compareTo(b.terminal.ref.r1);
    }
    return a.terminal.ref.c1.compareTo(b.terminal.ref.c1);
  });

  return hits.map((h) {
    final row = corpus[h.terminal.code]!;
    return TraceFinding(
      findingNo: 0,
      kind: FindingKind.terminal,
      constructCode: h.terminal.code,
      sheetName: graph.sheetName(h.terminal.ref.sheet),
      cellRef: h.terminal.ref.toString(),
      depth: h.depth,
      hidden: false,
      detail: '${h.terminal.name} covers ${cellName(h.row, h.col)}, '
          'which is in the answer',
      evidence: h.terminal.evidence,
      part: h.terminal.part,
      tier: row.tier,
      constructTitle: row.title,
      leavesOpen: row.leavesOpen,
      guidance: row.guidance,
    );
  }).toList(growable: false);
}
