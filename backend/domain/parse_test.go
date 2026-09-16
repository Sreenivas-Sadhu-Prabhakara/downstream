package domain

import (
	"archive/zip"
	"bytes"
	"sort"
	"strings"
	"testing"
)

// testSettings are the shipped defaults, which is what every test below uses
// unless it is testing a limit.
func testSettings() TraceSettings {
	return TraceSettingsFrom(nil)
}

// buildWorkbook writes a workbook out of the parts it is given, so a test can
// hand-write the awkward XML a real spreadsheet produces without checking a
// binary file in.
func buildWorkbook(t *testing.T, parts map[string]string) []byte {
	t.Helper()
	names := make([]string, 0, len(parts))
	for n := range parts {
		names = append(names, n)
	}
	sort.Strings(names)

	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, n := range names {
		f, err := w.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate})
		if err != nil {
			t.Fatalf("create %s: %v", n, err)
		}
		if _, err := f.Write([]byte(parts[n])); err != nil {
			t.Fatalf("write %s: %v", n, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return buf.Bytes()
}

// minimalParts is a workbook with one sheet and nothing awkward in it, for the
// tests that want to plant exactly one thing.
func minimalParts(sheetBody string) map[string]string {
	return map[string]string{
		"xl/workbook.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheets><sheet name="One" sheetId="1" r:id="rId1"/></sheets>
</workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
</Relationships>`,
		"xl/worksheets/sheet1.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<sheetData>` + sheetBody + `</sheetData>
</worksheet>`,
	}
}

func mustParse(t *testing.T, data []byte, settings TraceSettings) Graph {
	t.Helper()
	g, err := ParseWorkbook(data, settings)
	if err != nil {
		t.Fatalf("ParseWorkbook: %v", err)
	}
	return g
}

// findCell returns the formula cell at one address, or fails.
func findCell(t *testing.T, g Graph, sheet, addr string) FormulaCell {
	t.Helper()
	idx, ok := g.SheetIndex(sheet)
	if !ok {
		t.Fatalf("no sheet called %q", sheet)
	}
	row, col, err := ParseCellAddress(addr)
	if err != nil {
		t.Fatalf("bad address %q: %v", addr, err)
	}
	for _, c := range g.Cells {
		if c.Sheet == idx && c.Row == row && c.Col == col {
			return c
		}
	}
	t.Fatalf("no formula cell at %s!%s", sheet, addr)
	return FormulaCell{}
}

// declineAt reports the codes of the declines anchored to one cell.
func declineAt(g Graph, sheet, addr string) []string {
	idx, ok := g.SheetIndex(sheet)
	if !ok {
		return nil
	}
	row, col, err := ParseCellAddress(addr)
	if err != nil {
		return nil
	}
	var out []string
	for _, d := range g.Declines {
		if d.Sheet == idx && d.Row == row && d.Col == col {
			out = append(out, d.Code)
		}
	}
	sort.Strings(out)
	return out
}

func TestSampleWorkbookReadsEverySheet(t *testing.T) {
	g := mustParse(t, SampleWorkbook(), testSettings())
	want := []string{"Inputs", "Model", "Summary"}
	if len(g.Sheets) != len(want) {
		t.Fatalf("read %d sheets, want %d: %+v", len(g.Sheets), len(want), g.Sheets)
	}
	for i, name := range want {
		if g.Sheets[i].Name != name {
			t.Errorf("sheet %d is %q, want %q", i, g.Sheets[i].Name, name)
		}
		if g.Sheets[i].Index != i {
			t.Errorf("sheet %q has index %d, want %d", name, g.Sheets[i].Index, i)
		}
	}
}

// The defect this app is built around: a shared group stores its formula once,
// on the master, and every other cell of the group carries only the group's
// number. A reader that goes by the stored text finds one cell of the group and
// silently misses the rest.
func TestSharedGroupSiblingsCarryNoTextAndAreStillRead(t *testing.T) {
	g := mustParse(t, SampleWorkbook(), testSettings())

	master := findCell(t, g, "Inputs", "E4")
	if master.Construct != ConstructSharedMaster {
		t.Errorf("E4 is %s, want %s", master.Construct, ConstructSharedMaster)
	}
	if master.Derived {
		t.Error("E4 stores its own text, so it is not derived")
	}

	for _, addr := range []string{"E5", "E6", "E7"} {
		sib := findCell(t, g, "Inputs", addr)
		if sib.Construct != ConstructSharedSibling {
			t.Errorf("%s is %s, want %s", addr, sib.Construct, ConstructSharedSibling)
		}
		if !sib.Derived {
			t.Errorf("%s stores no formula text, so its text must be marked derived", addr)
		}
		if sib.Text != "$C$4*2" {
			t.Errorf("%s derived %q, want %q", addr, sib.Text, "$C$4*2")
		}
		if sib.MasterRow != 4 || sib.MasterCol != 5 {
			t.Errorf("%s says its master is %s, want E4", addr, cellName(sib.MasterRow, sib.MasterCol))
		}
	}
}

func TestSharedSiblingShiftsRelativeReferencesOnly(t *testing.T) {
	body := `<row r="1"><c r="B1"><f t="shared" ref="B1:B3" si="0">A1+$A$9+A$5+$A6</f><v>1</v></c></row>
<row r="2"><c r="B2"><f t="shared" si="0"/><v>1</v></c></row>
<row r="3"><c r="B3"><f t="shared" si="0"/><v>1</v></c></row>`
	g := mustParse(t, buildWorkbook(t, minimalParts(body)), testSettings())

	want := map[string]string{
		"B1": "A1+$A$9+A$5+$A6",
		"B2": "A2+$A$9+A$5+$A7",
		"B3": "A3+$A$9+A$5+$A8",
	}
	for addr, text := range want {
		got := findCell(t, g, "One", addr).Text
		if got != text {
			t.Errorf("%s is %q, want %q", addr, got, text)
		}
	}
}

func TestEveryDeclinedConstructIsReportedByCellAddress(t *testing.T) {
	g := mustParse(t, SampleWorkbook(), testSettings())

	want := map[string]string{
		"F4": ConstructIndirect,
		"G4": ConstructOffset,
		"H4": ConstructArrayFormula,
		"I4": ConstructDataTableFormula,
		"K4": ConstructExternalRef,
		"L4": ConstructThreeDRef,
		"M4": ConstructTableRef,
		"N4": ConstructSpillRef,
		"O4": ConstructLetFormula,
		"P4": ConstructLambdaFormula,
		"S4": ConstructNameFormula,
	}
	for addr, code := range want {
		got := declineAt(g, "Inputs", addr)
		found := false
		for _, c := range got {
			if c == code {
				found = true
			}
		}
		if !found {
			t.Errorf("Inputs!%s: declines are %v, and %s is not among them", addr, got, code)
		}
	}

	// And the two that are not on a cell at all.
	byCode := map[string]int{}
	for _, d := range g.Declines {
		byCode[d.Code]++
	}
	if byCode[ConstructExternalLinkPart] != 1 {
		t.Errorf("the link to another workbook was reported %d times, want once", byCode[ConstructExternalLinkPart])
	}
	// GrowthGuess is defined as an expression, so it is declined where it is
	// defined as well as where it is used.
	if byCode[ConstructNameFormula] != 2 {
		t.Errorf("the name defined by an expression was reported %d times, want twice "+
			"(where it is defined and where it is used)", byCode[ConstructNameFormula])
	}
}

func TestEveryFindingQuotesTheFileItCameFrom(t *testing.T) {
	g := mustParse(t, SampleWorkbook(), testSettings())
	if len(g.Declines) == 0 || len(g.Terminals) == 0 {
		t.Fatal("the sample workbook produced no declines or no end points, so this proves nothing")
	}

	check := func(kind, part, evidence string) {
		t.Helper()
		if evidence == "" {
			t.Errorf("%s in %s carries no evidence", kind, part)
			return
		}
		if evidence == part {
			// Some findings are about a part's existence rather than about
			// anything written inside it — a link to another workbook, a part
			// that did not parse. The literal thing they were read from is the
			// part's own name, which is what they quote.
			return
		}
		text, ok := SamplePart(part)
		if !ok {
			t.Errorf("%s quotes %q from %s, which is not a part of the workbook",
				kind, evidence, part)
			return
		}
		if strings.Contains(text, evidence) || strings.Contains(text, xmlEscape(evidence)) {
			return
		}
		t.Errorf("%s in %s quotes %q, which is not in that part", kind, part, evidence)
	}

	for _, d := range g.Declines {
		check("decline "+d.Code, d.Part, d.Evidence)
	}
	for _, tm := range g.Terminals {
		check("end point "+tm.Code, tm.Part, tm.Evidence)
	}
	for _, c := range g.Cells {
		if c.Derived {
			// A shared sibling's text is derived and the file stores none, which
			// is exactly why the finding says so.
			continue
		}
		check("formula", g.Sheets[c.Sheet].Part, c.Text)
	}
}

// xmlEscape writes the three characters a spreadsheet escapes in stored text
// back the way the file writes them, so a formula that decoded as `A1<2` can be
// looked for in a part that stores it as `A1&lt;2`.
func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func TestEndPointsAreReadFromEveryPartThatCarriesThem(t *testing.T) {
	g := mustParse(t, SampleWorkbook(), testSettings())
	byCode := map[string]int{}
	for _, tm := range g.Terminals {
		byCode[tm.Code]++
	}
	for _, code := range []string{
		ConstructChartSeries, ConstructPivotSource, ConstructPrintArea,
		ConstructPrintTitles, ConstructNameRangeTarget, ConstructDataValidation,
		ConstructConditionalFormat, ConstructTableRange,
	} {
		if byCode[code] == 0 {
			t.Errorf("no end point of kind %s was read out of the sample workbook", code)
		}
	}
}

func TestPrecedentsResolveAcrossSheetsAndDownWholeColumns(t *testing.T) {
	g := mustParse(t, SampleWorkbook(), testSettings())
	inputs, _ := g.SheetIndex("Inputs")

	a2 := findCell(t, g, "Model", "A2")
	if len(a2.Precedents) != 2 {
		t.Fatalf("Model!A2 reads %d references, want 2: %+v", len(a2.Precedents), a2.Precedents)
	}
	for _, p := range a2.Precedents {
		if p.Sheet != inputs {
			t.Errorf("Model!A2 reads a reference on sheet %d, want Inputs (%d)", p.Sheet, inputs)
		}
	}
	if !contains(a2.Notes, ConstructCrossSheetRef) {
		t.Errorf("Model!A2 reads another sheet and does not say so: %v", a2.Notes)
	}

	a3 := findCell(t, g, "Model", "A3")
	if len(a3.Precedents) != 1 || !a3.Precedents[0].WholeColumn() {
		t.Fatalf("Model!A3 should read one whole column, got %+v", a3.Precedents)
	}
	if !contains(a3.Notes, ConstructWholeColumnRef) {
		t.Errorf("Model!A3 reads a whole column and does not say so: %v", a3.Notes)
	}

	// The comparison in Model!A5 is stored escaped, so this also proves the
	// reader decodes before it scans.
	a5 := findCell(t, g, "Model", "A5")
	if !strings.Contains(a5.Text, "<") {
		t.Errorf("Model!A5 reads %q; the stored `&lt;` was not decoded", a5.Text)
	}
	if len(a5.Precedents) != 1 {
		t.Errorf("Model!A5 reads %d references, want 1: %+v", len(a5.Precedents), a5.Precedents)
	}
}

func TestDefinedNameStandingForARangeIsFollowed(t *testing.T) {
	g := mustParse(t, SampleWorkbook(), testSettings())
	inputs, _ := g.SheetIndex("Inputs")

	r4 := findCell(t, g, "Inputs", "R4")
	if len(r4.Precedents) != 1 {
		t.Fatalf("Inputs!R4 reads %d references through the name, want 1: %+v", len(r4.Precedents), r4.Precedents)
	}
	got := r4.Precedents[0]
	if got != CellRef(inputs, 4, 3) {
		t.Errorf("the name resolved to %+v, want Inputs!C4", got)
	}
	if !contains(r4.Notes, ConstructNameRangeUsed) {
		t.Errorf("Inputs!R4 reads a workbook name and does not say so: %v", r4.Notes)
	}
}

func TestAWorkbookThatIsNotAWorkbookIsRefusedRatherThanReportedEmpty(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"not a zip", []byte("this is not a spreadsheet")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := ParseWorkbook(c.data, testSettings()); err == nil {
				t.Fatal("this was read as a workbook, which would report a clean answer for bytes nothing could read")
			}
		})
	}

	// A zip with no workbook part in it is the same defect wearing a different
	// hat: it opens, and it is not a workbook.
	data := buildWorkbook(t, map[string]string{"hello.txt": "not a workbook"})
	if _, err := ParseWorkbook(data, testSettings()); err == nil {
		t.Fatal("a zip with no workbook part was read as a workbook")
	}
}

