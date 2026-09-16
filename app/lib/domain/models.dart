/// The types the screens work in, and the two scales this app defines.
///
/// They mirror backend/domain, field for field, because the browser
/// demonstration has no Go binary behind it and a page that says something the
/// product does not say is the one thing a demonstration must never do.
library;

/// The marker that says a saved trace is made up.
///
/// db/seed/demo.sql gives every trace it inserts this prefix, and the interface
/// shows a SAMPLE marker on any trace whose reference carries it. backend/domain
/// declares the same string, and scripts/verify.sh fails if the two disagree.
const String sampleReferencePrefix = 'DEMO-';

/// Where a row's current values came from.
enum Source {
  /// Still the shipped value. The reference seed may update it.
  seed,

  /// Somebody has written to it. The reference seed never touches it again.
  user;

  static Source parse(String text) => text == 'seed' ? Source.seed : Source.user;

  String get wire => name;

  /// Whether the row still carries the shipped value.
  bool get isDefault => this == Source.seed;
}

/// What this app does with a construct when it meets one.
///
/// It is not editable, and that is deliberate: a disposition is a fact about
/// what the reader can actually do, not a preference. Letting somebody turn
/// "declined" into "followed" would make the report claim a chain no code walks.
enum Disposition {
  /// The chain runs through it and the trace carries on past it.
  followed,

  /// The chain stops there, and the report names the cell it stopped at.
  declined,

  /// It reads cells without being a formula, so a chain can end in it.
  terminal;

  static Disposition parse(String text) {
    for (final d in Disposition.values) {
      if (d.name == text) {
        return d;
      }
    }
    return Disposition.declined;
  }

  String get wire => name;

  String get label => switch (this) {
        Disposition.followed => 'followed',
        Disposition.declined => 'not followed',
        Disposition.terminal => 'end point',
      };
}

/// What a construct costs the answer, on a four-way scale about this report and
/// nothing else.
class Tier {
  const Tier(this.value);

  final int value;

  static const int lowest = 1;
  static const int highest = 4;

  /// The chain stops here, so something downstream may be missing entirely.
  static const Tier chainCut = Tier(1);

  /// The chain carries on, and an end point may not be named.
  static const Tier endPointMissed = Tier(2);

  /// Everything downstream is in the answer, and it is wider than intended.
  static const Tier widerThanAsked = Tier(3);

  /// Read without difficulty.
  static const Tier plain = Tier(4);

  bool get known => value >= lowest && value <= highest;

  String get label => switch (value) {
        1 => 'the chain stops here, so something downstream may be missing',
        2 => 'the chain carries on, and an end point may not be named',
        3 => "in the answer, and wider than the formula's author meant",
        4 => 'read without difficulty',
        _ => 'outside the four-way scale',
      };

  String get short => switch (value) {
        1 => 'cut',
        2 => 'endpoint',
        3 => 'wide',
        4 => 'plain',
        _ => 'other',
      };

  @override
  bool operator ==(Object other) => other is Tier && other.value == value;

  @override
  int get hashCode => value.hashCode;

  @override
  String toString() => 'Tier($value)';
}

/// One row of the construct corpus.
class Construct {
  const Construct({
    required this.code,
    required this.title,
    required this.disposition,
    required this.tier,
    required this.leavesOpen,
    required this.guidance,
    required this.active,
    required this.source,
  });

  final String code;
  final String title;
  final Disposition disposition;
  final Tier tier;

  /// What a reader is left not knowing when this construct is in the file. It
  /// is the field this app exists to keep honest.
  final String leavesOpen;
  final String guidance;
  final bool active;
  final Source source;

  /// A construct the chain runs through cannot be switched off: a cell is
  /// downstream of the selection or it is not, and hiding the row that explains
  /// how the formula was read would leave the chain unexplained rather than
  /// shorter.
  bool get switchable => disposition != Disposition.followed;

  Construct copyWith({
    String? title,
    Tier? tier,
    String? leavesOpen,
    String? guidance,
    bool? active,
    Source? source,
  }) =>
      Construct(
        code: code,
        title: title ?? this.title,
        disposition: disposition,
        tier: tier ?? this.tier,
        leavesOpen: leavesOpen ?? this.leavesOpen,
        guidance: guidance ?? this.guidance,
        active: active ?? this.active,
        source: source ?? this.source,
      );

  static Construct fromJson(Map<String, dynamic> json) => Construct(
        code: json['code'] as String,
        title: json['title'] as String,
        disposition: Disposition.parse(json['disposition'] as String),
        tier: Tier(json['tier'] as int),
        leavesOpen: json['leavesOpen'] as String,
        guidance: json['guidance'] as String,
        active: json['active'] as bool,
        source: Source.parse(json['source'] as String),
      );
}

