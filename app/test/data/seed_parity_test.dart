import 'dart:io';

import 'package:downstream_app/data/demo_seed.dart';
import 'package:downstream_app/data/reference_seed.dart';
import 'package:downstream_app/domain/closure.dart';
import 'package:downstream_app/domain/models.dart';
import 'package:flutter_test/flutter_test.dart';

/// The parity gate.
///
/// The browser demonstration carries its own copy of the construct corpus, its
/// own copy of the sample workbook's graph, and its own tracer, because it has
/// no Go binary behind it. A copy that has drifted from db/seed/ is a page that
/// says something about a workbook the product does not say, which is the one
/// thing a demonstration must never do. So this test reads the SQL that ships
/// and holds the Dart to it, field by field and finding by finding.

/// db/seed, relative to app/, which is where `flutter test` runs.
File seedFile(String name) => File('../db/seed/$name');

/// Unwraps a single-quoted SQL string starting at [start], returning the value
/// with doubled quotes collapsed, and the index after the closing quote.
({String value, int next}) readSqlString(String sql, int start) {
  final buf = StringBuffer();
  var i = start + 1;
  while (i < sql.length) {
    if (sql[i] == "'") {
      if (i + 1 < sql.length && sql[i + 1] == "'") {
        buf.write("'");
        i += 2;
        continue;
      }
      return (value: buf.toString(), next: i + 1);
    }
    buf.write(sql[i]);
    i++;
  }
  return (value: buf.toString(), next: i);
}

/// Every single-quoted string in one statement, in order.
List<String> sqlStrings(String statement) {
  final out = <String>[];
  var i = 0;
  while (i < statement.length) {
    if (statement[i] == "'") {
      final read = readSqlString(statement, i);
      out.add(read.value);
      i = read.next;
      continue;
    }
    i++;
  }
  return out;
}

