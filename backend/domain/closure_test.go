package domain

import (
	"strings"
	"testing"
)

// traceSample parses the sample workbook and traces one selection through the
// corpus that actually ships.
func traceSample(t *testing.T, selection string, settings TraceSettings) (Graph, TextReport) {
	t.Helper()
	g := mustParse(t, SampleWorkbook(), settings)
	corpus := seedCorpus(t)
	sel, errs := ParseSelection(selection, g)
	if !errs.OK() {
		t.Fatalf("ParseSelection(%q): %v", selection, errs)
	}
	rep := TraceDownstream(g, sel, corpus, settings)
	rep.WorkbookName = SampleWorkbookName
	return g, NewTextReport(rep, g, corpus)
}

// This is the report the explainer works through and the demo seed stores. Every
// line of it is asserted, because a trace that is roughly right is a trace
// nobody can check.
func TestTheSampleTraceIsExactlyThis(t *testing.T) {
	_, rep := traceSample(t, SampleSelection, testSettings())

	wantDownstream := []string{
		"Inputs!D4 " + ConstructCellFormula,
		"Inputs!E4 " + ConstructSharedMaster,
		"Inputs!G4 " + ConstructCellFormula,
		"Inputs!R4 " + ConstructCellFormula,
		"Inputs!E5 " + ConstructSharedSibling,
		"Inputs!E6 " + ConstructSharedSibling,
		"Inputs!E7 " + ConstructSharedSibling,
		"Model!A2 " + ConstructCellFormula,
		"Model!A3 " + ConstructCellFormula,
		"Model!A5 " + ConstructCellFormula,
		"Inputs!D5 " + ConstructCellFormula,
		"Model!A4 " + ConstructCellFormula,
		"Summary!B2 " + ConstructCellFormula,
	}
	if got := locations(rep.Downstream); !equalStrings(got, wantDownstream) {
		t.Errorf("downstream is\n  %s\nwant\n  %s",
			strings.Join(got, "\n  "), strings.Join(wantDownstream, "\n  "))
	}

	wantDepth := map[string]int{
		"Inputs!D4": 1, "Inputs!E4": 1, "Inputs!E5": 1, "Inputs!E6": 1, "Inputs!E7": 1,
		"Inputs!G4": 1, "Inputs!R4": 1, "Model!A2": 1, "Model!A3": 1, "Model!A5": 1,
		"Inputs!D5": 2, "Model!A4": 2, "Summary!B2": 2,
	}
	for _, f := range rep.Downstream {
		if want, ok := wantDepth[f.Location()]; ok && f.Depth != want {
			t.Errorf("%s is at step %d, want %d", f.Location(), f.Depth, want)
		}
	}

	wantTerminals := []string{
		"Summary!B2:B5 " + ConstructChartSeries,
		"Model!A2:A5 " + ConstructConditionalFormat,
		"Model!A2 " + ConstructDataValidation,
		"Inputs!C4 " + ConstructNameRangeTarget,
		"Model!A1:D20 " + ConstructPivotSource,
		"Summary!A1:D10 " + ConstructPrintArea,
		"Model!A:A " + ConstructPrintTitles,
		"Model!A2:B6 " + ConstructTableRange,
	}
	if got := locations(rep.Terminals); !equalStrings(got, wantTerminals) {
		t.Errorf("end points are\n  %s\nwant\n  %s",
			strings.Join(got, "\n  "), strings.Join(wantTerminals, "\n  "))
	}

	wantUnfollowed := []string{
		"xl/externalLinks/externalLink1.xml " + ConstructExternalLinkPart,
		"xl/workbook.xml " + ConstructNameFormula,
		"Inputs!F4 " + ConstructIndirect,
		"Inputs!H4 " + ConstructArrayFormula,
		"Inputs!I4 " + ConstructDataTableFormula,
		"Inputs!K4 " + ConstructExternalRef,
		"Inputs!L4 " + ConstructThreeDRef,
		"Inputs!M4 " + ConstructTableRef,
		"Inputs!N4 " + ConstructSpillRef,
		"Inputs!O4 " + ConstructLetFormula,
		"Inputs!P4 " + ConstructLambdaFormula,
		"Inputs!S4 " + ConstructNameFormula,
		"Inputs!G4 " + ConstructOffset,
	}
	if got := locations(rep.Unfollowed); !equalStrings(got, wantUnfollowed) {
		t.Errorf("what could not be followed is\n  %s\nwant\n  %s",
			strings.Join(got, "\n  "), strings.Join(wantUnfollowed, "\n  "))
	}

	if rep.Complete {
		t.Error("the sample trace has twelve constructs it could not follow and calls itself complete")
	}
	if rep.HiddenCount != 12 {
		t.Errorf("%d of the unfollowed constructs could be hiding a chain, want 12", rep.HiddenCount)
	}
}