func TestAnEncryptedWorkbookSaysSoAndReportsNothingElse(t *testing.T) {
	data := buildWorkbook(t, map[string]string{
		"EncryptionInfo":   "binary",
		"EncryptedPackage": "binary",
	})
	g := mustParse(t, data, testSettings())
	if len(g.Cells) != 0 || len(g.Terminals) != 0 {
		t.Fatalf("an encrypted workbook produced %d cells and %d end points", len(g.Cells), len(g.Terminals))
	}
	if len(g.Declines) != 1 || g.Declines[0].Code != ConstructEncryptedPackage {
		t.Fatalf("declines are %+v, want exactly one %s", g.Declines, ConstructEncryptedPackage)
	}
}

func TestAWorkbookOverTheLimitIsNotReadAtAll(t *testing.T) {
	settings := testSettings()
	settings.MaxWorkbookBytes = 10
	g := mustParse(t, SampleWorkbook(), settings)
	if !g.TooLarge {
		t.Fatal("a workbook over the limit was read")
	}
	if len(g.Cells) != 0 {
		t.Errorf("a workbook that was not read produced %d formula cells", len(g.Cells))
	}
	if g.LimitBytes != 10 {
		t.Errorf("the report says the limit was %d, want 10", g.LimitBytes)
	}
}

