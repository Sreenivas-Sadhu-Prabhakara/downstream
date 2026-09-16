import 'dart:convert';

import 'package:downstream_app/data/api_client.dart';
import 'package:downstream_app/data/http_api_client.dart';
import 'package:downstream_app/domain/models.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

/// The client that talks to the Go service.
///
/// These tests are about the wire: the paths it asks for, the profile header it
/// always sends, and what it does with the `{"errors":{...}}` envelope every
/// failure carries. A message that arrives without a field to hang it on is a
/// form that cannot say which input was wrong.
void main() {
  late List<http.Request> sent;

  HttpApiClient clientReturning(
    Object body, {
    int status = 200,
  }) {
    sent = <http.Request>[];
    return HttpApiClient(
      client: MockClient((request) async {
        sent.add(request);
        return http.Response(jsonEncode(body), status,
            headers: <String, String>{'content-type': 'application/json'});
      }),
    );
  }

  test('it says it cannot open a workbook of your own', () {
    expect(clientReturning(<String, dynamic>{}).canOpenAWorkbook, isFalse);
  });

  test('every request carries the profile the query will filter on', () async {
    final client = clientReturning(<String, dynamic>{'constructs': <dynamic>[]});
    await client.listConstructs();
    expect(sent.single.headers['X-Profile-Id'], '1');
  });

  test('listing the corpus asks for the switched-off rows only when told to',
      () async {
    var client = clientReturning(<String, dynamic>{'constructs': <dynamic>[]});
    await client.listConstructs();
    expect(sent.single.url.query, '');

    client = clientReturning(<String, dynamic>{'constructs': <dynamic>[]});
    await client.listConstructs(includeInactive: true);
    expect(sent.single.url.queryParameters['includeInactive'], 'true');
  });

  test('a construct comes back with its provenance and its scales', () async {
    final client = clientReturning(<String, dynamic>{
      'code': 'INDIRECT',
      'title': 'INDIRECT.',
      'disposition': 'declined',
      'tier': 1,
      'leavesOpen': 'Which cells this formula reads.',
      'guidance': 'Read it by hand.',
      'active': true,
      'source': 'seed',
    });
    final rows = await client.listConstructs();
    expect(rows, isEmpty, reason: 'this body has no constructs array');

    final one = await client.updateConstruct(
      'INDIRECT',
      const ConstructUpdate(
        title: 'INDIRECT.',
        tier: Tier.chainCut,
        leavesOpen: 'Which cells this formula reads.',
        guidance: 'Read it by hand.',
      ),
    );
    expect(one.disposition, Disposition.declined);
    expect(one.tier, Tier.chainCut);
    expect(one.source, Source.seed);
    expect(one.switchable, isTrue);
    expect(sent.last.url.path, '/api/constructs/INDIRECT');
    expect(sent.last.method, 'PUT');
  });

  test('retracing posts to the trace it is asking about', () async {
    final client = clientReturning(<String, dynamic>{
      'workbookName': 'sample-model.xlsx',
      'selection': 'Inputs!C4',
      'sheets': <String>['Inputs'],
      'unfollowed': <dynamic>[],
      'downstream': <dynamic>[],
      'terminals': <dynamic>[],
      'complete': true,
    });
    final report = await client.retrace(7, 'Inputs!C4');
    expect(sent.single.url.path, '/api/traces/7/retrace');
    expect(jsonDecode(sent.single.body)['selection'], 'Inputs!C4');
    expect(report.complete, isTrue);
    expect(report.sheets, <String>['Inputs']);
  });

  test('a field error keeps the field it belongs to', () async {
    final client = clientReturning(<String, dynamic>{
      'errors': <String, dynamic>{'selection': 'does not name cells on a sheet'},
    }, status: 400);

    await expectLater(
      client.retrace(1, 'C4'),
      throwsA(isA<ApiException>()
          .having((e) => e.statusCode, 'statusCode', 400)
          .having((e) => e.forField('selection'), 'selection',
              'does not name cells on a sheet')),
    );
  });

  test('a failure with no envelope still produces a message', () async {
    final client = clientReturning('not json at all', status: 500);
    await expectLater(
      client.listSettings(),
      throwsA(isA<ApiException>()
          .having((e) => e.forField('request'), 'request', isNotNull)),
    );
  });

  test('a service that is not running is told apart from one that refused',
      () async {
    final client = HttpApiClient(
      client: MockClient((_) async => throw http.ClientException('connection refused')),
    );
    await expectLater(
      client.listConstructs(),
      throwsA(isA<ApiException>().having((e) => e.isUnreachable, 'unreachable', isTrue)),
    );
  });

  test('keeping a trace names the trace its workbook comes from', () async {
    final client = clientReturning(<String, dynamic>{
      'id': 3,
      'reference': 'MINE-1',
      'title': 'Mine',
      'workbookName': 'sample-model.xlsx',
      'tracedOn': '2026-03-02',
      'selection': 'Inputs!C4',
    });
    final saved = await client.createTraceFrom(
      fromTraceId: 1,
      reference: 'MINE-1',
      title: 'Mine',
      selection: 'Inputs!C4',
      tracedOn: '2026-03-02',
    );
    expect(saved.id, 3);
    final body = jsonDecode(sent.single.body) as Map<String, dynamic>;
    expect(body['fromTraceId'], 1);
    expect(body.containsKey('workbookBase64'), isFalse,
        reason: 'the workbook is already on that machine');
  });
}
