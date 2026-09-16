-- Initial schema.
--
-- Shape rules this file obeys, and every later migration must too:
--   * all column definitions precede all table-level constraints (a table-level
--     constraint followed by a column definition is a parse error, which would
--     abort the rest of the script and make every later constraint test pass
--     vacuously);
--   * every table carries profile_id, and every tenant-scoped foreign key is
--     COMPOSITE. A single-column REFERENCES parent(id) does not enforce
--     tenancy;
--   * every reference-seeded table carries the provenance column verbatim and a
--     natural UNIQUE key that seed files can target;
--   * no BEGIN/COMMIT: the runner owns the transaction.
--
-- Three things SQLite makes the author decide, which a server database decides
-- for you:
--
--   * There is no BIGSERIAL. Every id here is `id INTEGER NOT NULL` with
--     `PRIMARY KEY (id)`, which makes the column an alias for the table's rowid:
--     insert without it (or with NULL) and SQLite assigns the next integer.
--     AUTOINCREMENT is deliberately NOT used. Its only effect is to stop a
--     deleted row's id being reused, and it costs a write to sqlite_sequence on
--     every insert. Nothing in this app deletes a row: a construct is switched
--     off with active = 0 and a saved trace is kept.
--   * There is no DATE and no TIMESTAMPTZ. A date is TEXT in strict YYYY-MM-DD
--     and a timestamp is TEXT in ISO-8601 UTC to the second. Both shapes are
--     checked with GLOB, never with LIKE: `_` is a LIKE wildcard but an ordinary
--     character to GLOB, so the familiar `'____-__-__'` form silently matches
--     nothing and the column ends up with no check at all. A GLOB check is only
--     a shape check either way, so the semantic rule (a month is 01 to 12, a
--     day is inside that month) is domain.NewDate's, where it can be answered
--     with a 400 instead of a 500.
--   * There is no BOOLEAN. A flag is INTEGER constrained to (0, 1), which is
--     what Go's database/sql binds a bool as and scans a bool back from.

