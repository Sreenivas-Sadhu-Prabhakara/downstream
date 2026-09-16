# downstream

Name a workbook and the cells you are about to change, and see everything
downstream of them across every sheet: the full chain of dependent formulas, the
charts, pivot sources, print areas, workbook names, validation rules,
conditional formats and tables that sit at the end of it, and — first, before any
of that — an explicit list of the chains it could not follow.

It reads the file as it is stored. Nothing is opened in a spreadsheet
application, nothing is recalculated, and nothing reaches a network.

## Run it

Ask about some cells:

```
go run ./backend/cmd/server book.xlsx 'Inputs!C4'
```

Three lists come back, in this order. What it could not follow is first, on
purpose: it is the part that decides whether the rest can be trusted. The run
below is of the made-up workbook `--seed=demo` carries, with most of its lines
left out so it fits on a page; the counts are the ones you get if you run it.

```
sample-model.xlsx: what is downstream of Inputs!C4

--- chains this trace could not follow ---
sample-model.xlsx:Inputs!F4: HIDING? INDIRECT               this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing
        | INDIRECT(
        construct:   INDIRECT, which builds a reference out of text while the sheet is calculating.
        costs:       the chain stops here, so something downstream may be missing
        leaves open: Which cells this formula reads. The reference is not in the file: it is made from text as the sheet calculates, so it can land somewhere different every time.
        by hand:     Read the argument by hand and trace the cells it names as a second selection.

--- formulas downstream of the selection (13) ---
sample-model.xlsx:Inputs!E5: step 1  SHARED-SIBLING         reads Inputs!C4, which covers C4; the formula shown is derived from the shared group's master at E4
        | =$C$4*2

--- what sits at the end of the chain (8) ---
sample-model.xlsx:Summary!B2:B5: end     CHART-SERIES           series in chart1.xml covers B2, which is in the answer
        | Summary!$B$2:$B$5
```

It exits `0` when the answer is complete, `1` when something could be hiding part
of it, and `2` when it could not do the job at all. That is the thing worth
branching on in a script: a chain with a thousand cells in it is a fine answer,
and a chain with one construct this program could not follow is not.

Every finding is printed with its evidence and the construct book's wording under
it, as above. `--brief` prints exactly one line per finding instead, with the
evidence folded into the line, which is the shape a build log or an editor
already understands.

Name a workbook and nothing else, and it lists only what it would not be able to
follow — which is the quickest way to find out how much of a strange workbook is
readable:

```
go run ./backend/cmd/server book.xlsx
```

Serve the JSON API and the browser interface instead:

```
go run ./backend/cmd/server
```

The interface is built separately, by `scripts/build-web.sh`, which writes the
published page into `docs/`. The binary serves whatever has been copied into
`backend/cmd/server/webdist/`, and what is checked in there is a placeholder page
that says so, so a fresh clone serves the API and nothing else.

There is nothing to install and nothing to start first. The database is a single
file, created on the first run under your own config directory
(`~/Library/Application Support/downstream/downstream.db` on macOS,
`~/.config/downstream/` on Linux); `--db /some/other/path.db` puts it wherever you
like.

The server applies any unapplied migrations, applies the reference seed, and only
then does anything else. A start that cannot migrate or seed exits non-zero rather
than working against a schema it is not sure of.

To keep a copy of your data, copy that file while nothing is running. There is no
import and no restore button, so this is a copy you make and keep, not a backup
the app manages.

To fill the database with sample traces for a first look:

```
go run ./backend/cmd/server --seed=demo
```

Every trace it puts there is labelled `DEMO-`, the workbook behind them is made
up, and the interface keeps a SAMPLE banner up while any of them are present.
`DEMO-` is reserved: a trace you save yourself is refused if it starts with it,
so nothing of yours is ever shown to you as made up.

## What it reads, and what it will not follow

The reader walks the parts of the file itself. It resolves the shared formula
groups a filled-down column is stored as — the text sits on one cell and the rest
carry nothing but a group number, so a reader that goes by stored text finds the
one cell and misses the rest of the group however long it is. It reads defined
names, chart series, pivot cache sources, print areas, tables, validation rules
and conditional formats.