/// An edit to one corpus row. The disposition is not here, for the reason the
/// enum's own documentation gives.
class ConstructUpdate {
  const ConstructUpdate({
    required this.title,
    required this.tier,
    required this.leavesOpen,
    required this.guidance,
  });

  final String title;
  final Tier tier;
  final String leavesOpen;
  final String guidance;

  Map<String, dynamic> toJson() => <String, dynamic>{
        'title': title,
        'tier': tier.value,
        'leavesOpen': leavesOpen,
        'guidance': guidance,
      };

  /// The same limits the column CHECKs enforce, restated so a form can say what
  /// is wrong with a field before anything is sent.
  static const int maxTitleChars = 200;
  static const int maxLeavesOpenChars = 600;
  static const int maxGuidanceChars = 400;

  Map<String, String> validate() {
    final errors = <String, String>{};
    if (title.trim().isEmpty || title.trim().length > maxTitleChars) {
      errors['title'] = 'the title must be between 1 and $maxTitleChars characters';
    }
    if (!tier.known) {
      errors['tier'] = 'the tier must be 1, 2, 3 or 4';
    }
    if (leavesOpen.trim().isEmpty || leavesOpen.trim().length > maxLeavesOpenChars) {
      errors['leavesOpen'] =
          'what it leaves open must be between 1 and $maxLeavesOpenChars characters';
    }
    if (guidance.trim().isEmpty || guidance.trim().length > maxGuidanceChars) {
      errors['guidance'] =
          'the guidance must be between 1 and $maxGuidanceChars characters';
    }
    return errors;
  }
}

/// One operational default.
class Setting {
  const Setting({
    required this.key,
    required this.label,
    required this.unit,
    required this.valueInt,
    required this.source,
  });

  final String key;
  final String label;
  final String unit;
  final int valueInt;
  final Source source;

  Setting copyWith({int? valueInt, Source? source}) => Setting(
        key: key,
        label: label,
        unit: unit,
        valueInt: valueInt ?? this.valueInt,
        source: source ?? this.source,
      );

  static Setting fromJson(Map<String, dynamic> json) => Setting(
        key: json['key'] as String,
        label: json['label'] as String,
        unit: json['unit'] as String,
        valueInt: json['valueInt'] as int,
        source: Source.parse(json['source'] as String),
      );
}

/// The four settings the tracer reads.
class SettingKeys {
  const SettingKeys._();

  static const String maxWorkbookBytes = 'max_workbook_bytes';
  static const String maxFormulaCells = 'max_formula_cells';
  static const String maxDepth = 'max_depth';
  static const String maxFindings = 'max_findings_per_report';
}

/// The figures the tracer uses, resolved from the stored rows. A missing or
/// non-positive value falls back to the shipped default, so a corpus that has
/// not been seeded still produces a report rather than an error.
class TraceSettings {
  const TraceSettings({
    this.maxWorkbookBytes = 4000000,
    this.maxFormulaCells = 60000,
    this.maxDepth = 25,
    this.maxFindings = 2000,
  });

  final int maxWorkbookBytes;
  final int maxFormulaCells;
  final int maxDepth;
  final int maxFindings;

  static TraceSettings from(List<Setting> rows) {
    var out = const TraceSettings();
    for (final s in rows) {
      if (s.valueInt <= 0) {
        continue;
      }
      out = switch (s.key) {
        SettingKeys.maxWorkbookBytes => TraceSettings(
            maxWorkbookBytes: s.valueInt,
            maxFormulaCells: out.maxFormulaCells,
            maxDepth: out.maxDepth,
            maxFindings: out.maxFindings),
        SettingKeys.maxFormulaCells => TraceSettings(
            maxWorkbookBytes: out.maxWorkbookBytes,
            maxFormulaCells: s.valueInt,
            maxDepth: out.maxDepth,
            maxFindings: out.maxFindings),
        SettingKeys.maxDepth => TraceSettings(
            maxWorkbookBytes: out.maxWorkbookBytes,
            maxFormulaCells: out.maxFormulaCells,
            maxDepth: s.valueInt,
            maxFindings: out.maxFindings),
        SettingKeys.maxFindings => TraceSettings(
            maxWorkbookBytes: out.maxWorkbookBytes,
            maxFormulaCells: out.maxFormulaCells,
            maxDepth: out.maxDepth,
            maxFindings: s.valueInt),
        _ => out,
      };
    }
    return out;
  }
}

/// Which of the report's three outputs a finding came from.
enum FindingKind {
  /// A construct the reader would not follow. First, always.
  unfollowed,

  /// A formula cell that reads the selection.
  downstream,

  /// An end point sitting on cells the trace reached.
  terminal;

  static FindingKind parse(String text) {
    for (final k in FindingKind.values) {
      if (k.name == text) {
        return k;
      }
    }
    return FindingKind.unfollowed;
  }