CREATE TABLE IF NOT EXISTS profiles (
    id          INTEGER NOT NULL,
    name        TEXT    NOT NULL,
    created_at  TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (name),
    CHECK (length(name) BETWEEN 1 AND 60),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- The FK target for everything else must exist before anything else. This is
-- the only row any migration is allowed to insert; all other data comes from
-- db/seed/.
--
-- There is no sequence to fast-forward afterwards: an INTEGER PRIMARY KEY takes
-- its next value from max(rowid), so an explicit id = 1 needs no setval.
INSERT INTO profiles (id, name) VALUES (1, 'default')
ON CONFLICT (id) DO NOTHING;

-- The construct corpus: everything this app can meet inside a workbook, what it
-- does with each one, and what each one leaves the reader not knowing.
--
-- This table is the product. The reader in backend/domain can notice a hundred
-- things about a workbook, but it reports only what this table carries a row
-- for, so switching a row off here stops the findings and changing a row's tier
-- changes how every later trace is sorted and counted.
--
-- Reference-seeded, so it carries `source`. A row somebody has edited is theirs:
-- the next version's reference seed updates the rows that are still 'seed' and
-- never touches the rest.
--
-- disposition is what the app does with the construct:
--   followed   the chain runs through it and the trace carries on
--   declined   the chain stops there, and the report names the cell
--   terminal   it reads cells without being a formula, so a chain ends in it
--
-- tier is the four-way axis of what a construct costs the answer:
--   1  the chain stops there, so something downstream may be missing
--   2  the chain carries on, and an end point may not be named
--   3  in the answer, and wider than the formula's author meant
--   4  read without difficulty
--
-- Neither column is CHECKed against its list of permitted values, and that is
-- deliberate. Both are semantic rules about scales this app defines, and a
-- semantic rule belongs in backend/domain where it can be answered with a
-- message naming the field. A column CHECK would answer it with a driver error.
CREATE TABLE IF NOT EXISTS construct_rule (
    id           INTEGER NOT NULL,
    profile_id   INTEGER NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    code         TEXT    NOT NULL,
    title        TEXT    NOT NULL,
    disposition  TEXT    NOT NULL,
    tier         INTEGER NOT NULL,
    leaves_open  TEXT    NOT NULL,
    guidance     TEXT    NOT NULL,
    active       INTEGER NOT NULL DEFAULT 1,
    source       TEXT NOT NULL DEFAULT 'user' CHECK (source IN ('seed','user')),
    created_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, code),
    CHECK (active IN (0, 1)),
    CHECK (length(code) BETWEEN 1 AND 64),
    CHECK (length(title) BETWEEN 1 AND 200),
    CHECK (length(disposition) BETWEEN 1 AND 20),
    CHECK (tier >= 1),
    CHECK (length(leaves_open) BETWEEN 1 AND 600),
    CHECK (length(guidance) BETWEEN 1 AND 400),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- The tracer's operational settings, one row per named setting.
--
-- These are drawn from nothing. They are round numbers picked so a trace
-- finishes and a report stays readable, and the interface labels every one of
-- them an editable default with no source. Reference-seeded, so they carry
-- provenance too.
CREATE TABLE IF NOT EXISTS trace_setting (
    id           INTEGER NOT NULL,
    profile_id   INTEGER NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    setting_key  TEXT    NOT NULL,
    label        TEXT    NOT NULL,
    unit         TEXT    NOT NULL,
    value_int    INTEGER NOT NULL,
    source       TEXT NOT NULL DEFAULT 'user' CHECK (source IN ('seed','user')),
    created_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, setting_key),
    CHECK (length(setting_key) BETWEEN 1 AND 64),
    CHECK (length(label) BETWEEN 1 AND 120),
    CHECK (length(unit) BETWEEN 1 AND 24),
    CHECK (value_int >= 1),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- A saved trace: the workbook it was made from, kept verbatim, the selection it
-- answered, and the counts the run produced.
--
-- The workbook is kept because a trace without the bytes it was made from cannot
-- be re-derived, and a figure nobody can re-derive is a figure that has to be
-- taken on trust. It is stored base64-encoded because the column is TEXT and a
-- workbook is a ZIP archive; four characters carry three bytes, which is where
-- the length limit below comes from.
CREATE TABLE IF NOT EXISTS trace_run (
    id                INTEGER NOT NULL,
    profile_id        INTEGER NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    reference         TEXT    NOT NULL,
    title             TEXT    NOT NULL,
    workbook_name     TEXT    NOT NULL,
    workbook_b64      TEXT    NOT NULL,
    traced_on         TEXT    NOT NULL,
    selection_text    TEXT    NOT NULL,
    sheet_count       INTEGER NOT NULL,
    formula_count     INTEGER NOT NULL,
    downstream_count  INTEGER NOT NULL,
    unfollowed_count  INTEGER NOT NULL,
    terminal_count    INTEGER NOT NULL,
    hidden_count      INTEGER NOT NULL,
    complete          INTEGER NOT NULL,
    source            TEXT NOT NULL DEFAULT 'user' CHECK (source IN ('seed','user')),
    created_at        TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at        TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, reference),
    CHECK (complete IN (0, 1)),
    CHECK (length(reference) BETWEEN 1 AND 40),
    CHECK (length(title) BETWEEN 1 AND 120),
    CHECK (length(workbook_name) BETWEEN 1 AND 200),
    CHECK (length(workbook_b64) BETWEEN 1 AND 5333336),
    CHECK (length(selection_text) BETWEEN 1 AND 400),
    CHECK (sheet_count >= 0),
    CHECK (formula_count >= 0),
    CHECK (downstream_count >= 0),
    CHECK (unfollowed_count >= 0),
    CHECK (terminal_count >= 0),
    CHECK (hidden_count >= 0),
    -- A date is TEXT here, so the column can only check the shape. GLOB, not
    -- LIKE: `_` is not a wildcard to GLOB. Comparing two dates in this form as
    -- text is correct because a fixed-width ISO date sorts in calendar order.
    CHECK (traced_on GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

-- One finding of one saved trace.
--
-- The construct row's wording, tier, what it leaves open and its guidance are
-- copied in rather than joined at read time, so a trace keeps the words it was
-- produced under. Editing a construct changes what the NEXT trace says, never
-- what an old one said. construct_code still points at the corpus, because the
-- trace has to be able to say which row it is and follow that row if it is
-- renamed.
--
-- evidence is the literal text the finding was read out of the workbook: the
-- formula as stored, the attribute as written, the name of the part. It is what
-- lets somebody find the thing in their own file, and a test asserts that it
-- really is in the bytes.
CREATE TABLE IF NOT EXISTS trace_finding (
    id               INTEGER NOT NULL,
    profile_id       INTEGER NOT NULL,
    trace_id         INTEGER NOT NULL,
    finding_no       INTEGER NOT NULL,
    kind             TEXT    NOT NULL,
    construct_code   TEXT    NOT NULL,
    sheet_name       TEXT    NOT NULL DEFAULT '',
    cell_ref         TEXT    NOT NULL DEFAULT '',
    depth            INTEGER NOT NULL DEFAULT 0,
    hidden           INTEGER NOT NULL DEFAULT 0,
    detail           TEXT    NOT NULL DEFAULT '',
    evidence         TEXT    NOT NULL DEFAULT '',
    part             TEXT    NOT NULL DEFAULT '',
    tier             INTEGER NOT NULL,
    construct_title  TEXT    NOT NULL DEFAULT '',
    leaves_open      TEXT    NOT NULL DEFAULT '',
    guidance         TEXT    NOT NULL DEFAULT '',
    created_at       TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (id),
    UNIQUE (profile_id, id),
    UNIQUE (profile_id, trace_id, finding_no),
    FOREIGN KEY (profile_id, trace_id) REFERENCES trace_run (profile_id, id) ON DELETE CASCADE,
    -- ON UPDATE CASCADE because construct_code points at a NAME, not at a
    -- surrogate id, and a name is the thing a later version renames. Without it,
    -- a version that renames a shipped construct code aborts its migration on
    -- every install that has saved a trace mentioning that code, and the server
    -- then refuses to start for good. ON DELETE stays RESTRICT: a construct a
    -- saved trace was produced under is switched off with active = 0, never
    -- removed underneath it.
    FOREIGN KEY (profile_id, construct_code) REFERENCES construct_rule (profile_id, code)
        ON DELETE RESTRICT ON UPDATE CASCADE,
    CHECK (finding_no >= 1),
    CHECK (hidden IN (0, 1)),
    CHECK (depth >= 0),
    CHECK (tier >= 0),
    CHECK (length(kind) BETWEEN 1 AND 20),
    CHECK (length(construct_code) BETWEEN 1 AND 64),
    CHECK (length(sheet_name) <= 120),
    CHECK (length(cell_ref) <= 64),
    CHECK (length(detail) <= 600),
    CHECK (length(evidence) <= 2000),
    CHECK (length(part) <= 200),
    CHECK (length(construct_title) <= 200),
    CHECK (length(leaves_open) <= 600),
    CHECK (length(guidance) <= 400),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z')
);

CREATE INDEX IF NOT EXISTS trace_run_profile_date_idx ON trace_run (profile_id, traced_on DESC, id DESC);
CREATE INDEX IF NOT EXISTS trace_finding_construct_idx ON trace_finding (profile_id, construct_code);