What it will not follow, it names. A reference built by `INDIRECT`, moved by
`OFFSET`, pointing into another workbook, spanning a run of sheets, written as a
structured table reference, spilled, or bound inside `LET` or `LAMBDA` is not
guessed at: the cell address is printed, with the text it was read from and a
sentence saying what that leaves undecided.

Each of those is then ranked by the one thing only the trace knows:

- **could be hiding a chain** — the cell carrying it is *not* in the answer. If
  what it reads points at your selection, that cell and everything downstream of
  it is missing from the list.
- **cannot be hiding this cell** — the cell is in the answer already, through
  some reference that was followed.

## The construct book

`db/seed/reference.sql` is the product. It carries one row per construct: what it
is, what this program does with it, what it costs the answer on a four-way tier
scale, what it leaves you not knowing, and what you can do about it by hand.

| Tier | Meaning |
|------|---------|
| 1 | the chain stops here, so something downstream may be missing |
| 2 | the chain carries on, and an end point may not be named |
| 3 | in the answer, and wider than the formula's author meant |
| 4 | read without difficulty |

Every row is an **editable default with no citation**. Nothing in it is quoted
from a specification and nothing claims to be: they are this program's own
descriptions of its own behaviour, and every screen that shows one says so.

The only thing this program quotes is your own file. Every finding carries the
literal run of characters it was read out of and names the part it came from, and
a test asserts that the quoted text really is in the bytes.

The book is also yours. Re-grade a row or switch it off and that row is marked as
yours, permanently: a later version can correct a row you never touched and will
never overwrite one you chose. A construct the chain runs *through* cannot be
switched off at all — a cell is downstream of your selection or it is not, and
hiding the row that explains how the formula was read would leave the chain
unexplained rather than shorter.

## The two seed layers

`db/seed/reference.sql` is applied on every start. Each row it writes is marked
`source = 'seed'`, and the moment you change one through the app that row is
marked `source = 'user'` and the seed never touches it again.

`db/seed/demo.sql` is two traces of one made-up workbook, applied only under
`--seed=demo`. Nothing in it is typed out by hand: the workbook is built from its
own parts by `backend/domain`, the findings are what the tracer produces from
those bytes, and the test suite re-derives both on every run.

## Layout

```
backend/domain/     the reader and the tracer: no SQL driver, no net/http, no database/sql
backend/store/      SQLite, migrations and seeding
backend/api/        HTTP handlers, request shapes, validation
backend/cmd/server/ flags, wiring, and the command-line mode
db/migrations/      numbered SQL, forward only, applied in one transaction each
db/seed/            reference.sql and demo.sql
app/                the browser interface
explainer/          the page that shows how the answer is worked out, in full
docs/               the built demonstration and its landing page
scripts/            verify.sh, test.sh, build-web.sh, check_explainer.sh
```

`scripts/verify.sh` is the gate: Go, Flutter, the built page in a real browser,
the migrations and both seeds against a throwaway SQLite file, and both
reader-facing pages. It prints `ALL VERIFY GREEN` only when every check passes.

## Honest limits

<!-- limits:start -->
- downstream reads an .xlsx workbook and says what reads the cells you name. It cannot tell you whether changing them is a good idea.
- It reads the file as it is stored. It does not open the workbook in a spreadsheet application, it recalculates nothing, and it says nothing about what any spreadsheet application will show you.
- It will not follow a reference that is worked out while the sheet is calculating, and it lists every one of those by cell address instead of guessing. A chain hidden behind one of them is missing from the answer.
- It reads one file. A link to another workbook is reported and not followed, and nothing on the other side of it can be seen from here.
- It answers within one workbook and says nothing about what reads those cells outside it: a script, a report, a copy somebody keeps.
- It changes nothing. There is no fix, no rewrite and no repair: it reads the file and tells you, and the editing is yours.
- Your workbooks and your kept traces live in one SQLite file on your own machine. Nothing here copies it anywhere, so copying that file is your job.
<!-- limits:end -->

## Licence

MIT. See `LICENSE`.
