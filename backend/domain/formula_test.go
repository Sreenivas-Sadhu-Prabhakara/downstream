package domain

import (
	"sort"
	"strings"
	"testing"
)

// testEnv is a two-sheet workbook with two names in it, which is enough to
// exercise every shape a reference can take.
func testEnv() RefEnv {
	return RefEnv{
		Home: 0,
		Sheets: map[string]int{
			"one":      0,
			"two":      1,
			"op build": 2,
		},
		Names: map[string]DefinedName{
			"BASE": {
				Name: "Base", Scope: SheetUnknown, Text: "One!$C$4",
				Refs: []Ref{CellRef(0, 4, 3)}, IsRange: true,
			},
			"GUESS": {
				Name: "Guess", Scope: SheetUnknown, Text: "One!$C$4*1.1",
			},
		},
	}
}

func refStrings(refs []Ref) []string {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		out = append(out, itoa(r.Sheet)+"!"+r.String())
	}
	sort.Strings(out)
	return out
}

func declineStrings(decs []ScanDecline) []string {
	out := make([]string, 0, len(decs))
	for _, d := range decs {
		out = append(out, d.Code+" "+d.Evidence)
	}
	sort.Strings(out)
	return out
}

func TestScanFormulaReadsEveryShapeAReferenceTakes(t *testing.T) {
	tests := []struct {
		name     string
		formula  string
		refs     []string
		declines []string
		notes    []string
	}{
		{
			name:    "a cell on the same sheet",
			formula: "C4*2",
			refs:    []string{"0!C4"},
		},
		{
			name:    "anchors are read and do not change the cell",
			formula: "$C$4+C$4+$C4",
			refs:    []string{"0!C4"},
		},
		{
			name:    "a rectangle",
			formula: "SUM(A1:B9)",
			refs:    []string{"0!A1:B9"},
			notes:   []string{ConstructRangeRef},
		},
		{
			name:    "a whole column",
			formula: "SUM(C:C)",
			refs:    []string{"0!C:C"},
			notes:   []string{ConstructWholeColumnRef},
		},
		{
			name:    "a whole row",
			formula: "SUM(3:3)",
			refs:    []string{"0!3:3"},
			notes:   []string{ConstructWholeColumnRef},
		},
		{
			name:    "another sheet, unquoted",
			formula: "Two!A1",
			refs:    []string{"1!A1"},
			notes:   []string{ConstructCrossSheetRef},
		},
		{
			name:    "another sheet, quoted because its name has a space",
			formula: "'Op Build'!$C$4:$D$9",
			refs:    []string{"2!C4:D9"},
			notes:   []string{ConstructCrossSheetRef, ConstructRangeRef},
		},
		{
			// The reason for a left-to-right scan rather than a pattern: a
			// function name is made of the same bytes as a cell address, and
			// LOG10 is a perfectly good address.
			name:    "a function whose name reads as a cell address",
			formula: "LOG10(A1)",
			refs:    []string{"0!A1"},
		},
		{
			name:    "a colon inside a quoted string is not a range",
			formula: `IF(A1="a:b",B1,C1)`,
			refs:    []string{"0!A1", "0!B1", "0!C1"},
		},
		{
			name:    "a name standing for a range is followed",
			formula: "Base+1",
			refs:    []string{"0!C4"},
			notes:   []string{ConstructNameRangeUsed},
		},
		{
			name:     "a name defined as an expression is not",
			formula:  "Guess*2",
			declines: []string{ConstructNameFormula + " Guess"},
		},
		{
			name:     "INDIRECT, with the arguments still read",
			formula:  `INDIRECT("One!C"&A1)`,
			refs:     []string{"0!A1"},
			declines: []string{ConstructIndirect + " INDIRECT("},
		},
		{
			name:     "OFFSET, with the anchor still read",
			formula:  "OFFSET($C$4,A1,0)",
			refs:     []string{"0!A1", "0!C4"},
			declines: []string{ConstructOffset + " OFFSET("},
		},
		{
			name:     "a reference into another workbook",
			formula:  "[1]Prices!$A$1",
			declines: []string{ConstructExternalRef + " [1]Prices!$A$1"},
		},
		{
			name:     "a reference into another workbook whose sheet name is quoted",
			formula:  "'[2]Price List'!$A$1",
			declines: []string{ConstructExternalRef + " '[2]Price List'!$A$1"},
		},
		{
			name:     "a run of sheets",
			formula:  "SUM(One:Two!A1)",
			declines: []string{ConstructThreeDRef + " One:Two!A1"},
		},
		{
			name:     "a run of sheets whose names are quoted",
			formula:  "SUM('One:Op Build'!A1)",
			declines: []string{ConstructThreeDRef + " 'One:Op Build'!A1"},
		},
		{
			name:     "a structured reference",
			formula:  "SUM(Table1[Amount])",
			declines: []string{ConstructTableRef + " Table1[Amount]"},
		},
		{
			name:     "a structured reference written from inside its own table",
			formula:  "[@Amount]*2",
			declines: []string{ConstructTableRef + " [@Amount]"},
		},
		{
			name:     "the spill operator, with the anchor still read",
			formula:  "SUM(A1#)",
			refs:     []string{"0!A1"},
			declines: []string{ConstructSpillRef + " A1#"},
		},
		{
			name:     "the spill operator as the file stores it",
			formula:  "SUM(_xlfn.ANCHORARRAY(A1))",
			refs:     []string{"0!A1"},
			declines: []string{ConstructSpillRef + " _xlfn.ANCHORARRAY("},
		},
		{
			name:     "LET",
			formula:  "_xlfn.LET(x,A1,x*2)",
			refs:     []string{"0!A1"},
			declines: []string{ConstructLetFormula + " _xlfn.LET("},
		},
		{
			name:     "LAMBDA",
			formula:  "_xlfn.LAMBDA(a,a*2)(A1)",
			refs:     []string{"0!A1"},
			declines: []string{ConstructLambdaFormula + " _xlfn.LAMBDA("},
		},
		{
			name:     "a sheet that is not in this workbook",
			formula:  "Ledger!A1",
			declines: []string{ConstructUnreadablePart + " Ledger!A1"},
		},
		{
			name:    "numbers and operators are not references",
			formula: "1+2*3/4-5",
		},
		{
			name:    "a string that looks like a reference is not one",
			formula: `"A1"&"B2"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ScanFormula(tc.formula, testEnv())

			wantRefs := tc.refs
			if wantRefs == nil {
				wantRefs = []string{}
			}
			if gotRefs := refStrings(got.Refs); !equalStrings(gotRefs, wantRefs) {
				t.Errorf("reads %v, want %v", gotRefs, wantRefs)
			}

			wantDeclines := tc.declines
			if wantDeclines == nil {
				wantDeclines = []string{}
			}
			if gotDeclines := declineStrings(got.Declines); !equalStrings(gotDeclines, wantDeclines) {
				t.Errorf("declines %v, want %v", gotDeclines, wantDeclines)
			}

			for _, note := range tc.notes {
				if !contains(got.Notes, note) {
					t.Errorf("the notes are %v and do not carry %s", got.Notes, note)
				}
			}
		})
	}
}

func TestShiftFormulaMovesOnlyWhatIsNotAnchored(t *testing.T) {
	tests := []struct {
		name          string
		text          string
		rows, cols    int
		want          string
		wantUnchanged bool
	}{
		{name: "a relative cell moves both ways", text: "A1", rows: 2, cols: 3, want: "D3"},
		{name: "an anchored cell does not move", text: "$A$1", rows: 2, cols: 3, want: "$A$1"},
		{name: "half-anchored moves the other half", text: "A$1", rows: 2, cols: 3, want: "D$1"},
		{name: "half-anchored the other way", text: "$A1", rows: 2, cols: 3, want: "$A3"},
		{name: "a range moves at both ends", text: "A1:B2", rows: 1, cols: 1, want: "B2:C3"},
		{name: "a sheet name is left alone", text: "Two!A1", rows: 1, cols: 0, want: "Two!A2"},
		{name: "a quoted sheet name is left alone", text: "'Op Build'!A1", rows: 1, cols: 0, want: "'Op Build'!A2"},
		{name: "a function name is not an address", text: "LOG10(A1)", rows: 1, cols: 0, want: "LOG10(A2)"},
		{name: "text inside quotes is left alone", text: `IF(A1="A1",1,0)`, rows: 1, cols: 0, want: `IF(A2="A1",1,0)`},
		{name: "a whole column moves sideways only", text: "SUM(C:C)", rows: 5, cols: 1, want: "SUM(D:D)"},
		{name: "a number is not an address", text: "A1*100", rows: 1, cols: 0, want: "A2*100"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ShiftFormula(tc.text, tc.rows, tc.cols); got != tc.want {
				t.Errorf("ShiftFormula(%q, %d, %d) = %q, want %q", tc.text, tc.rows, tc.cols, got, tc.want)
			}
		})
	}
}

// A shift that would run off the top or the left of the grid must leave the
// reference as it stands rather than produce an address that cannot exist.
func TestShiftFormulaRefusesToRunOffTheGrid(t *testing.T) {
	for _, text := range []string{"A1", "A1:B2", "B2"} {
		got := ShiftFormula(text, -50, -50)
		if got != text {
			t.Errorf("ShiftFormula(%q, -50, -50) = %q; a reference that cannot move must be left alone", text, got)
		}
	}
}

func TestCellAddressesRoundTrip(t *testing.T) {
	tests := []struct {
		text string
		row  int
		col  int
	}{
		{"A1", 1, 1},
		{"Z1", 1, 26},
		{"AA1", 1, 27},
		{"AB12", 12, 28},
		{"XFD1048576", 1048576, 16384},
		{"$C$4", 4, 3},
	}
	for _, tc := range tests {
		row, col, err := ParseCellAddress(tc.text)
		if err != nil {
			t.Errorf("ParseCellAddress(%q): %v", tc.text, err)
			continue
		}
		if row != tc.row || col != tc.col {
			t.Errorf("ParseCellAddress(%q) = %d,%d, want %d,%d", tc.text, row, col, tc.row, tc.col)
		}
		if back := cellName(row, col); back != strings.ReplaceAll(tc.text, "$", "") {
			t.Errorf("%d,%d renders as %q, want %q", row, col, back, tc.text)
		}
	}
}

func TestCellAddressesOutsideTheGridAreRefused(t *testing.T) {
	for _, text := range []string{"", "A", "1", "A0", "XFE1", "A1048577", "A-1", "1A"} {
		if _, _, err := ParseCellAddress(text); err == nil {
			t.Errorf("ParseCellAddress(%q) was accepted", text)
		}
	}
}

func TestRectanglesOverlapOnlyOnTheSameSheet(t *testing.T) {
	a := NewRef(0, 1, 1, 10, 10)
	sameSheet := NewRef(0, 10, 10, 20, 20)
	otherSheet := NewRef(1, 1, 1, 10, 10)
	apart := NewRef(0, 11, 11, 20, 20)
	unknown := NewRef(SheetUnknown, 1, 1, 10, 10)

	if !a.Overlaps(sameSheet) {
		t.Error("two rectangles sharing one corner cell do not overlap")
	}
	if a.Overlaps(otherSheet) {
		t.Error("rectangles on different sheets overlap")
	}
	if a.Overlaps(apart) {
		t.Error("rectangles that share no cell overlap")
	}
	if unknown.Overlaps(unknown) {
		t.Error("a rectangle on no sheet overlaps itself")
	}
	if !NewRef(0, 1, 3, MaxRow, 3).Contains(4, 3) {
		t.Error("a whole column does not contain a cell in it")
	}
	if NewRef(0, 1, 3, MaxRow, 3).Contains(4, 4) {
		t.Error("a whole column contains a cell in the next column")
	}
}

// A reference written the wrong way round covers the same cells as one written
// the right way round. Files carry both.
func TestARectangleWrittenBackwardsCoversTheSameCells(t *testing.T) {
	forwards := NewRef(0, 1, 1, 9, 2)
	backwards := NewRef(0, 9, 2, 1, 1)
	if forwards != backwards {
		t.Errorf("%+v and %+v are the same rectangle written two ways", forwards, backwards)
	}
}