  String get wire => name;
}

/// One row of a report.
class TraceFinding {
  const TraceFinding({
    required this.findingNo,
    required this.kind,
    required this.constructCode,
    required this.sheetName,
    required this.cellRef,
    required this.depth,
    required this.hidden,
    required this.detail,
    required this.evidence,
    required this.part,
    required this.tier,
    required this.constructTitle,
    required this.leavesOpen,
    required this.guidance,
  });

  final int findingNo;
  final FindingKind kind;
  final String constructCode;
  final String sheetName;
  final String cellRef;
  final int depth;

  /// True for a construct that was not followed on a cell which is NOT in the
  /// answer, so it could be hiding a chain.
  final bool hidden;
  final String detail;

  /// The literal text from the file the finding was read out of.
  final String evidence;
  final String part;
  final Tier tier;
  final String constructTitle;
  final String leavesOpen;
  final String guidance;

  String get location {
    if (sheetName.isNotEmpty && cellRef.isNotEmpty) {
      return '$sheetName!$cellRef';
    }
    if (sheetName.isNotEmpty) {
      return sheetName;
    }
    if (part.isNotEmpty) {
      return part;
    }
    return '(nowhere in particular)';
  }

  static TraceFinding fromJson(Map<String, dynamic> json) => TraceFinding(
        findingNo: json['findingNo'] as int,
        kind: FindingKind.parse(json['kind'] as String),
        constructCode: json['constructCode'] as String,
        sheetName: json['sheetName'] as String? ?? '',
        cellRef: json['cellRef'] as String? ?? '',
        depth: json['depth'] as int? ?? 0,
        hidden: json['hidden'] as bool? ?? false,
        detail: json['detail'] as String? ?? '',
        evidence: json['evidence'] as String? ?? '',
        part: json['part'] as String? ?? '',
        tier: Tier(json['tier'] as int? ?? 0),
        constructTitle: json['constructTitle'] as String? ?? '',
        leavesOpen: json['leavesOpen'] as String? ?? '',
        guidance: json['guidance'] as String? ?? '',
      );
}

/// One trace: what was asked, what was found, and where the reading stopped.
class Report {
  const Report({
    required this.workbookName,
    required this.selection,
    required this.sheets,
    required this.unfollowed,
    required this.downstream,
    required this.terminals,
    required this.sheetCount,
    required this.formulaCount,
    required this.depthReached,
    required this.depthCap,
    required this.depthCapped,
    required this.cellsCapped,
    required this.truncated,
    required this.truncatedAt,
    required this.tooLarge,
    required this.sizeBytes,
    required this.limitBytes,
    required this.hiddenCount,
    required this.complete,
  });

  final String workbookName;
  final String selection;
  final List<String> sheets;

  /// First here and first on screen. A chain that is quietly incomplete is
  /// worse than no chain.
  final List<TraceFinding> unfollowed;
  final List<TraceFinding> downstream;
  final List<TraceFinding> terminals;

  final int sheetCount;
  final int formulaCount;
  final int depthReached;
  final int depthCap;
  final bool depthCapped;
  final bool cellsCapped;
  final bool truncated;
  final int truncatedAt;
  final bool tooLarge;
  final int sizeBytes;
  final int limitBytes;
  final int hiddenCount;
  final bool complete;

  List<TraceFinding> get all =>
      <TraceFinding>[...unfollowed, ...downstream, ...terminals];

  static Report fromJson(Map<String, dynamic> json) {
    List<TraceFinding> readList(String key) => ((json[key] as List<dynamic>?) ?? <dynamic>[])
        .map((e) => TraceFinding.fromJson(e as Map<String, dynamic>))
        .toList(growable: false);
    return Report(
      workbookName: json['workbookName'] as String? ?? '',
      selection: json['selection'] as String? ?? '',
      sheets: ((json['sheets'] as List<dynamic>?) ?? <dynamic>[])
          .map((e) => e as String)
          .toList(growable: false),
      unfollowed: readList('unfollowed'),
      downstream: readList('downstream'),
      terminals: readList('terminals'),
      sheetCount: json['sheetCount'] as int? ?? 0,
      formulaCount: json['formulaCount'] as int? ?? 0,
      depthReached: json['depthReached'] as int? ?? 0,
      depthCap: json['depthCap'] as int? ?? 0,
      depthCapped: json['depthCapped'] as bool? ?? false,
      cellsCapped: json['cellsCapped'] as bool? ?? false,
      truncated: json['truncated'] as bool? ?? false,
      truncatedAt: json['truncatedAt'] as int? ?? 0,
      tooLarge: json['tooLarge'] as bool? ?? false,
      sizeBytes: json['sizeBytes'] as int? ?? 0,
      limitBytes: json['limitBytes'] as int? ?? 0,
      hiddenCount: json['hiddenCount'] as int? ?? 0,
      complete: json['complete'] as bool? ?? false,
    );
  }
}