// The ranking is the difference between a warning a reader can act on and a
// wall of them. It is computable, so it is computed.
func TestADeclineOnACellAlreadyInTheAnswerIsNotHiding(t *testing.T) {
	_, rep := traceSample(t, SampleSelection, testSettings())

	var offset, indirect TraceFinding
	for _, f := range rep.Unfollowed {
		switch f.ConstructCode {
		case ConstructOffset:
			offset = f
		case ConstructIndirect:
			indirect = f
		}
	}
	if offset.ConstructCode == "" || indirect.ConstructCode == "" {
		t.Fatal("the sample workbook should carry one OFFSET and one INDIRECT")
	}
	// G4 reads $C$4 as well as calling OFFSET, so it is in the answer through a
	// reference this app did follow: the OFFSET cannot have hidden it.
	if offset.Hidden {
		t.Error("Inputs!G4 is in the answer already, so the OFFSET in it is not hiding this cell")
	}
	// F4's only reference is the one INDIRECT builds, so if that lands on the
	// selection, F4 and everything downstream of it is missing.
	if !indirect.Hidden {
		t.Error("Inputs!F4 is not in the answer, so the INDIRECT in it could be hiding a chain")
	}
	// And the ranking puts the hiding ones first.
	seenCovered := false
	for _, f := range rep.Unfollowed {
		if !f.Hidden {
			seenCovered = true
			continue
		}
		if seenCovered {
			t.Errorf("%s is hiding a chain and is listed after one that is not", f.Location())
		}
	}
}

// A selection nothing reads is the degenerate case, and it has to render a
// neutral state rather than a verdict.
func TestASelectionNothingReadsReportsAnEmptyChainRatherThanAVerdict(t *testing.T) {
	_, rep := traceSample(t, SampleEmptySelection, testSettings())

	if len(rep.Downstream) != 0 {
		t.Errorf("%s has %d formulas downstream of it, want none: %v",
			SampleEmptySelection, len(rep.Downstream), locations(rep.Downstream))
	}
	// The print area still covers it, and saying so is the whole point: a cell
	// nothing reads can still be on a page somebody prints.
	want := []string{"Summary!A1:D10 " + ConstructPrintArea}
	if got := locations(rep.Terminals); !equalStrings(got, want) {
		t.Errorf("end points are %v, want %v", got, want)
	}
	// Nothing is in the answer, so every decline is one that could be hiding
	// something, including the one that was covered for the other selection.
	if rep.HiddenCount != len(rep.Unfollowed) {
		t.Errorf("%d of %d declines are hiding, want all of them: nothing is in the answer",
			rep.HiddenCount, len(rep.Unfollowed))
	}
	text := rep.Text(TextOptions{})
	if !strings.Contains(text, "nothing: no formula in this workbook reads those cells") {
		t.Errorf("the empty chain does not say so plainly:\n%s", text)
	}
}

// One clean input that must produce nothing at all: no chain, no end point, and
// nothing the reader declined.
func TestACleanWorkbookProducesNoFindings(t *testing.T) {
	body := `<row r="1"><c r="A1"><v>1</v></c><c r="B1"><f>A1+1</f><v>2</v></c></row>
<row r="2"><c r="A2"><v>2</v></c><c r="B2"><f>A2+1</f><v>3</v></c></row>`
	g := mustParse(t, buildWorkbook(t, minimalParts(body)), testSettings())
	corpus := seedCorpus(t)

	// D9 is read by nothing, is covered by nothing, and the workbook carries
	// nothing the reader declines.
	sel, errs := ParseSelection("One!D9", g)
	if !errs.OK() {
		t.Fatalf("ParseSelection: %v", errs)
	}
	rep := NewTextReport(TraceDownstream(g, sel, corpus, testSettings()), g, corpus)

	if len(rep.Downstream) != 0 || len(rep.Terminals) != 0 || len(rep.Unfollowed) != 0 {
		t.Fatalf("a clean workbook produced %d downstream, %d end points and %d not followed",
			len(rep.Downstream), len(rep.Terminals), len(rep.Unfollowed))
	}
	if !rep.Complete {
		t.Error("nothing was declined and no cap was reached, so the answer is complete")
	}
	if !strings.Contains(rep.Text(TextOptions{}), "the answer is complete") {
		t.Error("a complete answer does not say so")
	}
}

