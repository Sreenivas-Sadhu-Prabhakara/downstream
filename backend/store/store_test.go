package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/Sreenivas-Sadhu-Prabhakara/downstream/backend/domain"
	"github.com/Sreenivas-Sadhu-Prabhakara/downstream/db"
)

// Every test in this file runs against a real database, and none of them skips.
//
// That is the whole point of the SQLite edition: the database is a file this
// process creates in t.TempDir(), so there is no server to install, no
// container to wait for and no DATABASE_URL to set. A test that would have been
// skipped for want of a server is a test that was not run.
//
// backend/domain has no test in it that needs any of this, which is the point
// of the split: the reader and the trace are tested with no database at all.

const profileOne = domain.DefaultProfileID

// freshStore returns a store onto a brand-new, empty database file. Each test
// gets its own file, so the order tests run in cannot matter.
func freshStore(t *testing.T) *SQLite {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})
	return st
}

// migrated returns a store with every migration applied and nothing seeded.
func migrated(t *testing.T) *SQLite {
	t.Helper()
	st := freshStore(t)
	if _, err := Migrate(context.Background(), st.DB()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return st
}

// seeded returns a store with every migration applied and the reference seed
// applied once.
func seeded(t *testing.T) *SQLite {
	t.Helper()
	st := migrated(t)
	if err := Seed(context.Background(), st.DB(), SeedNone); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return st
}

// mustDate parses a fixture date and fails the test rather than discarding the
// error.
func mustDate(t *testing.T, s string) domain.Date {
	t.Helper()
	d, err := domain.ParseDate(s)
	if err != nil {
		t.Fatalf("fixture date %q: %v", s, err)
	}
	return d
}

func countRows(t *testing.T, st *SQLite, query string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := st.DB().QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count (%s): %v", query, err)
	}
	return n
}