func TestTheFormulaCapIsReportedWhereItBites(t *testing.T) {
	settings := testSettings()
	settings.MaxFormulaCells = 3
	g := mustParse(t, SampleWorkbook(), settings)
	if !g.CapReached {
		t.Fatal("the cap was set to 3 and the sample workbook has more formulas than that")
	}
	if g.CellsRead != 3 {
		t.Errorf("read %d formula cells under a cap of 3", g.CellsRead)
	}
	found := false
	for _, d := range g.Declines {
		if d.Code == ConstructFormulaCap && d.OnCell() {
			found = true
		}
	}
	if !found {
		t.Error("the cap was reached and no finding says where")
	}
}

func TestAMissingSheetPartIsReportedRatherThanSkipped(t *testing.T) {
	parts := minimalParts(`<row r="1"><c r="A1"><f>B1+1</f><v>1</v></c></row>`)
	delete(parts, "xl/worksheets/sheet1.xml")
	g := mustParse(t, buildWorkbook(t, parts), testSettings())
	if len(g.Cells) != 0 {
		t.Fatalf("a workbook whose only sheet is missing produced %d formula cells", len(g.Cells))
	}
	found := false
	for _, d := range g.Declines {
		if d.Code == ConstructUnreadablePart {
			found = true
		}
	}
	if !found {
		t.Fatalf("the sheet part is missing and nothing said so: %+v", g.Declines)
	}
}

