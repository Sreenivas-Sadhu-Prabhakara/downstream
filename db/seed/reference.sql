-- Reference seed: the construct corpus this app is.
--
-- Applied on EVERY start, inside its own transaction, after all migrations.
--
-- The provenance rule, which every statement below follows exactly:
--
--   INSERT ... VALUES (..., 'seed')
--   ON CONFLICT (<natural key>) DO UPDATE
--      SET <value columns>
--    WHERE <table>.source = 'seed';
--
-- The WHERE clause is on the TARGET TABLE's source, not EXCLUDED.source. That
-- is what makes a row somebody edited untouchable: any write through the app
-- sets source = 'user', and this statement then never reaches it again.
--
-- The DO UPDATE SET list never assigns source, and never assigns updated_at or
-- active:
--   * source, because a 'seed' row must stay 'seed' and a 'user' row is not
--     reached at all;
--   * updated_at, because it records somebody's edits, and re-applying an
--     unchanged seed must leave every value identical (the idempotency gate
--     compares values row by row, not just counts);
--   * active, because a construct somebody switched off must stay switched off.
--
-- PROVENANCE OF THE CORPUS ITSELF.
--
-- Every row below is an EDITABLE DEFAULT WITH NO CITATION, and the interface
-- says so on every screen that shows one. There is no specification quoted here
-- and none is claimed: these are this app's own descriptions of what it does
-- with each construct and of what each one leaves a reader not knowing, written
-- so they can be checked against the app's behaviour and changed when they are
-- wrong.
--
-- What IS quoted, and quoted exactly, is the reader's own workbook: every
-- finding carries the literal text from the file it was read out of, and a test
-- asserts that the text really is in the bytes. That is the only thing this app
-- treats as a source.
--
-- trace_setting is the other kind of default entirely: four round numbers that
-- keep a trace finishing and a report readable. They are drawn from nothing, the
-- interface labels them editable defaults with no source, and no screen presents
-- them as researched.

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'CELL-FORMULA', 'A formula stored in the cell it belongs to.',
        'followed', 4,
        'Nothing about this cell: the formula is in the file and every reference in it was read. What it does not settle is whether anything reads this cell through a construct further down this list.',
        'Nothing to do; this is the ordinary case.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'SHARED-MASTER', 'The one cell of a shared group that stores the formula text for the whole group.',
        'followed', 4,
        'Which other cells belong to the group. The file states the group''s extent as a range and also marks each member by the group''s number, and this app goes by the members rather than by the range.',
        'Nothing to do.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'SHARED-SIBLING', 'A cell of a shared group that stores no formula text at all, only the group''s number.',
        'followed', 4,
        'That the formula shown for this cell is derived and not stored. It is the master''s text with every reference that is not anchored moved by the distance between the two cells, because the file keeps no formula for this cell to quote.',
        'Click the cell in the spreadsheet application and compare the formula bar with the derived text.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'CROSS-SHEET-REF', 'A reference that names another sheet of the same workbook.',
        'followed', 4,
        'Nothing, so long as the sheet named is a sheet of this workbook. A reference naming a sheet that is not here is reported instead as a part that could not be read.',
        'Nothing to do.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'RANGE-REF', 'A reference to a rectangle of more than one cell.',
        'followed', 4,
        'Which cell of the rectangle the result actually turns on. The chain is drawn from the whole rectangle, so a formula reading A1:A100 is downstream of all hundred cells even if only one of them ever moves the answer.',
        'Narrow the reference in the workbook if the width of the chain is more than you meant.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'WHOLE-COLUMN-REF', 'A reference to a whole column or a whole row.',
        'followed', 3,
        'The same question a rectangle leaves open, over a million cells. Every formula reading A:A is downstream of every cell in column A, the empty ones included, so the chain is right and can be far wider than the author intended.',
        'Replace the whole-column reference with the rows actually in use, or accept that anything in that column moves this formula.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'NAME-RANGE-USED', 'A workbook name standing for a plain range, used inside a formula.',
        'followed', 4,
        'Whether the name means the same range everywhere. A name can be defined once for the workbook and again for one sheet, and this app reads the definition the workbook carries.',
        'Check the name in the workbook''s name manager if the same name is defined more than once.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'INDIRECT', 'INDIRECT, which builds a reference out of text while the sheet is calculating.',
        'declined', 1,
        'Which cells this formula reads. The reference is not in the file: it is made from text as the sheet calculates, so it can land somewhere different every time. If it lands on the cells you asked about, this formula and everything downstream of it is missing from the answer.',
        'Read the argument by hand and trace the cells it names as a second selection.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'OFFSET', 'OFFSET, which moves a reference by a number of rows and columns worked out while the sheet is calculating.',
        'declined', 1,
        'Where the reference ends up. The starting cell is in the file and is followed; the row and column counts come from other cells, so the range OFFSET returns is nowhere in the file.',
        'Work the row and column counts out from the cells they come from, and trace the range OFFSET lands on as a second selection.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'EXTERNAL-REF', 'A reference into another workbook.',
        'declined', 1,
        'Everything on the other side of it. The other workbook is not in this file, so what that reference reads, and what reads it over there, cannot be seen from here at all.',
        'Open the other workbook and trace it separately.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'EXTERNAL-LINK-PART', 'The part of the file that lists the other workbooks this one is joined to.',
        'declined', 1,
        'Whether anything in another workbook reads the cells you asked about. This app reads one file; a link to a second one is reported and not followed.',
        'Open each linked workbook and trace it separately.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'ARRAY-FORMULA', 'A formula entered over a block of cells.',
        'declined', 1,
        'Both ends of it. The cells this formula reads are not followed, so if it reads what you asked about it is missing from the answer; and the block it writes into is more than one cell, so anything reading the rest of that block is not joined to it here.',
        'Select the block in the spreadsheet application, read the formula, and trace its references as a second selection.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'DATA-TABLE-FORMULA', 'A what-if data table, which fills a block of cells by recalculating the sheet with substituted inputs.',
        'declined', 1,
        'What the block reads and what reads it. The file stores the two input cells and the shape of the table rather than a formula per cell, so there is no chain to walk through it.',
        'Read the table''s row and column input cells in the spreadsheet application and trace those as a second selection.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'THREE-D-REF', 'A reference across a run of sheets, written Sheet1:Sheet5!A1.',
        'declined', 1,
        'Which sheets it covers. The run is named by its two ends, and the sheets between them are whichever ones sit between them in the tab order today, so moving a tab changes what this formula reads without the formula changing.',
        'Note the tab order and trace the cell on each sheet in the run as a separate selection.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'TABLE-REF', 'A structured reference into a table, written Table1[Column].',
        'declined', 1,
        'Which cells it covers. A table''s block grows and shrinks as rows are added, and the parts a structured reference picks out, the data or the header row or the totals row or the current row, are not written as cell addresses anywhere in the file.',
        'Look up the table''s current block and trace the column you need as a second selection.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'SPILL-REF', 'A reference to whatever a formula spilled into, written A1 followed by a hash.',
        'declined', 1,
        'How far the block reaches. The anchor cell is in the file and is followed; the size of the block it spilled into is settled when the sheet calculates and is not stored, so the rest of what this formula reads is not known here.',
        'Look at how far the spilled block actually reaches and trace that range as a second selection.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'LET-FORMULA', 'LET, which binds names inside the formula itself.',
        'declined', 1,
        'What the names inside the formula stand for. A name bound by LET can stand for a range worked out from other names in the same formula, and this app does not work the bindings out.',
        'Read the formula and trace by hand the ranges its names are bound to.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'LAMBDA-FORMULA', 'LAMBDA, which makes the formula a function of its own arguments.',
        'declined', 1,
        'What the function reads when it is called. The body refers to its parameters, and what those stand for depends on the call, which can be in another cell or in another name.',
        'Read the formula and trace by hand the cells passed to it.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'NAME-FORMULA', 'A workbook name defined as an expression rather than as a plain range.',
        'declined', 1,
        'What the name reads. A name defined by an expression is worked out as the sheet calculates, so like INDIRECT it has no cells of its own anywhere in the file.',
        'Read the definition in the workbook''s name manager and trace the cells it ends up on.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'FORMULA-CAP', 'The point at which this app stopped reading formulas out of the workbook.',
        'declined', 1,
        'Everything after it. Formulas past the cap were not read at all, so nothing among them is in the answer, whether it reads your cells or not.',
        'Raise the limit on the settings screen, or trace a copy of the workbook with the sheets you do not need taken out.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'DEPTH-CAP', 'The point at which the trace stopped walking forward.',
        'declined', 1,
        'How much further the chain goes. Something reads a cell that is already at the last step the trace takes, so the chain was still growing when it stopped.',
        'Raise the step limit on the settings screen and trace again.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'UNREADABLE-PART', 'A part of the file this app could not read, or a reference naming a sheet that is not in the workbook.',
        'declined', 1,
        'Whatever was in it. A part that did not parse is a part whose formulas, end points and links are all absent from the answer, and nothing here can say how many there were.',
        'Open the workbook in the spreadsheet application, save it again, and trace the saved copy.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'ENCRYPTED-PACKAGE', 'A workbook whose contents are encrypted.',
        'declined', 1,
        'All of it. The sheets, the formulas and the names sit inside an encrypted package, and nothing here decrypts anything.',
        'Open the workbook with its password, save a copy without one, and trace the copy.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'CHART-SERIES', 'A chart series drawing its values or its labels from cells.',
        'terminal', 4,
        'What the chart is for and whether the change matters to it. What is settled is that the series covers a cell this trace reached, so the picture moves when that cell does.',
        'Open the chart and check the series against the change you are about to make.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'PIVOT-SOURCE', 'The range a pivot table was built from.',
        'terminal', 4,
        'Whether the pivot table shows the change. A pivot reads a stored cache and shows new numbers only after a refresh, and when that refresh happens is not written in the file.',
        'Refresh the pivot table after the change, and check its field list if the shape of the source changed.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'PRINT-AREA', 'A sheet''s print area.',
        'terminal', 4,
        'Whether anybody prints it. What is settled is that the printed page covers a cell this trace reached.',
        'Preview the sheet after the change if the printed page matters to anyone.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'PRINT-TITLES', 'The rows or columns repeated at the edge of every printed page.',
        'terminal', 4,
        'The same as the print area: that the repeated rows or columns cover a cell this trace reached, and nothing about who prints it.',
        'Preview the sheet after the change if the printed page matters to anyone.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'NAME-RANGE-TARGET', 'A workbook name whose range covers cells this trace reached.',
        'terminal', 4,
        'What uses the name. A name can be read by a formula, by a chart, by a validation rule or by nothing at all, and only the formulas are in the chain above.',
        'Search the workbook for the name to see what reads it.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'DATA-VALIDATION', 'A validation rule attached to cells.',
        'terminal', 4,
        'Whether the rule still passes. This app does not work the rule out, so it does not say whether the change makes an entry invalid, only that the rule covers a cell this trace reached.',
        'Re-enter a value in the validated cell after the change and see whether it is still accepted.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'CONDITIONAL-FORMAT', 'A conditional format attached to cells.',
        'terminal', 4,
        'Whether the colour moves. The rule is not worked out here; what is settled is that it covers a cell this trace reached.',
        'Look at the cells after the change to see whether the formatting moved.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO construct_rule (profile_id, code, title, disposition, tier, leaves_open, guidance, source)