func TestTheStepLimitIsReportedWhereTheChainWasStillGrowing(t *testing.T) {
	settings := testSettings()
	settings.MaxDepth = 1
	_, rep := traceSample(t, SampleSelection, settings)

	if !rep.DepthCapped {
		t.Fatal("the chain runs to step 2 and the limit was 1, so it was cut")
	}
	found := 0
	for _, f := range rep.Unfollowed {
		if f.ConstructCode == ConstructDepthCap {
			found++
			if f.Location() == "" {
				t.Error("a cut chain was reported with no location")
			}
		}
	}
	// Inputs!D5, Model!A4 and Summary!B2 are all one step past the limit.
	if found != 3 {
		t.Errorf("%d cells were reported as past the step limit, want 3", found)
	}
	if rep.Complete {
		t.Error("a trace that was cut short calls itself complete")
	}
}

// The limit must not fire on a trace that simply ran out of cells at the same
// moment, or the warning is about nothing.
func TestTheStepLimitIsSilentWhenTheChainEndedAnyway(t *testing.T) {
	settings := testSettings()
	settings.MaxDepth = 2
	_, rep := traceSample(t, SampleSelection, settings)
	if rep.DepthCapped {
		t.Error("the sample chain is two steps deep and the limit was 2, so nothing was cut")
	}
	if !strings.Contains(rep.Text(TextOptions{}), "chains this trace could not follow") {
		t.Error("the report does not carry its first section")
	}
}

func TestSwitchingAConstructOffStopsItsFindings(t *testing.T) {
	g := mustParse(t, SampleWorkbook(), testSettings())
	rows := seedConstructs(t)
	for i := range rows {
		if rows[i].Code == ConstructIndirect || rows[i].Code == ConstructChartSeries {
			rows[i].Active = false
		}
	}
	corpus := NewConstructSet(rows)
	sel, errs := ParseSelection(SampleSelection, g)
	if !errs.OK() {
		t.Fatalf("ParseSelection: %v", errs)
	}
	rep := NewTextReport(TraceDownstream(g, sel, corpus, testSettings()), g, corpus)

	for _, f := range rep.Unfollowed {
		if f.ConstructCode == ConstructIndirect {
			t.Error("INDIRECT was switched off and is still reported")
		}
	}
	for _, f := range rep.Terminals {
		if f.ConstructCode == ConstructChartSeries {
			t.Error("CHART-SERIES was switched off and is still reported")
		}
	}
	// And the chain is untouched: switching a row off changes what is
	// reported, never what reads what.
	if len(rep.Downstream) != 13 {
		t.Errorf("the chain is %d long after switching two rows off, want 13", len(rep.Downstream))
	}
}

func TestASelectionMustNameASheetOfThisWorkbook(t *testing.T) {
	g := mustParse(t, SampleWorkbook(), testSettings())
	cases := []struct {
		name string
		text string
	}{
		{"empty", "   "},
		{"no sheet name", "C4"},
		{"a sheet that is not here", "Ledger!C4"},
		{"not a reference at all", "Inputs!the top left one"},
		{"too long", "Inputs!" + strings.Repeat("A1,Inputs!", 60)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, errs := ParseSelection(c.text, g); errs.OK() {
				t.Fatalf("%q was accepted as a selection", c.text)
			} else if errs["selection"] == "" {
				t.Fatalf("the rejection does not name the field: %v", errs)
			}
		})
	}
}

func TestASelectionOfSeveralRangesIsRead(t *testing.T) {
	g := mustParse(t, SampleWorkbook(), testSettings())
	sel, errs := ParseSelection("Inputs!C4, 'Model'!A2:A3", g)
	if !errs.OK() {
		t.Fatalf("ParseSelection: %v", errs)
	}
	if len(sel.Refs) != 2 {
		t.Fatalf("read %d ranges, want 2", len(sel.Refs))
	}
	inputs, _ := g.SheetIndex("Inputs")
	model, _ := g.SheetIndex("Model")
	if sel.Refs[0] != CellRef(inputs, 4, 3) {
		t.Errorf("the first range is %+v, want Inputs!C4", sel.Refs[0])
	}
	if sel.Refs[1] != NewRef(model, 2, 1, 3, 1) {
		t.Errorf("the second range is %+v, want Model!A2:A3", sel.Refs[1])
	}
}

