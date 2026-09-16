package domain

import (
	"fmt"
	"strings"
	"testing"
)

// A model big enough to be a model.
//
// The shape here is the one that is expensive: every row carries a formula
// reading one cell, and another reading a rectangle that grows with the row
// number, so the wide references cannot be filed by column and have to be
// scanned. Getting this wrong is not a slow answer, it is no answer at all on a
// real workbook, so the cost is measured rather than assumed.
func TestALargeModelIsTracedInFullAndExactly(t *testing.T) {
	const rows = 4000

	var b strings.Builder
	for r := 1; r <= rows; r++ {
		fmt.Fprintf(&b,
			`<row r="%d"><c r="A%d"><v>1</v></c>`+
				`<c r="B%d"><f>A%d*2</f><v>2</v></c>`+
				`<c r="C%d"><f>SUM(B1:B%d)</f><v>2</v></c></row>`,
			r, r, r, r, r, r)
	}
	g := mustParse(t, buildWorkbook(t, minimalParts(b.String())), testSettings())
	if len(g.Cells) != rows*2 {
		t.Fatalf("read %d formula cells, want %d", len(g.Cells), rows*2)
	}

	corpus := seedCorpus(t)
	settings := testSettings()
	settings.MaxFindings = rows * 4
	sel, errs := ParseSelection("One!A1", g)
	if !errs.OK() {
		t.Fatalf("ParseSelection: %v", errs)
	}
	rep := TraceDownstream(g, sel, corpus, settings)

	// B1 reads A1. Every C from C1 down reads B1 through its rectangle. So the
	// answer is B1 plus all four thousand C cells, and nothing else: no other B
	// reads A1.
	want := 1 + rows
	if len(rep.Downstream) != want {
		t.Fatalf("the trace found %d cells, want %d", len(rep.Downstream), want)
	}
	if rep.Truncated {
		t.Error("the answer was cut short by the findings limit")
	}
	if !rep.Complete() {
		t.Errorf("a workbook with nothing awkward in it produced an incomplete answer: %d hidden", rep.HiddenCount())
	}
	depths := map[int]int{}
	for _, h := range rep.Downstream {
		depths[h.Depth]++
	}
	if depths[1] != 1 || depths[2] != rows {
		t.Errorf("the steps are %v, want one cell at step 1 and %d at step 2", depths, rows)
	}
}