func TestASharedSiblingWithNoMasterIsReportedRatherThanGuessed(t *testing.T) {
	body := `<row r="1"><c r="B1"><f t="shared" si="7"/><v>1</v></c></row>`
	g := mustParse(t, buildWorkbook(t, minimalParts(body)), testSettings())
	if len(g.Cells) != 0 {
		t.Fatalf("a sibling with no master produced a formula cell: %+v", g.Cells)
	}
	if got := declineAt(g, "One", "B1"); len(got) != 1 || got[0] != ConstructUnreadablePart {
		t.Fatalf("declines at B1 are %v, want one %s", got, ConstructUnreadablePart)
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// mustDate reads a date in a test and fails loudly rather than returning a zero
// one, which would make a later assertion fail somewhere else.
func mustDate(t *testing.T, text string) Date {
	t.Helper()
	d, err := ParseDate(text)
	if err != nil {
		t.Fatalf("ParseDate(%q): %v", text, err)
	}
	return d
}

// Every construct the reader declines is demonstrated on a real file.
//
// This is the claim the whole app rests on: that it says where it gave up. A
// claim like that is worth nothing without a workbook that makes it give up in
// each of the ways it can, so the shipped sample carries one of each, the four
// that only a limit or a broken file can produce have their own fixtures here,
// and this test asserts that between them every declined row in the corpus is
// actually reached.
func TestEveryDeclinedConstructInTheCorpusIsProducedBySomeFixture(t *testing.T) {
	produced := map[string]bool{}
	note := func(g Graph) {
		for _, d := range g.Declines {
			produced[d.Code] = true
		}
	}

	// The sample workbook, which carries one of each construct a formula can
	// hold.
	note(mustParse(t, SampleWorkbook(), testSettings()))

	// A cap on how many formulas are read.
	capped := testSettings()
	capped.MaxFormulaCells = 3
	note(mustParse(t, SampleWorkbook(), capped))

	// A workbook whose only sheet part is missing.
	missing := minimalParts(`<row r="1"><c r="A1"><f>B1+1</f><v>1</v></c></row>`)
	delete(missing, "xl/worksheets/sheet1.xml")
	note(mustParse(t, buildWorkbook(t, missing), testSettings()))

	// A workbook whose contents are encrypted.
	note(mustParse(t, buildWorkbook(t, map[string]string{
		"EncryptionInfo": "binary", "EncryptedPackage": "binary",
	}), testSettings()))

	// And the one that only a trace can produce, because it is about how far the
	// walk got rather than about the file.
	shallow := testSettings()
	shallow.MaxDepth = 1
	g := mustParse(t, SampleWorkbook(), shallow)
	sel, errs := ParseSelection(SampleSelection, g)
	if !errs.OK() {
		t.Fatalf("ParseSelection: %v", errs)
	}
	rep := TraceDownstream(g, sel, seedCorpus(t), shallow)
	for _, u := range rep.Unfollowed {
		produced[u.Code] = true
	}

	var missingCodes []string
	for _, c := range seedConstructs(t) {
		if c.Disposition != DispositionDeclined {
			continue
		}
		if !produced[c.Code] {
			missingCodes = append(missingCodes, c.Code)
		}
	}
	if len(missingCodes) > 0 {
		t.Fatalf("the corpus declines these constructs and no fixture in this package "+
			"ever produces one, so nothing checks that they are reported at all: %v",
			missingCodes)
	}
	t.Logf("%d declined construct(s) produced across the fixtures", len(produced))
}