func tableExists(t *testing.T, st *SQLite, name string) bool {
	t.Helper()
	var n int64
	if err := st.DB().QueryRowContext(context.Background(),
		`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n); err != nil {
		t.Fatalf("look up %s: %v", name, err)
	}
	return n == 1
}

// migrationFileCount is how many files db/migrations holds, read from the
// embedded filesystem rather than hard-coded, so adding a migration does not
// silently make the test assert the old number.
func migrationFileCount(t *testing.T) int {
	t.Helper()
	files, err := migrationFiles(db.Migrations, db.MigrationsDir)
	if err != nil {
		t.Fatalf("list migrations: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("db/migrations is empty")
	}
	return len(files)
}

// --- the engine ------------------------------------------------------------

// The three things SQLite will not do unless asked, each of which silently
// changes what every other test in this file proves.
func TestOpen_SetsThePragmasTheSchemaDependsOn(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	// Foreign keys are OFF by default in SQLite. Without this pragma the
	// composite tenancy keys in db/migrations are decoration, and
	// TestStore_CrossTenantInsertMustFail below would pass for no reason.
	var fk int
	if err := st.DB().QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&fk); err != nil {
		t.Fatalf("read foreign_keys: %v", err)
	}
	if fk != 1 {
		t.Fatalf("foreign_keys is %d, want 1: no foreign key in this schema is being enforced", fk)
	}

	var mode string
	if err := st.DB().QueryRowContext(ctx, `PRAGMA journal_mode`).Scan(&mode); err != nil {
		t.Fatalf("read journal_mode: %v", err)
	}
	if mode != "wal" {
		t.Fatalf("journal_mode is %q, want \"wal\"", mode)
	}

	// One connection, so two writers cannot race for SQLite's database-wide
	// write lock and turn a save into SQLITE_BUSY.
	if got := st.DB().Stats().MaxOpenConnections; got != 1 {
		t.Fatalf("MaxOpenConnections is %d, want 1", got)
	}
}

// The reference seed's merge rule is written as ON CONFLICT ... DO UPDATE ...
// WHERE, which SQLite gained in 3.24.0, and this package uses RETURNING, which
// arrived in 3.35.0. The version is asserted rather than assumed, and printed,
// because on an older library the seed would fail to parse at run time.
func TestVersion_IsNewEnoughForTheSQLThisAppShips(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	v, err := st.Version(ctx)
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	t.Logf("bundled SQLite version: %s", v)

	var major, minor, patch int
	if _, err := fmt.Sscanf(v, "%d.%d.%d", &major, &minor, &patch); err != nil {
		t.Fatalf("cannot read the version %q: %v", v, err)
	}
	if major < 3 || (major == 3 && minor < 35) {
		t.Fatalf("SQLite %d.%d.%d is too old: ON CONFLICT ... DO UPDATE needs 3.24 "+
			"and RETURNING needs 3.35", major, minor, patch)
	}

	// And both features are exercised against the real schema, not just
	// version-checked. A version string is a claim; this is the thing itself.
	if _, err := st.DB().ExecContext(ctx, `
		INSERT INTO trace_setting (profile_id, setting_key, label, unit, value_int, source)
		VALUES (?, 'version_probe', 'Probe', 'count', 1, 'seed')
		ON CONFLICT (profile_id, setting_key) DO UPDATE
		   SET value_int = excluded.value_int
		 WHERE trace_setting.source = 'seed'`, profileOne); err != nil {
		t.Fatalf("ON CONFLICT ... DO UPDATE ... WHERE is not available: %v", err)
	}
	var got int64
	if err := st.DB().QueryRowContext(ctx,
		`UPDATE trace_setting SET value_int = 2
		  WHERE profile_id = ? AND setting_key = 'version_probe'
		 RETURNING value_int`, profileOne).Scan(&got); err != nil {
		t.Fatalf("RETURNING is not available: %v", err)
	}
	if got != 2 {
		t.Fatalf("RETURNING gave %d, want 2", got)
	}
}

// --- migrations ------------------------------------------------------------

// Every constraint test in this file rests on the migrations having applied, so
// this is the first thing asserted. A constraint test that runs against a
// database whose migration failed proves nothing.
func TestMigrate_AppliesToAnEmptyDatabase(t *testing.T) {
	st := freshStore(t)
	ctx := context.Background()

	applied, err := Migrate(ctx, st.DB())
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	want := migrationFileCount(t)
	if len(applied) != want {
		t.Fatalf("applied %d migrations (%v), want %d", len(applied), applied, want)
	}
	if n := countRows(t, st, `SELECT count(*) FROM schema_migrations`); n != int64(want) {
		t.Fatalf("schema_migrations holds %d rows, want %d", n, want)
	}

	// Every table the app needs exists, and the profile every foreign key
	// points at is there.
	for _, table := range []string{"profiles", "construct_rule", "trace_setting", "trace_run", "trace_finding"} {
		if !tableExists(t, st, table) {
			t.Fatalf("table %s was not created", table)
		}
	}
	if n := countRows(t, st, `SELECT count(*) FROM profiles WHERE id = 1 AND name = 'default'`); n != 1 {
		t.Fatal("migration 0001 did not create the default profile")
	}

	// Schema only: the migration seeds nothing but that one profile.
	if n := countRows(t, st, `SELECT count(*) FROM construct_rule`); n != 0 {
		t.Fatalf("migrations inserted %d construct_rule rows; reference data belongs in db/seed", n)
	}
}

func TestMigrate_IsIdempotent(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	type ledgerRow struct {
		version   string
		appliedAt string
	}
	read := func() []ledgerRow {
		rows, err := st.DB().QueryContext(ctx, `SELECT version, applied_at FROM schema_migrations ORDER BY version`)
		if err != nil {
			t.Fatalf("read ledger: %v", err)
		}
		defer rows.Close()
		var out []ledgerRow
		for rows.Next() {
			var r ledgerRow
			if err := rows.Scan(&r.version, &r.appliedAt); err != nil {
				t.Fatalf("scan ledger: %v", err)
			}
			out = append(out, r)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("read ledger: %v", err)
		}
		return out
	}

	before := read()
	applied, err := Migrate(ctx, st.DB())
	if err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("second run applied %v, want nothing", applied)
	}
	after := read()
	if len(before) != len(after) {
		t.Fatalf("ledger went from %d rows to %d", len(before), len(after))
	}
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("ledger row %d changed: %+v -> %+v", i, before[i], after[i])
		}
	}
}

// A migration that fails must leave nothing behind: not a partial object, not a
// ledger row. One transaction per file is what guarantees it, and SQLite honours
// it for schema changes as well as for rows.
func TestMigrate_FailingFileLeavesNothingBehind(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	// The first statement succeeds and the second does not. The object the
	// first one creates is a view rather than a table, so this fixture does not
	// put a stray DDL statement anywhere outside db/.
	broken := fstest.MapFS{
		"migrations/0002_broken.sql": &fstest.MapFile{Data: []byte(
			"CREATE VIEW half_applied_view AS SELECT 1 AS one;\n" +
				"THIS IS NOT SQL;\n")},
	}
	applied, err := MigrateFS(ctx, st.DB(), broken, db.MigrationsDir, db.SchemaMigrationsDDL)
	if err == nil {
		t.Fatal("a broken migration was accepted")
	}
	if len(applied) != 0 {
		t.Fatalf("applied %v before failing, want nothing", applied)
	}
	if n := countRows(t, st, `SELECT count(*) FROM schema_migrations WHERE version = '0002'`); n != 0 {
		t.Fatal("the failed migration was recorded in schema_migrations")
	}
	if n := countRows(t, st,
		`SELECT count(*) FROM sqlite_master WHERE type = 'view' AND name = 'half_applied_view'`); n != 0 {
		t.Fatal("the failed migration left an object behind; the file was not one transaction")
	}
}

func TestMigrate_RejectsMisnamedAndDuplicateFiles(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	tests := []struct {
		name string
		fsys fstest.MapFS
	}{
		{
			"a file with no version prefix",
			fstest.MapFS{"migrations/add_index.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}},
		},
		{
			"a version prefix that is not four digits",
			fstest.MapFS{"migrations/2_init.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}},
		},
		{
			"two files sharing a version",
			fstest.MapFS{
				"migrations/0002_one.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
				"migrations/0002_two.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := MigrateFS(ctx, st.DB(), tc.fsys, db.MigrationsDir, db.SchemaMigrationsDDL); err == nil {
				t.Fatal("accepted, want an error")
			}
		})
	}
}

// --- the reference seed ----------------------------------------------------

func TestReferenceSeed_IsIdempotent(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	// Compare values row by row, not just counts: a seed that quietly rewrote a
	// value would keep the count identical.
	type snapshot struct {
		key  string
		text string
	}
	read := func(query string) []snapshot {
		rows, err := st.DB().QueryContext(ctx, query)
		if err != nil {
			t.Fatalf("snapshot: %v", err)
		}
		defer rows.Close()
		var out []snapshot
		for rows.Next() {
			var s snapshot
			if err := rows.Scan(&s.key, &s.text); err != nil {
				t.Fatalf("snapshot scan: %v", err)
			}
			out = append(out, s)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("snapshot: %v", err)
		}
		return out
	}

	const constructSQL = `SELECT code,
	                             title || '|' || disposition || '|' || tier || '|' ||
	                             leaves_open || '|' || guidance || '|' || active || '|' ||
	                             source || '|' || updated_at
	                        FROM construct_rule ORDER BY code`
	const settingSQL = `SELECT setting_key,
	                           label || '|' || unit || '|' || value_int || '|' || source || '|' || updated_at
	                      FROM trace_setting ORDER BY setting_key`

	constructsBefore, settingsBefore := read(constructSQL), read(settingSQL)
	if len(constructsBefore) == 0 || len(settingsBefore) == 0 {
		t.Fatal("the reference seed produced no rows; it is supposed to be the app's onboarding")
	}

	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("second seed: %v", err)
	}

	constructsAfter, settingsAfter := read(constructSQL), read(settingSQL)
	if len(constructsBefore) != len(constructsAfter) || len(settingsBefore) != len(settingsAfter) {
		t.Fatalf("row counts changed: constructs %d->%d, settings %d->%d",
			len(constructsBefore), len(constructsAfter), len(settingsBefore), len(settingsAfter))
	}
	for i := range constructsBefore {
		if constructsBefore[i] != constructsAfter[i] {
			t.Errorf("construct %s changed on re-seed:\n before %s\n  after %s",
				constructsBefore[i].key, constructsBefore[i].text, constructsAfter[i].text)
		}
	}
	for i := range settingsBefore {
		if settingsBefore[i] != settingsAfter[i] {
			t.Errorf("setting %s changed on re-seed:\n before %s\n  after %s",
				settingsBefore[i].key, settingsBefore[i].text, settingsAfter[i].text)
		}
	}

	// Every seeded row is marked as the shipped default until somebody edits it.
	if n := countRows(t, st, `SELECT count(*) FROM construct_rule WHERE source <> 'seed'`); n != 0 {
		t.Fatalf("%d freshly seeded construct rows are not marked 'seed'", n)
	}
}

// The merge rule, in one test.
//
// A corrected default must reach somebody who never touched that row, and must
// never overwrite somebody who deliberately changed it. Both halves are asserted
// in the same run: if only the first were checked, the test would pass just as
// well on a seed that does nothing at all.
func TestReferenceSeed_ProvenanceMerge(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	const edited = domain.ConstructIndirect
	const untouched = domain.ConstructOffset

	before, err := st.GetConstruct(ctx, profileOne, edited)
	if err != nil {
		t.Fatalf("get %s: %v", edited, err)
	}
	if before.Source != domain.SourceSeed {
		t.Fatalf("%s starts as %q, want %q", edited, before.Source, domain.SourceSeed)
	}

	// Somebody re-grades a construct and rewrites what it leaves open. Any write
	// through the store flips the row to the user's, permanently.
	const myWords = "In our models this always points at the rate table."
	afterEdit, err := st.UpdateConstruct(ctx, profileOne, edited, domain.ConstructUpdate{
		Title: before.Title, Tier: domain.TierWiderThanAsked,
		LeavesOpen: myWords, Guidance: before.Guidance,
	})
	if err != nil {
		t.Fatalf("update %s: %v", edited, err)
	}
	if afterEdit.Source != domain.SourceUser {
		t.Fatalf("after a write %s is %q, want %q", edited, afterEdit.Source, domain.SourceUser)
	}

	// A sibling row is left as it was found, but its shipped value is changed
	// underneath, standing in for a new version of the app arriving with better
	// wording. Its source stays 'seed', because nobody edited it.
	shipped, err := st.GetConstruct(ctx, profileOne, untouched)
	if err != nil {
		t.Fatalf("get %s: %v", untouched, err)
	}
	if _, err := st.DB().ExecContext(ctx,
		`UPDATE construct_rule SET leaves_open = ?, tier = ? WHERE profile_id = ? AND code = ?`,
		"stale wording from an older version", 3, profileOne, untouched); err != nil {
		t.Fatalf("stale the untouched row: %v", err)
	}

	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("re-seed: %v", err)
	}

	// The edited row survived, and is still theirs.
	gotEdited, err := st.GetConstruct(ctx, profileOne, edited)
	if err != nil {
		t.Fatalf("get %s: %v", edited, err)
	}
	if gotEdited.LeavesOpen != myWords {
		t.Errorf("the re-seed overwrote an edited row: %s reads %q", edited, gotEdited.LeavesOpen)
	}
	if gotEdited.Tier != domain.TierWiderThanAsked {
		t.Errorf("the re-seed reset an edited tier: %s is %d", edited, gotEdited.Tier)
	}
	if gotEdited.Source != domain.SourceUser {
		t.Errorf("the re-seed reset provenance: %s is %q, want %q",
			edited, gotEdited.Source, domain.SourceUser)
	}

	// The untouched row did get the shipped values back, so this test cannot
	// pass by the seed being a no-op.
	gotUntouched, err := st.GetConstruct(ctx, profileOne, untouched)
	if err != nil {
		t.Fatalf("get %s: %v", untouched, err)
	}
	if gotUntouched.LeavesOpen != shipped.LeavesOpen {
		t.Errorf("the re-seed did not update an untouched row: %s reads %q, want %q",
			untouched, gotUntouched.LeavesOpen, shipped.LeavesOpen)
	}
	if gotUntouched.Tier != shipped.Tier {
		t.Errorf("the re-seed did not update an untouched tier: %s is %d, want %d",
			untouched, gotUntouched.Tier, shipped.Tier)
	}
	if gotUntouched.Source != domain.SourceSeed {
		t.Errorf("%s is %q, want %q", untouched, gotUntouched.Source, domain.SourceSeed)
	}
}

// A setting somebody changed is protected by the same rule.
func TestReferenceSeed_ProtectsAnEditedSetting(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	updated, err := st.UpdateSetting(ctx, profileOne, domain.SettingMaxDepth, 7)
	if err != nil {
		t.Fatalf("update setting: %v", err)
	}
	if updated.Source != domain.SourceUser {
		t.Fatalf("after a write the setting is %q, want %q", updated.Source, domain.SourceUser)
	}

	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("re-seed: %v", err)
	}

	settings, err := st.ListSettings(ctx, profileOne)
	if err != nil {
		t.Fatalf("list settings: %v", err)
	}
	for _, s := range settings {
		if s.Key != domain.SettingMaxDepth {
			continue
		}
		if s.ValueInt != 7 || s.Source != domain.SourceUser {
			t.Fatalf("the re-seed overwrote an edited setting: %+v", s)
		}
		return
	}
	t.Fatalf("%s is missing from the settings table", domain.SettingMaxDepth)
}

// A construct somebody switched off stays switched off. Switching off is the
// deletion here for exactly this reason: a deleted row would be resurrected by
// the next seed.
func TestReferenceSeed_DoesNotSwitchAConstructBackOn(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	if _, err := st.SetConstructActive(ctx, profileOne, domain.ConstructConditionalFormat, false); err != nil {
		t.Fatalf("switch off: %v", err)
	}
	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("re-seed: %v", err)
	}

	c, err := st.GetConstruct(ctx, profileOne, domain.ConstructConditionalFormat)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if c.Active {
		t.Fatal("the re-seed switched a construct back on")
	}

	active, err := st.ListConstructs(ctx, profileOne, false)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	for _, x := range active {
		if x.Code == domain.ConstructConditionalFormat {
			t.Fatal("a switched-off construct is still listed as in use")
		}
	}
	all, err := st.ListConstructs(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if len(all) != len(active)+1 {
		t.Fatalf("listing with switched-off rows gave %d, in-use gave %d", len(all), len(active))
	}
}

// The corpus in the database is the corpus the reader knows about. A row with no
// code behind it is a promise nothing keeps; a code with no row produces a
// finding that cannot be explained or switched off.
func TestReferenceSeed_CarriesEveryCodeTheReaderProduces(t *testing.T) {
	st := seeded(t)
	rows, err := st.ListConstructs(context.Background(), profileOne, true)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	inDB := map[string]bool{}
	for _, c := range rows {
		inDB[c.Code] = true
	}
	if len(inDB) != len(domain.AllConstructCodes) {
		t.Errorf("the database carries %d constructs and the reader produces %d",
			len(inDB), len(domain.AllConstructCodes))
	}
	for _, code := range domain.AllConstructCodes {
		if !inDB[code] {
			t.Errorf("the reader produces %s and the seeded corpus has no row for it", code)
		}
	}
}

// --- the demo seed ---------------------------------------------------------

func TestDemoSeed_IsOptIn(t *testing.T) {
	st := migrated(t)
	ctx := context.Background()

	if err := Seed(ctx, st.DB(), SeedNone); err != nil {
		t.Fatalf("seed none: %v", err)
	}
	if n := countRows(t, st, `SELECT count(*) FROM trace_run`); n != 0 {
		t.Fatalf("%d sample traces appeared without --seed=demo", n)
	}
	if n := countRows(t, st, `SELECT count(*) FROM trace_finding`); n != 0 {
		t.Fatalf("%d sample findings appeared without --seed=demo", n)
	}
	if n := countRows(t, st, `SELECT count(*) FROM construct_rule`); n == 0 {
		t.Fatal("the reference seed did not run")
	}

	if err := Seed(ctx, st.DB(), SeedDemo); err != nil {
		t.Fatalf("seed demo: %v", err)
	}
	traces := countRows(t, st, `SELECT count(*) FROM trace_run`)
	findings := countRows(t, st, `SELECT count(*) FROM trace_finding`)
	if traces == 0 || findings == 0 {
		t.Fatalf("--seed=demo produced %d traces and %d findings", traces, findings)
	}

	// Demo rows stand for somebody's own traces, so they must not masquerade as
	// shipped defaults.
	if n := countRows(t, st, `SELECT count(*) FROM trace_run WHERE source <> 'user'`); n != 0 {
		t.Fatalf("%d sample traces are marked as seed data", n)
	}
	// They are also self-evidently fictional.
	if n := countRows(t, st, `SELECT count(*) FROM trace_run WHERE reference NOT LIKE 'DEMO-%'`); n != 0 {
		t.Fatalf("%d sample traces are not labelled as samples", n)
	}

	// Applying it again changes nothing.
	if err := Seed(ctx, st.DB(), SeedDemo); err != nil {
		t.Fatalf("second seed demo: %v", err)
	}
	if got := countRows(t, st, `SELECT count(*) FROM trace_run`); got != traces {
		t.Fatalf("re-running the demo seed took traces from %d to %d", traces, got)
	}
	if got := countRows(t, st, `SELECT count(*) FROM trace_finding`); got != findings {
		t.Fatalf("re-running the demo seed took findings from %d to %d", findings, got)
	}
}

// The workbook stored in db/seed/demo.sql is the one backend/domain builds from
// its parts. If either side is edited without the other, this goes red rather
// than the shipped sample quietly becoming a different file from the tested one.
func TestDemoSeed_StoresTheSampleWorkbookItself(t *testing.T) {
	st := demoSeeded(t)
	ctx := context.Background()

	traces, err := st.ListTraces(ctx, profileOne, 0)
	if err != nil {
		t.Fatalf("list traces: %v", err)
	}
	if len(traces) == 0 {
		t.Fatal("the demo seed produced no traces")
	}
	want := domain.SampleWorkbook()
	if len(want) == 0 {
		t.Fatal("the sample workbook could not be built")
	}
	for _, listed := range traces {
		full, err := st.GetTrace(ctx, profileOne, listed.ID)
		if err != nil {
			t.Fatalf("get trace %d: %v", listed.ID, err)
		}
		if !bytes.Equal(full.Workbook, want) {
			t.Errorf("%s stores %d bytes of workbook and backend/domain builds %d; they are not the same file",
				full.Reference, len(full.Workbook), len(want))
		}
		if full.WorkbookName != domain.SampleWorkbookName {
			t.Errorf("%s calls the workbook %q, want %q", full.Reference, full.WorkbookName, domain.SampleWorkbookName)
		}
	}
}

// Every finding db/seed/demo.sql stores is one the tracer produces from the
// stored bytes. Nothing in the sample is typed out by hand.
func TestDemoSeed_FindingsAreWhatTheTracerProduces(t *testing.T) {
	st := demoSeeded(t)
	ctx := context.Background()

	rows, err := st.ListConstructs(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list constructs: %v", err)
	}
	corpus := domain.NewConstructSet(rows)
	settingRows, err := st.ListSettings(ctx, profileOne)
	if err != nil {
		t.Fatalf("list settings: %v", err)
	}
	settings := domain.TraceSettingsFrom(settingRows)

	traces, err := st.ListTraces(ctx, profileOne, 0)
	if err != nil {
		t.Fatalf("list traces: %v", err)
	}
	if len(traces) < 2 {
		t.Fatalf("the demo seed carries %d traces; one of them has to be a selection nothing reads", len(traces))
	}

	sawAChain, sawAnEmptyChain := false, false
	for _, listed := range traces {
		full, err := st.GetTrace(ctx, profileOne, listed.ID)
		if err != nil {
			t.Fatalf("get trace %d: %v", listed.ID, err)
		}
		g, err := domain.ParseWorkbook(full.Workbook, settings)
		if err != nil {
			t.Fatalf("%s: re-read the stored workbook: %v", full.Reference, err)
		}
		sel, errs := domain.ParseSelection(full.SelectionText, g)
		if !errs.OK() {
			t.Fatalf("%s: the stored selection %q does not read: %v", full.Reference, full.SelectionText, errs)
		}
		rep := domain.TraceDownstream(g, sel, corpus, settings)
		fresh := domain.FlattenReport(rep, g, corpus)

		if len(fresh) != len(full.Findings) {
			t.Fatalf("%s stores %d findings and the tracer produces %d",
				full.Reference, len(full.Findings), len(fresh))
		}
		for i, want := range fresh {
			got := full.Findings[i]
			if got.FindingNo != want.FindingNo || got.Kind != want.Kind ||
				got.ConstructCode != want.ConstructCode || got.SheetName != want.SheetName ||
				got.CellRef != want.CellRef || got.Depth != want.Depth ||
				got.Hidden != want.Hidden || got.Detail != want.Detail ||
				got.Evidence != want.Evidence || got.Part != want.Part {
				t.Errorf("%s finding %d:\n stored %+v\n  fresh %+v", full.Reference, want.FindingNo, got, want)
			}
		}

		// And the stored counts are the counts of the stored rows.
		var stored domain.Trace
		stored.CountsFrom(rep)
		if full.DownstreamCount != stored.DownstreamCount ||
			full.UnfollowedCount != stored.UnfollowedCount ||
			full.TerminalCount != stored.TerminalCount ||
			full.HiddenCount != stored.HiddenCount ||
			full.Complete != stored.Complete {
			t.Errorf("%s: the stored counts are %d/%d/%d hidden %d complete %v; the tracer gives %d/%d/%d hidden %d complete %v",
				full.Reference, full.DownstreamCount, full.UnfollowedCount, full.TerminalCount,
				full.HiddenCount, full.Complete,
				stored.DownstreamCount, stored.UnfollowedCount, stored.TerminalCount,
				stored.HiddenCount, stored.Complete)
		}
		if stored.DownstreamCount > 0 {
			sawAChain = true
		} else {
			sawAnEmptyChain = true
		}
	}
	// Both shapes are in the sample, so an empty stored list and an empty
	// produced list cannot agree for no reason.
	if !sawAChain || !sawAnEmptyChain {
		t.Error("the sample traces must include one with a chain and one with none")
	}
}

// Every finding in the shipped sample quotes text that is really in the sample
// workbook. A finding that quotes something the file does not contain is the
// worst thing this app could ship.
func TestDemoSeed_EveryFindingQuotesTheSampleWorkbook(t *testing.T) {
	st := demoSeeded(t)
	ctx := context.Background()

	traces, err := st.ListTraces(ctx, profileOne, 0)
	if err != nil {
		t.Fatalf("list traces: %v", err)
	}
	checked := 0
	for _, listed := range traces {
		full, err := st.GetTrace(ctx, profileOne, listed.ID)
		if err != nil {
			t.Fatalf("get trace %d: %v", listed.ID, err)
		}
		for _, f := range full.Findings {
			if f.Evidence == "" || f.Evidence == f.Part {
				continue
			}
			part, ok := domain.SamplePart(f.Part)
			if !ok {
				t.Errorf("%s finding %d names the part %q, which is not in the sample workbook",
					full.Reference, f.FindingNo, f.Part)
				continue
			}
			escaped := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(f.Evidence)
			if !strings.Contains(part, f.Evidence) && !strings.Contains(part, escaped) {
				t.Errorf("%s finding %d quotes %q, which is not in %s",
					full.Reference, f.FindingNo, f.Evidence, f.Part)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no sample finding carried any evidence, so this proves nothing")
	}
	t.Logf("%d sample findings checked against the bytes they were read from", checked)
}

// --- the store -------------------------------------------------------------

func TestStore_CreateAndReadBackATrace(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	rep, findings, workbook := traceTheSample(t, st)
	in := domain.TraceInput{
		Reference: "TRACE-0001", Title: "Before I widen the volume column",
		WorkbookName: domain.SampleWorkbookName, TracedOn: mustDate(t, "2026-03-02"),
		SelectionText: domain.SampleSelection, Workbook: workbook,
	}
	if errs := in.Validate(); !errs.OK() {
		t.Fatalf("the fixture does not validate: %v", errs)
	}

	saved, err := st.CreateTrace(ctx, profileOne, in, rep, findings)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if saved.ID == 0 {
		t.Fatal("the saved trace has no id")
	}
	if saved.Provenance != domain.SourceUser {
		t.Errorf("a saved trace is %q, want %q", saved.Provenance, domain.SourceUser)
	}

	read, err := st.GetTrace(ctx, profileOne, saved.ID)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if read.Reference != in.Reference || read.SelectionText != in.SelectionText {
		t.Errorf("read back %+v, want the reference and selection that went in", read)
	}
	if !bytes.Equal(read.Workbook, workbook) {
		t.Errorf("read back %d bytes of workbook, want %d", len(read.Workbook), len(workbook))
	}
	if len(read.Findings) != len(findings) {
		t.Fatalf("read back %d findings, want %d", len(read.Findings), len(findings))
	}
	for i, want := range findings {
		got := read.Findings[i]
		if got.ConstructCode != want.ConstructCode || got.Kind != want.Kind ||
			got.CellRef != want.CellRef || got.LeavesOpen != want.LeavesOpen {
			t.Errorf("finding %d read back as %+v, want %+v", i+1, got, want)
		}
	}
	if read.IsSample() {
		t.Error("a trace of somebody's own workbook is marked as a sample")
	}
}

func TestStore_DuplicateTraceReferenceIsRejected(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	rep, findings, workbook := traceTheSample(t, st)
	in := domain.TraceInput{
		Reference: "TRACE-0001", Title: "One", WorkbookName: domain.SampleWorkbookName,
		TracedOn: mustDate(t, "2026-03-02"), SelectionText: domain.SampleSelection, Workbook: workbook,
	}
	if _, err := st.CreateTrace(ctx, profileOne, in, rep, findings); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := st.CreateTrace(ctx, profileOne, in, rep, findings); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("the second save gave %v, want a duplicate", err)
	}
}

// A trace that was cut short is not a trace: saving one would put a short list
// on the record as if it were the whole one.
func TestStore_RefusesToSaveAnIncompleteListing(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	rep, findings, workbook := traceTheSample(t, st)
	in := domain.TraceInput{
		Reference: "TRACE-0002", Title: "Cut short", WorkbookName: domain.SampleWorkbookName,
		TracedOn: mustDate(t, "2026-03-02"), SelectionText: domain.SampleSelection, Workbook: workbook,
	}

	truncated := rep
	truncated.Truncated = true
	truncated.TruncatedAt = 5
	if _, err := st.CreateTrace(ctx, profileOne, in, truncated, findings); err == nil {
		t.Error("a trace whose findings list was cut at a limit was saved")
	}

	tooLarge := rep
	tooLarge.TooLarge = true
	if _, err := st.CreateTrace(ctx, profileOne, in, tooLarge, findings); err == nil {
		t.Error("a trace of a workbook that was never read was saved")
	}
}

func TestStore_MissingRowsAreNotFound(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	if _, err := st.GetConstruct(ctx, profileOne, "NO-SUCH-CONSTRUCT"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("get a construct that is not there: %v, want not found", err)
	}
	if _, err := st.GetTrace(ctx, profileOne, 987654); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("get a trace that is not there: %v, want not found", err)
	}
	if _, err := st.UpdateSetting(ctx, profileOne, "no_such_setting", 1); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("update a setting that is not there: %v, want not found", err)
	}
	if _, err := st.SetConstructActive(ctx, profileOne, "NO-SUCH-CONSTRUCT", false); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("switch off a construct that is not there: %v, want not found", err)
	}
}

// A stored date that is not a date is an error rather than a zero date. A trace
// dated 0001-01-01 because the text was unreadable is a wrong figure shown as a
// fact.
func TestStore_AStoredDateThatIsNotADateIsAnError(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	rep, findings, workbook := traceTheSample(t, st)
	saved, err := st.CreateTrace(ctx, profileOne, domain.TraceInput{
		Reference: "TRACE-0003", Title: "One", WorkbookName: domain.SampleWorkbookName,
		TracedOn: mustDate(t, "2026-03-02"), SelectionText: domain.SampleSelection, Workbook: workbook,
	}, rep, findings)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// The column's GLOB check passes on this: it is a shape check, and 2026-13-01
	// has the right shape. The semantic rule lives in the domain's parser, which
	// is what makes this an error on the way back out.
	if _, err := st.DB().ExecContext(ctx,
		`UPDATE trace_run SET traced_on = '2026-13-01' WHERE profile_id = ? AND id = ?`,
		profileOne, saved.ID); err != nil {
		t.Fatalf("plant the bad date: %v", err)
	}
	if _, err := st.GetTrace(ctx, profileOne, saved.ID); err == nil {
		t.Fatal("a trace dated 2026-13-01 was read back without complaint")
	}
}

// A stored workbook that will not decode is an error too, for the same reason:
// it would otherwise re-derive as a workbook with nothing in it.
func TestStore_AStoredWorkbookThatWillNotDecodeIsAnError(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()

	rep, findings, workbook := traceTheSample(t, st)
	saved, err := st.CreateTrace(ctx, profileOne, domain.TraceInput{
		Reference: "TRACE-0004", Title: "One", WorkbookName: domain.SampleWorkbookName,
		TracedOn: mustDate(t, "2026-03-02"), SelectionText: domain.SampleSelection, Workbook: workbook,
	}, rep, findings)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := st.DB().ExecContext(ctx,
		`UPDATE trace_run SET workbook_b64 = 'not base64 at all !!' WHERE profile_id = ? AND id = ?`,
		profileOne, saved.ID); err != nil {
		t.Fatalf("plant the bad copy: %v", err)
	}
	if _, err := st.GetTrace(ctx, profileOne, saved.ID); err == nil {
		t.Fatal("a trace whose stored workbook is unreadable was read back without complaint")
	}
}

// --- tenancy ---------------------------------------------------------------

const profileTwo int64 = 2

func addSecondProfile(t *testing.T, st *SQLite) {
	t.Helper()
	if _, err := st.DB().ExecContext(context.Background(),
		`INSERT INTO profiles (id, name) VALUES (?, 'second')`, profileTwo); err != nil {
		t.Fatalf("create the second profile: %v", err)
	}
}

func TestStore_ProfileIsolationOnReads(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	addSecondProfile(t, st)

	rep, findings, workbook := traceTheSample(t, st)
	saved, err := st.CreateTrace(ctx, profileOne, domain.TraceInput{
		Reference: "TRACE-0001", Title: "One", WorkbookName: domain.SampleWorkbookName,
		TracedOn: mustDate(t, "2026-03-02"), SelectionText: domain.SampleSelection, Workbook: workbook,
	}, rep, findings)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	traces, err := st.ListTraces(ctx, profileTwo, 0)
	if err != nil {
		t.Fatalf("list for the second profile: %v", err)
	}
	if len(traces) != 0 {
		t.Fatalf("the second profile can see %d of the first profile's traces", len(traces))
	}
	if _, err := st.GetTrace(ctx, profileTwo, saved.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("the second profile read the first profile's trace (%v)", err)
	}

	constructs, err := st.ListConstructs(ctx, profileTwo, true)
	if err != nil {
		t.Fatalf("list constructs for the second profile: %v", err)
	}
	if len(constructs) != 0 {
		t.Fatalf("the second profile can see %d of the first profile's constructs", len(constructs))
	}
	if _, err := st.UpdateConstruct(ctx, profileTwo, domain.ConstructIndirect, domain.ConstructUpdate{
		Title: "hijacked", Tier: domain.TierPlain, LeavesOpen: "nothing", Guidance: "nothing",
	}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("the second profile wrote to the first profile's construct (%v)", err)
	}
	stillMine, err := st.GetConstruct(ctx, profileOne, domain.ConstructIndirect)
	if err != nil {
		t.Fatal(err)
	}
	if stillMine.Title == "hijacked" {
		t.Fatal("a cross-profile update went through")
	}
}

// A single-column REFERENCES parent(id) does not enforce tenancy: a child row
// for one profile can point at another profile's parent. The composite foreign
// key is what stops it, and the read-side isolation test above does not catch
// it, so this must-fail insert is asserted directly.
//
// In SQLite it also rests on PRAGMA foreign_keys being ON, which is why
// TestOpen_SetsThePragmasTheSchemaDependsOn exists: with the default OFF this
// insert would be accepted and this test would go green with nothing enforced.
func TestStore_CrossTenantInsertMustFail(t *testing.T) {
	st := seeded(t)
	ctx := context.Background()
	addSecondProfile(t, st)

	rep, findings, workbook := traceTheSample(t, st)
	firstTrace, err := st.CreateTrace(ctx, profileOne, domain.TraceInput{
		Reference: "TRACE-0001", Title: "One", WorkbookName: domain.SampleWorkbookName,
		TracedOn: mustDate(t, "2026-03-02"), SelectionText: domain.SampleSelection, Workbook: workbook,
	}, rep, findings)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// Give the second profile its own construct row with the same code, so the
	// construct reference is satisfiable and the only thing left to reject the
	// insert is the composite key on the trace.
	if _, err := st.DB().ExecContext(ctx, `
		INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
		VALUES (?, ?, 'Theirs', 'declined', 1, 'nothing', 'nothing', 'user')`,
		profileTwo, domain.ConstructIndirect); err != nil {
		t.Fatalf("give the second profile a construct: %v", err)
	}

	_, err = st.DB().ExecContext(ctx, `
		INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code, tier)
		VALUES (?, ?, 1, 'unfollowed', ?, 1)`,
		profileTwo, firstTrace.ID, domain.ConstructIndirect)
	if err == nil {
		t.Fatal("a finding for one profile was attached to another profile's trace")
	}

	// The same insert for the right profile is accepted, so the test above is
	// not passing for some unrelated reason.
	if _, err := st.DB().ExecContext(ctx, `
		INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code, tier)
		VALUES (?, ?, 9999, 'unfollowed', ?, 1)`,
		profileOne, firstTrace.ID, domain.ConstructIndirect); err != nil {
		t.Fatalf("the same insert for the owning profile was rejected: %v", err)
	}
}

// A shipped construct code is a name, and a name is what a later version
// renames. A saved trace pointing at one has to come with it, or the migration
// that renames it aborts on every install that has ever saved a trace.
func TestStore_RenamingAConstructCarriesSavedFindingsWithIt(t *testing.T) {
	st := demoSeeded(t)
	ctx := context.Background()

	const code = domain.ConstructIndirect
	before := countRows(t, st,
		`SELECT count(*) FROM trace_finding WHERE profile_id = ? AND construct_code = ?`, profileOne, code)
	if before == 0 {
		t.Fatalf("no sample finding points at %s, so this proves nothing", code)
	}

	if _, err := st.DB().ExecContext(ctx,
		`UPDATE construct_rule SET code = ? WHERE profile_id = ? AND code = ?`,
		code+"-V2", profileOne, code); err != nil {
		t.Fatalf("rename a construct on a database that has already been used: %v", err)
	}
	after := countRows(t, st,
		`SELECT count(*) FROM trace_finding WHERE profile_id = ? AND construct_code = ?`, profileOne, code+"-V2")
	if after != before {
		t.Fatalf("%d finding(s) pointed at %s and %d followed the rename", before, code, after)
	}
}

// And the other half of the same rule: a construct a saved trace was produced
// under is switched off, never removed from under it.
func TestStore_AConstructASavedTraceUsesCannotBeDeleted(t *testing.T) {
	st := demoSeeded(t)
	if _, err := st.DB().ExecContext(context.Background(),
		`DELETE FROM construct_rule WHERE profile_id = ? AND code = ?`,
		profileOne, domain.ConstructIndirect); err == nil {
		t.Fatal("a construct a saved trace points at was deleted from under it")
	}
}

// --- helpers for the tests above -------------------------------------------

// demoSeeded returns a store with the reference seed and the demo seed applied.
func demoSeeded(t *testing.T) *SQLite {
	t.Helper()
	st := migrated(t)
	if err := Seed(context.Background(), st.DB(), SeedDemo); err != nil {
		t.Fatalf("seed demo: %v", err)
	}
	return st
}

// traceTheSample runs the real tracer over the sample workbook using the corpus
// that is actually in the database, which is what a saved trace is made of.
func traceTheSample(t *testing.T, st *SQLite) (domain.Report, []domain.TraceFinding, []byte) {
	t.Helper()
	ctx := context.Background()

	rows, err := st.ListConstructs(ctx, profileOne, true)
	if err != nil {
		t.Fatalf("list constructs: %v", err)
	}
	corpus := domain.NewConstructSet(rows)
	settingRows, err := st.ListSettings(ctx, profileOne)
	if err != nil {
		t.Fatalf("list settings: %v", err)
	}
	settings := domain.TraceSettingsFrom(settingRows)

	workbook := domain.SampleWorkbook()
	g, err := domain.ParseWorkbook(workbook, settings)
	if err != nil {
		t.Fatalf("read the sample workbook: %v", err)
	}
	sel, errs := domain.ParseSelection(domain.SampleSelection, g)
	if !errs.OK() {
		t.Fatalf("read the sample selection: %v", errs)
	}
	rep := domain.TraceDownstream(g, sel, corpus, settings)
	rep.WorkbookName = domain.SampleWorkbookName
	return rep, domain.FlattenReport(rep, g, corpus), workbook
}

// Two processes starting against the same brand-new file both migrate it. The
// check that decides whether a migration is needed and the act of applying it
// have to be one transaction, or both decide to apply 0001 and the loser dies
// on the ledger's UNIQUE constraint with a raw driver error on its first run.
func TestMigrate_TwoConnectionsAgainstOneFreshFileApplyItOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "race.db")
	const n = 6

	stores := make([]*SQLite, n)
	for i := range stores {
		st, err := Open(context.Background(), path)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		defer st.Close()
		stores[i] = st
	}

	var wg sync.WaitGroup
	applied := make([][]string, n)
	errs := make([]error, n)
	start := make(chan struct{})
	for i, st := range stores {
		wg.Add(1)
		go func(i int, st *SQLite) {
			defer wg.Done()
			<-start
			applied[i], errs[i] = Migrate(context.Background(), st.DB())
		}(i, st)
	}
	close(start)
	wg.Wait()

	ran := 0
	for i := range stores {
		if errs[i] != nil {
			t.Errorf("connection %d failed to migrate a fresh database: %v", i, errs[i])
		}
		ran += len(applied[i])
	}
	if t.Failed() {
		return
	}
	// Every migration ran exactly once across all of them.
	var rows int
	if err := stores[0].DB().QueryRowContext(context.Background(),
		`SELECT count(*) FROM schema_migrations`).Scan(&rows); err != nil {
		t.Fatalf("count schema_migrations: %v", err)
	}
	if ran != rows {
		t.Errorf("%d migration(s) reported as applied across %d connections, but "+
			"schema_migrations holds %d row(s)", ran, n, rows)
	}
}