func TestAWorkbookTooLargeToReadSaysSoRatherThanReportingNothingDownstream(t *testing.T) {
	settings := testSettings()
	settings.MaxWorkbookBytes = 10
	g := mustParse(t, SampleWorkbook(), settings)
	corpus := seedCorpus(t)
	rep := TraceDownstream(g, Selection{Text: "Inputs!C4"}, corpus, settings)
	rep.WorkbookName = SampleWorkbookName
	text := NewTextReport(rep, g, corpus).Text(TextOptions{})

	if !strings.Contains(text, "not read") {
		t.Errorf("a workbook that was never read does not say so:\n%s", text)
	}
	if strings.Contains(text, "the answer is complete") {
		t.Errorf("a workbook that was never read reports a complete answer:\n%s", text)
	}
}

func TestTheReportPutsWhatItCouldNotFollowFirst(t *testing.T) {
	_, rep := traceSample(t, SampleSelection, testSettings())
	text := rep.Text(TextOptions{})

	first := strings.Index(text, "chains this trace could not follow")
	second := strings.Index(text, "formulas downstream of the selection")
	third := strings.Index(text, "what sits at the end of the chain")
	if first < 0 || second < 0 || third < 0 {
		t.Fatalf("the report is missing one of its three sections:\n%s", text)
	}
	if !(first < second && second < third) {
		t.Errorf("the sections are in the order %d, %d, %d; what could not be followed must come first",
			first, second, third)
	}
}

func TestVerboseOutputCarriesWhatTheFindingLeavesOpen(t *testing.T) {
	_, rep := traceSample(t, SampleSelection, testSettings())
	text := rep.Text(TextOptions{Verbose: true})
	if !strings.Contains(text, "leaves open:") {
		t.Error("the verbose report does not say what a finding leaves open")
	}
	if !strings.Contains(text, "by hand:") {
		t.Error("the verbose report does not say what can be done by hand")
	}
	plain := rep.Text(TextOptions{})
	if strings.Contains(plain, "leaves open:") {
		t.Error("the one-line report carries the verbose block")
	}
}

func TestEverySavedFindingCarriesTheCorpusWordingItWasProducedUnder(t *testing.T) {
	g := mustParse(t, SampleWorkbook(), testSettings())
	corpus := seedCorpus(t)
	sel, errs := ParseSelection(SampleSelection, g)
	if !errs.OK() {
		t.Fatalf("ParseSelection: %v", errs)
	}
	rep := TraceDownstream(g, sel, corpus, testSettings())
	findings := FlattenReport(rep, g, corpus)

	if len(findings) == 0 {
		t.Fatal("the sample trace produced no findings")
	}
	for i, f := range findings {
		if f.FindingNo != i+1 {
			t.Errorf("finding %d is numbered %d", i, f.FindingNo)
		}
		if !f.Kind.Known() {
			t.Errorf("finding %d has the kind %q", f.FindingNo, f.Kind)
		}
		if f.ConstructTitle == "" || f.LeavesOpen == "" || f.Guidance == "" {
			t.Errorf("finding %d (%s) was saved without the corpus wording it was produced under",
				f.FindingNo, f.ConstructCode)
		}
		if f.Evidence == "" && f.Kind != KindDownstream {
			t.Errorf("finding %d (%s) quotes nothing from the file", f.FindingNo, f.ConstructCode)
		}
	}
	// And the three outputs come out in their fixed order.
	kinds := []FindingKind{}
	for _, f := range findings {
		if len(kinds) == 0 || kinds[len(kinds)-1] != f.Kind {
			kinds = append(kinds, f.Kind)
		}
	}
	want := []FindingKind{KindUnfollowed, KindDownstream, KindTerminal}
	if len(kinds) != len(want) {
		t.Fatalf("the findings run through the kinds %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Errorf("the findings run through the kinds %v, want %v", kinds, want)
			break
		}
	}
}

