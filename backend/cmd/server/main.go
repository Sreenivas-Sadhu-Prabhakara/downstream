// Command downstream answers one question about a spreadsheet: if I change
// these cells, what else in this workbook moves?
//
// It runs two ways from the same binary and the same corpus:
//
//	downstream book.xlsx 'Inputs!C4'   list everything downstream of those cells
//	downstream book.xlsx               list what it would not be able to follow
//	downstream                         serve the interface on localhost
//
// By default each finding is followed by its evidence and by the corpus row's
// own words. With --brief each finding is exactly one line, evidence included,
// which is the shape a build log or an editor wants.
//
// Both read the corpus out of the database, so a construct somebody has switched
// off or re-graded in the interface governs the command line from the next run
// on.
//
// Every run prints what it could not follow BEFORE it prints the answer. A chain
// that is quietly incomplete is worse than no chain, so the part that decides
// whether the rest can be trusted comes first.
//
// On every start it applies any unapplied migrations, then applies the reference
// seed, and only then does anything else. A start that cannot migrate or seed
// exits non-zero rather than working against a schema it is not sure of.
//
// The database is one SQLite file. There is nothing to install and nothing to
// start: point --db at a path, and if it does not exist yet it is created,
// migrated and seeded on the first run.
//
// Nothing here opens a network connection to anything. The workbook is read out
// of the bytes on disk and the corpus is compiled into the binary.
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/Sreenivas-Sadhu-Prabhakara/downstream/backend/api"
	"github.com/Sreenivas-Sadhu-Prabhakara/downstream/backend/domain"
	"github.com/Sreenivas-Sadhu-Prabhakara/downstream/backend/store"
)

// webAssets holds the compiled browser interface. The build script writes the
// web build into this directory before the binary is compiled; the file checked
// in is a placeholder that says so, so the server still builds and runs before
// the interface has ever been built.
//
//go:embed all:webdist
var webAssets embed.FS

const webAssetsDir = "webdist"

// minSQLiteVersion is the oldest library this app's SQL is valid against.
//
// It is not a guess. db/seed/reference.sql is written as
// ON CONFLICT ... DO UPDATE ... WHERE, which arrived in SQLite 3.24.0, and
// backend/store uses RETURNING, which arrived in 3.35.0. On anything older the
// seed would not parse, so the server says which library it actually has.
var minSQLiteVersion = [3]int{3, 35, 0}

// Exit codes. The command-line mode follows the convention a developer's other
// checkers already follow, and the thing it reports is completeness rather than
// findings: a chain with a thousand cells in it is a fine answer, and a chain
// with one construct this app could not follow is not.
const (
	// exitComplete means nothing was left unread and no chain was cut.
	exitComplete = 0
	// exitIncomplete means something could be hiding part of the answer: a
	// construct that was not followed, a cap that was reached, a workbook that
	// was too large to read.
	exitIncomplete = 1
	// exitError means the job could not be done at all.
	exitError = 2
)

func main() {
	os.Exit(run())
}

