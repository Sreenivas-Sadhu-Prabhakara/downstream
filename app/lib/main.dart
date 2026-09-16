import 'package:flutter/material.dart';

import 'data/api_client.dart';
import 'data/demo_api_client.dart';
import 'data/http_api_client.dart';
import 'screens/construct_book_screen.dart';
import 'screens/trace_screen.dart';
import 'screens/traces_screen.dart';
import 'theme.dart';

/// Whether this build is the browser demonstration.
///
/// The published page is compiled with `--dart-define=DEMO=true` and runs
/// against [DemoApiClient]; every other build talks to the Go service. The
/// screens above this line are identical either way.
const bool isDemoBuild = bool.fromEnvironment('DEMO');

/// The client this build uses.
ApiClient defaultApiClient() => isDemoBuild ? DemoApiClient() : HttpApiClient();

void main() => runApp(DownstreamApp(client: defaultApiClient()));

/// The app: a question about a workbook, the book of constructs it is answered
/// against, and the traces that were kept.
class DownstreamApp extends StatelessWidget {
  const DownstreamApp({required this.client, super.key});

  final ApiClient client;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'downstream',
      debugShowCheckedModeBanner: false,
      theme: buildTheme(lightPalette),
      darkTheme: buildTheme(darkPalette),
      builder: (context, child) {
        final palette = Theme.of(context).brightness == Brightness.dark
            ? darkPalette
            : lightPalette;
        return AppTheme(
          palette: palette,
          child: child ?? const SizedBox.shrink(),
        );
      },
      home: HomePage(client: client),
    );
  }
}

/// The three screens, kept alive side by side so switching away from a
/// half-typed selection does not throw it away.
class HomePage extends StatefulWidget {
  const HomePage({required this.client, super.key});

  final ApiClient client;

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  int _tab = 0;

  /// Bumped whenever a construct or a setting is written. The trace screen
  /// watches it and clears any report on screen, so an answer is never left
  /// standing under a corpus that has since changed.
  int _corpusRevision = 0;

  /// Bumped whenever a trace is kept, so the list reloads.
  int _tracesRevision = 0;

  @override
  Widget build(BuildContext context) {
    final screens = <Widget>[
      TraceScreen(
        client: widget.client,
        corpusRevision: _corpusRevision,
        onTraceSaved: () => setState(() => _tracesRevision++),
      ),
      ConstructBookScreen(
        client: widget.client,
        onChanged: () => setState(() => _corpusRevision++),
      ),
      TracesScreen(
        client: widget.client,
        tracesRevision: _tracesRevision,
      ),
    ];

    return Scaffold(
      body: SafeArea(
        child: IndexedStack(index: _tab, children: screens),
      ),
      bottomNavigationBar: NavigationBar(
        selectedIndex: _tab,
        onDestinationSelected: (i) => setState(() => _tab = i),
        destinations: const <NavigationDestination>[
          NavigationDestination(
            icon: Icon(Icons.account_tree_outlined),
            selectedIcon: Icon(Icons.account_tree),
            label: 'Trace',
          ),
          NavigationDestination(
            icon: Icon(Icons.menu_book_outlined),
            selectedIcon: Icon(Icons.menu_book),
            label: 'Construct book',
          ),
          NavigationDestination(
            icon: Icon(Icons.inventory_2_outlined),
            selectedIcon: Icon(Icons.inventory_2),
            label: 'Kept traces',
          ),
        ],
      ),
    );
  }
}