// A construct the reader declines, sitting on a cell that was NAMED, is the
// third case, and it is the one a warning must not be raised for.
//
// Whether a cell is downstream of the selection is decided by what reads it,
// and the readers of a named cell are found by scanning every formula in the
// workbook against the selection's rectangles. The named cell's own formula is
// never consulted for that, so a reference this app will not follow, inside a
// cell that was named, cannot remove anything from the answer. Reporting it as
// hiding one would say "this cell is not in the answer" about the very cell
// that was asked about, and would flip the exit status of a build that is
// simply changing a column with an OFFSET in it.
func TestADeclineOnACellOfTheSelectionIsNotHiding(t *testing.T) {
	body := `<row r="1"><c r="A1"><v>1</v></c>` +
		`<c r="B1"><f>OFFSET($A$1,0,0)</f><v>1</v></c>` +
		`<c r="C1"><f>B1*2</f><v>2</v></c></row>`
	g := mustParse(t, buildWorkbook(t, minimalParts(body)), testSettings())
	corpus := seedCorpus(t)
	sel, errs := ParseSelection("One!B1", g)
	if !errs.OK() {
		t.Fatalf("ParseSelection: %v", errs)
	}
	raw := TraceDownstream(g, sel, corpus, testSettings())

	// The OFFSET is still reported — it is still a construct this app would not
	// follow, and it still leaves open what B1 reads.
	if len(raw.Unfollowed) != 1 || raw.Unfollowed[0].Code != ConstructOffset {
		t.Fatalf("the workbook carries one OFFSET; the report holds %d unfollowed: %+v",
			len(raw.Unfollowed), raw.Unfollowed)
	}
	if raw.Unfollowed[0].Hidden {
		t.Error("One!B1 is the selection, so the OFFSET in it is hiding nothing")
	}
	if !raw.Unfollowed[0].InSelection {
		t.Error("One!B1 is one of the cells that were named")
	}
	if raw.HiddenCount() != 0 {
		t.Errorf("%d construct(s) counted as hiding a chain, want none", raw.HiddenCount())
	}
	if !raw.Complete() {
		t.Error("nothing is missing from this answer, so a script must not be told it is incomplete")
	}

	// And the reason it is hiding nothing: everything downstream of B1 was
	// found from the selection itself, OFFSET or no OFFSET.
	rep := NewTextReport(raw, g, corpus)
	if got, want := locations(rep.Downstream), []string{"One!C1 " + ConstructCellFormula}; !equalStrings(got, want) {
		t.Errorf("downstream of One!B1 is %v, want %v", got, want)
	}

	text := rep.Text(TextOptions{})
	if strings.Contains(text, "this cell is not in the answer") {
		t.Errorf("the report says a named cell is not in the answer:\n%s", text)
	}
	if !strings.Contains(text, "one of the cells you named") {
		t.Errorf("the report does not say why this decline is harmless:\n%s", text)
	}
	if !strings.Contains(text, "the answer is complete") {
		t.Errorf("a complete answer does not say so:\n%s", text)
	}
}

// The landing page tells a reader they can put this in a build and get one line
// per finding. That is a promise about the output, so it is a test.
func TestBriefOutputIsExactlyOneLinePerFinding(t *testing.T) {
	_, rep := traceSample(t, SampleSelection, testSettings())

	findings := make([]TraceFinding, 0,
		len(rep.Unfollowed)+len(rep.Downstream)+len(rep.Terminals))
	findings = append(findings, rep.Unfollowed...)
	findings = append(findings, rep.Downstream...)
	findings = append(findings, rep.Terminals...)
	if len(findings) == 0 {
		t.Fatal("the sample trace produced no findings to count")
	}

	brief := rep.Text(TextOptions{})
	lines := strings.Split(strings.TrimRight(brief, "\n"), "\n")
	prefix := rep.WorkbookName + ":"

	// The workbook name starts every finding's line, and two others: the line
	// that says what was asked, and the line that counts what was found.
	named := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "        ") {
			t.Errorf("the brief report carries a line under a finding: %q", line)
		}
		if strings.HasPrefix(line, prefix) {
			named++
		}
	}
	if want := len(findings) + 2; named != want {
		t.Errorf("%d lines carry the workbook name, want %d: %d findings plus the question and the count",
			named, want, len(findings))
	}
	for _, f := range findings {
		at := prefix + f.Location() + ":"
		n := 0
		for _, line := range lines {
			if strings.HasPrefix(line, at) {
				n++
			}
		}
		if n < 1 {
			t.Errorf("finding %d at %s is on no line of the brief report", f.FindingNo, f.Location())
		}
	}
	// The evidence is folded into the line rather than dropped: it is the part
	// a reader checks against their own file.
	if !strings.Contains(brief, " | =") {
		t.Errorf("the brief report carries no evidence:\n%s", brief)
	}

	// And the default form is the other one, which is why the flag exists.
	if verbose := rep.Text(TextOptions{Verbose: true}); len(strings.Split(verbose, "\n")) <= len(lines) {
		t.Error("the verbose report is no longer than the brief one")
	}
}
