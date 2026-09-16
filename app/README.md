# The browser interface

Three screens over the tracing service:

- **Trace** — pick a workbook this app already has, name the cells you are about
  to change, and see the three answers: what it could not follow, what is
  downstream, and what sits at the end of the chain. The first comes first.
- **Construct book** — every construct the reader can meet, what the program does
  with it, what it costs the answer and what it leaves you not knowing. Each row
  says whether its wording is still the one this app shipped with or one you
  wrote. Below it, the four operational defaults.
- **Kept traces** — what has already been traced, in the words the book had on
  the day it was traced.

It does not open a workbook of your own, and it says so on screen rather than
offering a control that cannot work. Unzipping a file and walking its XML is the
Go program's job, and the program does it from a terminal.

## Running it

The service serves this interface itself, so the ordinary way to see it is to
build it into the server. For a browser demonstration with no service behind it,
build with `--dart-define=DEMO=true`: the same screens run against an in-memory
adapter carrying the corpus in `db/seed/reference.sql` and the two sample traces
in `db/seed/demo.sql`, nothing leaves the page, and a refresh puts every value
back.

The demonstration answers a retrace with a Dart port of the closure in
`lib/domain/closure.dart`, over the graph the Go reader produced from the sample
workbook. That port is the one deliberate duplication in this app, and
`test/data/seed_parity_test.dart` holds it to the findings `db/seed/demo.sql`
stores, finding for finding.

## The gates

```
flutter analyze   # must report no issues
flutter test      # must be green
```

`flutter test` covers the trace against the same graph and the same corpus the Go
side uses, the seeded wording against `db/seed/reference.sql`, the contrast of
every colour pairing in the theme in light and dark, and the screens themselves.

## What it does not do

It holds nothing of its own: every figure comes from the service, and the
demonstration holds its figures only until the page is reloaded. There is no
account and nothing is copied anywhere. It shows one profile's data — the one the
service is asked for.