VALUES (1, 'TABLE-RANGE', 'The block of cells a table covers.',
        'terminal', 4,
        'Which structured references elsewhere point into it. A structured reference is not followed, so a table is reported here as an end point and the formulas reading it by name sit in the list of chains that could not be followed.',
        'Search the workbook for the table''s name to see what reads it.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title       = EXCLUDED.title,
       disposition = EXCLUDED.disposition,
       tier        = EXCLUDED.tier,
       leaves_open = EXCLUDED.leaves_open,
       guidance    = EXCLUDED.guidance
 WHERE construct_rule.source = 'seed';

INSERT INTO trace_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'max_workbook_bytes', 'Largest workbook it will read', 'bytes', 4000000, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label     = EXCLUDED.label,
       unit      = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE trace_setting.source = 'seed';

INSERT INTO trace_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'max_formula_cells', 'Most formula cells it reads out of one workbook', 'cells', 60000, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label     = EXCLUDED.label,
       unit      = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE trace_setting.source = 'seed';

INSERT INTO trace_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'max_depth', 'Most steps the trace walks forward', 'steps', 25, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label     = EXCLUDED.label,
       unit      = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE trace_setting.source = 'seed';

INSERT INTO trace_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'max_findings_per_report', 'Most findings one report carries', 'findings', 2000, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label     = EXCLUDED.label,
       unit      = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE trace_setting.source = 'seed';