func run() int {
	var (
		addr     = flag.String("addr", "127.0.0.1:8080", "address to listen on; localhost by default")
		dbPath   = flag.String("db", defaultDBPath(), "path to the SQLite database file; it is created if it does not exist")
		seedMode = flag.String("seed", string(store.SeedNone), "which seeds to apply: none or demo")
		brief    = flag.Bool("brief", false, "print exactly one line per finding, evidence included, instead of the corpus wording under each")
	)
	flag.Usage = usage
	flag.Parse()

	if strings.TrimSpace(*dbPath) == "" {
		slog.Error("no database: pass --db with a path to a SQLite file")
		return exitError
	}
	mode, err := store.ParseSeedMode(*seedMode)
	if err != nil {
		slog.Error("bad flag", "err", err)
		return exitError
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	db, err := open(startCtx, *dbPath, mode)
	if err != nil {
		slog.Error("start", "err", err)
		return exitError
	}
	defer db.Close()

	// A workbook named on the command line puts this in tracing mode. No
	// arguments, and it serves.
	if args := flag.Args(); len(args) > 0 {
		code, err := traceFile(ctx, db, os.Stdout, args[0], args[1:],
			domain.TextOptions{Verbose: !*brief})
		if err != nil {
			slog.Error("trace", "err", err)
			return exitError
		}
		return code
	}

	if err := serve(ctx, db, *addr); err != nil {
		slog.Error("server stopped", "err", err)
		return exitError
	}
	return exitComplete
}

func usage() {
	out := flag.CommandLine.Output()
	fmt.Fprintf(out, `downstream: see what a change to these cells would move.

  downstream WORKBOOK SELECTION [SELECTION ...]   list everything downstream
  downstream WORKBOOK                             list what it cannot follow
  downstream                                      serve the interface on localhost

A selection names cells on a sheet: 'Inputs!C4', 'Op Build'!C10:C11, Model!A:A.
The sheet name is required; nothing is defaulted, because defaulting it would
answer a different question from the one you asked.

Three things are printed, in this order: the constructs this app would not
follow, the formulas downstream of your cells, and the charts, pivot sources,
print areas, workbook names, validation rules, conditional formats and tables
that sit at the end of the chain. The first comes first on purpose.

Each finding is printed with its evidence and the corpus row's wording beneath
it. With --brief each finding is exactly one line instead, evidence included.

Exit status: %d when the answer is complete, %d when something could be hiding
part of it, %d when the job could not be done at all.

Flags:
`, exitComplete, exitIncomplete, exitError)
	flag.PrintDefaults()
}

// open connects, migrates and seeds, in that order, and says which SQLite
// library did it.
func open(ctx context.Context, dbPath string, mode store.SeedMode) (*store.SQLite, error) {
	db, err := store.Open(ctx, dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	version, err := db.Version(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}
	slog.Info("database", "path", dbPath, "engine", "sqlite", "version", version)
	if err := checkSQLiteVersion(version); err != nil {
		db.Close()
		return nil, err
	}

	applied, err := store.Migrate(ctx, db.DB())
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if len(applied) > 0 {
		slog.Info("migrations applied", "versions", applied)
	}

	if err := store.Seed(ctx, db.DB(), mode); err != nil {
		db.Close()
		return nil, fmt.Errorf("seed: %w", err)
	}
	if mode == store.SeedDemo {
		slog.Warn("sample data was applied; every trace marked " + domain.SampleReferencePrefix + " is made up")
	}
	return db, nil
}

// traceFile is the command-line mode.
//
// It reads the workbook, traces it against the corpus in the database and writes
// the report. Nothing is saved: a trace from the command line is a question, not
// a record. The exit status is the answer to "is this whole", which is what a
// script downstream of this wants to branch on.
func traceFile(ctx context.Context, db *store.SQLite, out io.Writer, filename string, selections []string, opt domain.TextOptions) (int, error) {
	rows, err := db.ListConstructs(ctx, domain.DefaultProfileID, true)
	if err != nil {
		return exitError, err
	}
	corpus := domain.NewConstructSet(rows)

	settingRows, err := db.ListSettings(ctx, domain.DefaultProfileID)
	if err != nil {
		return exitError, err
	}
	settings := domain.TraceSettingsFrom(settingRows)

	data, err := os.ReadFile(filename)
	if err != nil {
		return exitError, fmt.Errorf("read %s: %w", filename, err)
	}
	graph, err := domain.ParseWorkbook(data, settings)
	if err != nil {
		return exitError, fmt.Errorf("read %s: %w", filename, err)
	}

	var sel domain.Selection
	if len(selections) > 0 {
		var errs domain.FieldErrors
		sel, errs = domain.ParseSelection(strings.Join(selections, ", "), graph)
		if !errs.OK() {
			return exitError, fmt.Errorf("%s: %w", filename, errs.Err())
		}
	} else {
		// No cells named. The chain is then empty by construction, and what is
		// left is the part of the report that is about the workbook rather than
		// about a selection: everything this app would not be able to follow.
		sel = domain.Selection{Text: "nothing in particular — no cells were named"}
		if _, err := io.WriteString(out,
			"No cells were named, so nothing below is a chain. What follows is every\n"+
				"construct in this workbook that a trace would not be able to follow.\n\n"); err != nil {
			return exitError, err
		}
	}

	rep := domain.TraceDownstream(graph, sel, corpus, settings)
	rep.WorkbookName = filepath.Base(filename)
	text := domain.NewTextReport(rep, graph, corpus)
	if _, err := io.WriteString(out, text.Text(opt)); err != nil {
		return exitError, err
	}

	if rep.TooLarge {
		// A workbook nothing read is not a workbook with nothing in it.
		// Reporting it as one is the worst answer available, so it is an error
		// status even though there is nothing to show.
		return exitError, fmt.Errorf("%s was not read: it is %d bytes and the limit is %d",
			filename, rep.SizeBytes, rep.LimitBytes)
	}
	if !rep.Complete() {
		return exitIncomplete, nil
	}
	return exitComplete, nil
}

// serve runs the HTTP API and the browser interface until the context is
// cancelled.
func serve(ctx context.Context, db *store.SQLite, addr string) error {
	web, err := webHandler()
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           api.NewServer(db, api.WithLogger(slog.Default()), api.WithWebUI(web)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
			return
		}
		serveErr <- nil
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	}
}

// checkSQLiteVersion refuses to run against a library whose SQL this app's
// files are not valid against. It is checked at start rather than assumed,
// because the failure it prevents would otherwise arrive as an unreadable parse
// error in the middle of a seed file.
func checkSQLiteVersion(version string) error {
	got, err := parseSQLiteVersion(version)
	if err != nil {
		return err
	}
	for i := range got {
		if got[i] > minSQLiteVersion[i] {
			return nil
		}
		if got[i] < minSQLiteVersion[i] {
			return fmt.Errorf("this build carries SQLite %s, and the SQL in db/ needs %d.%d.%d or newer",
				version, minSQLiteVersion[0], minSQLiteVersion[1], minSQLiteVersion[2])
		}
	}
	return nil
}

func parseSQLiteVersion(version string) ([3]int, error) {
	var out [3]int
	parts := strings.SplitN(strings.TrimSpace(version), ".", 3)
	if len(parts) != 3 {
		return out, fmt.Errorf("cannot read the SQLite version %q", version)
	}
	for i, p := range parts {
		var n int
		if _, err := fmt.Sscanf(p, "%d", &n); err != nil {
			return out, fmt.Errorf("cannot read the SQLite version %q: %w", version, err)
		}
		out[i] = n
	}
	return out, nil
}

// defaultDBPath is where the database lives when nobody says otherwise: a
// directory named after this program under the user's own config directory,
// which is ~/Library/Application Support on macOS and $XDG_CONFIG_HOME (or
// ~/.config) on Linux.
//
// The name comes from the main module's path rather than from a string typed in
// here, so a copy of this template carries its own name without anyone having
// to remember to change it.
func defaultDBPath() string {
	name := moduleName()
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		// No config directory to speak of: fall back to the working directory
		// rather than inventing an absolute path somewhere the user cannot see.
		return name + ".db"
	}
	return filepath.Join(dir, name, name+".db")
}

// moduleName is the last element of the main module's path, or "downstream" if
// the binary carries no build information.
func moduleName() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Path == "" {
		return "downstream"
	}
	parts := strings.Split(info.Main.Path, "/")
	last := parts[len(parts)-1]
	if last == "" {
		return "downstream"
	}
	return last
}

// webHandler serves the embedded browser interface. A path that names no file
// falls back to index.html, so a deep link into the interface loads it rather
// than returning a 404.
func webHandler() (http.Handler, error) {
	assets, err := fs.Sub(webAssets, webAssetsDir)
	if err != nil {
		return nil, fmt.Errorf("read the embedded web build: %w", err)
	}
	files := http.FileServerFS(assets)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" || name == "." {
			name = "index.html"
		}
		if _, err := fs.Stat(assets, name); err != nil {
			r = r.Clone(r.Context())
			r.URL.Path = "/"
		}
		files.ServeHTTP(w, r)
	}), nil
}
