import '../domain/models.dart';

/// Everything the screens need from the service, declared once.
///
/// There are two implementations behind this one interface: [HttpApiClient],
/// which talks to the Go binary on localhost, and [DemoApiClient], which is an
/// in-memory Dart implementation carrying the same corpus as
/// db/seed/reference.sql and the same sample traces as db/seed/demo.sql. The
/// screens are identical in both; nothing above this line knows which one it
/// has.
abstract class ApiClient {
  /// Whether a workbook of your own can be opened from here.
  ///
  /// Both implementations answer false, and the interface says so on screen
  /// rather than offering a button that does nothing. Reading a workbook —
  /// unzipping it and walking its XML — is the program's job, and the program
  /// does it from a terminal. What this interface works on is the workbooks it
  /// already has: the ones saved traces were made from.
  bool get canOpenAWorkbook;

  /// The construct corpus, ordered by code. Switched-off rows are included only
  /// when [includeInactive] is true.
  Future<List<Construct>> listConstructs({bool includeInactive = false});

  /// Replaces the editable fields of one corpus row. The write marks the row as
  /// somebody's own, permanently: the next reference seed will not touch it
  /// again, and nothing anywhere sets a row back to a shipped default.
  Future<Construct> updateConstruct(String code, ConstructUpdate update);

  /// Switches one corpus row off or back on. Switching off is how a row is taken
  /// out of use; deleting it would only invite the next reference seed to put it
  /// back. A construct the chain runs through cannot be switched off at all.
  Future<Construct> setConstructActive(String code, {required bool active});

  /// The tracer's operational settings, ordered by key.
  Future<List<Setting>> listSettings();

  /// Replaces one setting's value and marks the row as somebody's own.
  Future<Setting> updateSetting(String key, int valueInt);

  /// Saved traces, newest first, without their findings.
  Future<List<Trace>> listTraces({int limit = 0});

  /// One saved trace with its findings.
  Future<Trace> getTrace(int id);

  /// Asks the same question of a saved trace's workbook with different cells
  /// selected, and keeps nothing.
  Future<Report> retrace(int traceId, String selection);

  /// Keeps the answer, taking the workbook from a trace that is already saved.
  Future<Trace> createTraceFrom({
    required int fromTraceId,
    required String reference,
    required String title,
    required String selection,
    required String tracedOn,
  });
}

/// A request the service refused.
///
/// [fieldErrors] is the service's own `{"errors":{"field":"message"}}` body, so
/// a form can put each message against the input that caused it instead of
/// showing one lump of text. [statusCode] is 0 when the request never reached
/// the service at all.
class ApiException implements Exception {
  ApiException(this.statusCode, this.fieldErrors);

  /// A failure that is nobody's field: the service could not be reached.
  ApiException.unreachable(String message)
      : statusCode = 0,
        fieldErrors = <String, String>{'request': message};

  final int statusCode;
  final Map<String, String> fieldErrors;

  /// Whether the service could not be reached at all.
  bool get isUnreachable => statusCode == 0;

  /// The message for [field], or null if that field was not the problem.
  String? forField(String field) => fieldErrors[field];

  /// Every message, in a stable order, for a summary line.
  @override
  String toString() {
    final keys = fieldErrors.keys.toList()..sort();
    return keys.map((k) => '${fieldErrors[k]}').join(' ');
  }
}