/// Splits a seed file into its statements, respecting quoted strings.
List<String> sqlStatements(String sql) {
  final out = <String>[];
  final buf = StringBuffer();
  var i = 0;
  while (i < sql.length) {
    if (sql[i] == "'") {
      final read = readSqlString(sql, i);
      buf.write("'${read.value.replaceAll("'", "''")}'");
      i = read.next;
      continue;
    }
    if (sql[i] == ';') {
      out.add(buf.toString());
      buf.clear();
      i++;
      continue;
    }
    buf.write(sql[i]);
    i++;
  }
  if (buf.toString().trim().isNotEmpty) {
    out.add(buf.toString());
  }
  return out.where((s) => s.trim().isNotEmpty).toList(growable: false);
}

/// Strips `--` comments that are not inside a string.
String stripComments(String sql) {
  final buf = StringBuffer();
  var i = 0;
  while (i < sql.length) {
    if (sql[i] == "'") {
      final read = readSqlString(sql, i);
      buf.write("'${read.value.replaceAll("'", "''")}'");
      i = read.next;
      continue;
    }
    if (sql[i] == '-' && i + 1 < sql.length && sql[i + 1] == '-') {
      final nl = sql.indexOf('\n', i);
      i = nl < 0 ? sql.length : nl;
      continue;
    }
    buf.write(sql[i]);
    i++;
  }
  return buf.toString();
}

void main() {
  test('db/seed/reference.sql and the Dart corpus carry the same constructs', () {
    final sql = stripComments(seedFile('reference.sql').readAsStringSync());
    final fromSql = <String, Construct>{};

    for (final statement in sqlStatements(sql)) {
      if (!statement.contains('INSERT INTO construct_rule')) {
        continue;
      }
      // VALUES (1, code, title, disposition, tier, leavesOpen, guidance, 'seed')
      final strings = sqlStrings(statement);
      expect(strings.length, greaterThanOrEqualTo(6),
          reason: 'cannot read $statement');
      final tier = RegExp(r",\s*(\d+),\s*'").firstMatch(statement);
      expect(tier, isNotNull, reason: 'no tier in $statement');
      fromSql[strings[0]] = Construct(
        code: strings[0],
        title: strings[1],
        disposition: Disposition.parse(strings[2]),
        tier: Tier(int.parse(tier!.group(1)!)),
        leavesOpen: strings[3],
        guidance: strings[4],
        active: true,
        source: Source.seed,
      );
    }

    expect(fromSql, isNotEmpty,
        reason: 'no INSERT INTO construct_rule was read out of reference.sql');
    expect(referenceConstructs.length, fromSql.length,
        reason: 'the Dart corpus has ${referenceConstructs.length} constructs and '
            'reference.sql has ${fromSql.length}');

    for (final c in referenceConstructs) {
      final sqlRow = fromSql[c.code];
      expect(sqlRow, isNotNull,
          reason: '${c.code} is in the Dart corpus and not in reference.sql');
      expect(c.title, sqlRow!.title, reason: '${c.code} title');
      expect(c.disposition, sqlRow.disposition, reason: '${c.code} disposition');
      expect(c.tier.value, sqlRow.tier.value, reason: '${c.code} tier');
      expect(c.leavesOpen, sqlRow.leavesOpen, reason: '${c.code} leaves open');
      expect(c.guidance, sqlRow.guidance, reason: '${c.code} guidance');
    }
  });

  test('every shipped construct says what it leaves open, and cites nothing', () {
    for (final c in referenceConstructs) {
      expect(c.title.trim(), isNotEmpty, reason: c.code);
      expect(c.leavesOpen.trim(), isNotEmpty, reason: c.code);
      expect(c.guidance.trim(), isNotEmpty, reason: c.code);
      expect(c.tier.known, isTrue,
          reason: '${c.code} ships outside the four-way scale');
      expect(c.source, Source.seed, reason: c.code);
      // Nothing in this corpus is presented as coming from a source. A row that
      // quoted one would be a claim no test backs.
      final lowered = '${c.title} ${c.leavesOpen}'.toLowerCase();
      for (final giveaway in <String>[
        'ecma-376',
        'iso/iec',
        'the specification says',
      ]) {
        expect(lowered.contains(giveaway), isFalse,
            reason: '${c.code} reads as if it were quoting a source');
      }
    }
  });

  test('the Dart corpus and the Dart tracer know the same construct codes', () {
    final corpus = referenceConstructs.map((c) => c.code).toSet();
    final codes = ConstructCodes.all.toSet();
    expect(corpus.difference(codes), isEmpty,
        reason: 'the corpus carries constructs nothing produces');
    expect(codes.difference(corpus), isEmpty,
        reason: 'the tracer names codes the corpus cannot explain');
  });

  test('db/seed/reference.sql and the Dart settings carry the same values', () {
    final sql = stripComments(seedFile('reference.sql').readAsStringSync());
    final fromSql = <String, int>{};
    for (final statement in sqlStatements(sql)) {
      if (!statement.contains('INSERT INTO trace_setting')) {
        continue;
      }
      final strings = sqlStrings(statement);
      final value = RegExp(r",\s*(\d+),\s*'seed'").firstMatch(statement);
      expect(value, isNotNull, reason: 'no value in $statement');
      fromSql[strings[0]] = int.parse(value!.group(1)!);
    }
    expect(fromSql, isNotEmpty);
    expect(referenceSettings.length, fromSql.length);
    for (final setting in referenceSettings) {
      expect(setting.valueInt, fromSql[setting.key], reason: setting.key);
    }
  });

  test(
      'the Dart tracer produces, for the sample selections, the findings '
      'db/seed/demo.sql stores', () {
    final sql = stripComments(seedFile('demo.sql').readAsStringSync());

    // One entry per stored finding: reference, finding number, kind, code,
    // sheet, cell, depth, hidden.
    final stored = <String, List<String>>{};
    for (final statement in sqlStatements(sql)) {
      if (!statement.contains('INSERT INTO trace_finding')) {
        continue;
      }
      final head = RegExp(
              r"SELECT 1, r\.id, (\d+), '([a-z]+)', '([^']+)',\s*'([^']*)', '([^']*)', (\d+), (\d+),")
          .firstMatch(statement);
      final ref = RegExp(r"r\.reference = '([^']+)'").firstMatch(statement);
      expect(head, isNotNull, reason: 'cannot read the finding in $statement');
      expect(ref, isNotNull, reason: 'cannot read the trace in $statement');
      stored.putIfAbsent(ref!.group(1)!, () => <String>[]).add(
            '${head!.group(1)} ${head.group(2)} ${head.group(3)} '
            '${head.group(4)}!${head.group(5)} ${head.group(6)} ${head.group(7)}',
          );
    }
    expect(stored, isNotEmpty,
        reason: 'no INSERT INTO trace_finding was read out of demo.sql');

    final corpus = <String, Construct>{
      for (final c in referenceConstructs) c.code: c,
    };
    final settings = TraceSettings.from(referenceSettings);
    var sawAChain = false;
    var sawAnEmptyChain = false;

    for (final sample in sampleTraces) {
      final parsed = parseSelection(sample.selection, sampleGraph);
      expect(parsed.selection, isNotNull,
          reason: '${sample.reference}: ${parsed.errors}');
      final report =
          traceDownstream(sampleGraph, parsed.selection!, corpus, settings);
      final got = <String>[
        for (final f in report.all)
          '${f.findingNo} ${f.kind.wire} ${f.constructCode} '
              '${f.sheetName}!${f.cellRef} ${f.depth} ${f.hidden ? 1 : 0}',
      ];
      expect(got, stored[sample.reference] ?? <String>[],
          reason: '${sample.reference} (${sample.selection})');
      if (report.downstream.isEmpty) {
        sawAnEmptyChain = true;
      } else {
        sawAChain = true;
      }
    }

    // Both halves have to have been exercised, or an empty stored list and an
    // empty produced list would agree for no reason.
    expect(sawAChain, isTrue);
    expect(sawAnEmptyChain, isTrue);
  });

  test('the Dart tracer produces the detail and the evidence the SQL stores', () {
    final sql = stripComments(seedFile('demo.sql').readAsStringSync());
    final storedDetails = <String, List<String>>{};
    for (final statement in sqlStatements(sql)) {
      if (!statement.contains('INSERT INTO trace_finding')) {
        continue;
      }
      final ref = RegExp(r"r\.reference = '([^']+)'").firstMatch(statement);
      final strings = sqlStrings(statement);
      // kind, code, sheet, cell, detail, evidence, part, then the reference and
      // the code again in the WHERE clause.
      expect(strings.length, greaterThanOrEqualTo(9), reason: statement);
      storedDetails
          .putIfAbsent(ref!.group(1)!, () => <String>[])
          .add('${strings[4]}|${strings[5]}|${strings[6]}');
    }

    final corpus = <String, Construct>{
      for (final c in referenceConstructs) c.code: c,
    };
    final settings = TraceSettings.from(referenceSettings);
    for (final sample in sampleTraces) {
      final parsed = parseSelection(sample.selection, sampleGraph);
      final report =
          traceDownstream(sampleGraph, parsed.selection!, corpus, settings);
      final got = <String>[
        for (final f in report.all) '${f.detail}|${f.evidence}|${f.part}',
      ];
      expect(got, storedDetails[sample.reference] ?? <String>[],
          reason: sample.reference);
    }
  });

  test('every sample trace carries the marker that says it is made up', () {
    expect(sampleTraces, isNotEmpty);
    for (final sample in sampleTraces) {
      expect(sample.reference, startsWith(sampleReferencePrefix),
          reason: sample.reference);
    }
  });

  test('the sample marker is the same string on both sides', () {
    // scripts/verify.sh checks this against backend/domain as well. Here it is
    // checked against what the sample data actually uses, because a marker that
    // matches the Go constant but not the rows is still a marker that means
    // nothing.
    final sql = seedFile('demo.sql').readAsStringSync();
    expect(sql, contains("'${sampleReferencePrefix}0001'"));
  });
}