/// A saved trace.
class Trace {
  const Trace({
    required this.id,
    required this.reference,
    required this.title,
    required this.workbookName,
    required this.tracedOn,
    required this.selection,
    required this.sheetCount,
    required this.formulaCount,
    required this.downstreamCount,
    required this.unfollowedCount,
    required this.terminalCount,
    required this.hiddenCount,
    required this.complete,
    required this.isSample,
    required this.source,
    required this.findings,
  });

  final int id;
  final String reference;
  final String title;
  final String workbookName;
  final String tracedOn;
  final String selection;
  final int sheetCount;
  final int formulaCount;
  final int downstreamCount;
  final int unfollowedCount;
  final int terminalCount;
  final int hiddenCount;
  final bool complete;
  final bool isSample;
  final Source source;
  final List<TraceFinding> findings;

  static Trace fromJson(Map<String, dynamic> json) => Trace(
        id: json['id'] as int,
        reference: json['reference'] as String,
        title: json['title'] as String,
        workbookName: json['workbookName'] as String,
        tracedOn: json['tracedOn'] as String,
        selection: json['selection'] as String,
        sheetCount: json['sheetCount'] as int? ?? 0,
        formulaCount: json['formulaCount'] as int? ?? 0,
        downstreamCount: json['downstreamCount'] as int? ?? 0,
        unfollowedCount: json['unfollowedCount'] as int? ?? 0,
        terminalCount: json['terminalCount'] as int? ?? 0,
        hiddenCount: json['hiddenCount'] as int? ?? 0,
        complete: json['complete'] as bool? ?? false,
        isSample: json['isSample'] as bool? ?? false,
        source: Source.parse(json['source'] as String? ?? 'user'),
        findings: ((json['findings'] as List<dynamic>?) ?? <dynamic>[])
            .map((e) => TraceFinding.fromJson(e as Map<String, dynamic>))
            .toList(growable: false),
      );
}

/// The construct codes, so a screen and a test can name one without spelling it.
class ConstructCodes {
  const ConstructCodes._();

  static const String cellFormula = 'CELL-FORMULA';
  static const String sharedMaster = 'SHARED-MASTER';
  static const String sharedSibling = 'SHARED-SIBLING';
  static const String crossSheetRef = 'CROSS-SHEET-REF';
  static const String rangeRef = 'RANGE-REF';
  static const String wholeColumnRef = 'WHOLE-COLUMN-REF';
  static const String nameRangeUsed = 'NAME-RANGE-USED';

  static const String indirect = 'INDIRECT';
  static const String offset = 'OFFSET';
  static const String externalRef = 'EXTERNAL-REF';
  static const String externalLinkPart = 'EXTERNAL-LINK-PART';
  static const String arrayFormula = 'ARRAY-FORMULA';
  static const String dataTableFormula = 'DATA-TABLE-FORMULA';
  static const String threeDRef = 'THREE-D-REF';
  static const String tableRef = 'TABLE-REF';
  static const String spillRef = 'SPILL-REF';
  static const String letFormula = 'LET-FORMULA';
  static const String lambdaFormula = 'LAMBDA-FORMULA';
  static const String nameFormula = 'NAME-FORMULA';
  static const String formulaCap = 'FORMULA-CAP';
  static const String depthCap = 'DEPTH-CAP';
  static const String unreadablePart = 'UNREADABLE-PART';
  static const String encryptedPackage = 'ENCRYPTED-PACKAGE';

  static const String chartSeries = 'CHART-SERIES';
  static const String pivotSource = 'PIVOT-SOURCE';
  static const String printArea = 'PRINT-AREA';
  static const String printTitles = 'PRINT-TITLES';
  static const String nameRangeTarget = 'NAME-RANGE-TARGET';
  static const String dataValidation = 'DATA-VALIDATION';
  static const String conditionalFormat = 'CONDITIONAL-FORMAT';
  static const String tableRange = 'TABLE-RANGE';

  /// Every code the reader can produce, in the order the corpus ships them.
  static const List<String> all = <String>[
    cellFormula,
    sharedMaster,
    sharedSibling,
    crossSheetRef,
    rangeRef,
    wholeColumnRef,
    nameRangeUsed,
    indirect,
    offset,
    externalRef,
    externalLinkPart,
    arrayFormula,
    dataTableFormula,
    threeDRef,
    tableRef,
    spillRef,
    letFormula,
    lambdaFormula,
    nameFormula,
    formulaCap,
    depthCap,
    unreadablePart,
    encryptedPackage,
    chartSeries,
    pivotSource,
    printArea,
    printTitles,
    nameRangeTarget,
    dataValidation,
    conditionalFormat,
    tableRange,
  ];
}
