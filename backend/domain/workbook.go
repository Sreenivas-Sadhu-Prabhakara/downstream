package domain

import "sort"

// Sheet is one worksheet of a workbook.
type Sheet struct {
	// Index is the sheet's position in the workbook's own sheet order, which is
	// what every Ref.Sheet means.
	Index int
	// Name is the sheet's name as the tab shows it.
	Name string
	// Part is the path inside the file the sheet was read from, so a finding can
	// say where it came from.
	Part string
	// FormulaCells is how many formula cells were read out of it.
	FormulaCells int
}

// FormulaCell is one cell that carries a formula, with the cells it reads.
type FormulaCell struct {
	Sheet int
	Row   int
	Col   int
	// Text is the formula. For most cells it is what the file stores; for a
	// shared sibling it is worked out from the group's master, and Derived says
	// so.
	Text string
	// Derived is true when Text was not stored on this cell but shifted from the
	// master of a shared group.
	Derived bool
	// MasterRow and MasterCol are the cell the text was shifted from, when
	// Derived.
	MasterRow int
	MasterCol int
	// Construct is the corpus code that explains how this cell's formula was
	// read: an ordinary one, a shared group's master, or a shared sibling.
	Construct string
	// Precedents are the cells this formula reads, as rectangles.
	Precedents []Ref
	// Notes are the codes of followed constructs the formula used, so a report
	// can say the chain ran through a whole column or a workbook name.
	Notes []string
	// Incomplete is true when something in this formula was not followed. The
	// matching entries are in the graph's Declines, keyed to this cell.
	Incomplete bool
}

// Address renders the cell as A1.
func (c FormulaCell) Address() string { return cellName(c.Row, c.Col) }

// Terminal is something that reads cells without being a formula, so a chain of
// dependencies can end in it: a chart series, a pivot table's source, a print
// area, a workbook name, a validation rule, a conditional format, a table.
//
// Excel's own Trace Dependents draws an arrow from a cell to the formulas that
// read it and stops there. These are the places a chain actually finishes, and
// naming them is most of why this app exists.
type Terminal struct {
	// Code is the corpus code that explains what kind of end point it is.
	Code string
	// Name is what to call it: the chart's part, the table's name, the sheet a
	// print area belongs to.
	Name string
	// Part is the path inside the file it was read from.
	Part string
	// Evidence is the literal text it was read from, so a reader can find it.
	Evidence string
	// Ref is the range it covers.
	Ref Ref
}

// Decline is one construct this app would not follow, anchored where it was
// found.
//
// This is the list the report puts first. A closure that is quietly incomplete
// is worse than no closure at all, so every construct the reader declined is
// carried out by cell address rather than being counted as nothing found.
type Decline struct {
	// Code is the corpus code that explains it.
	Code string
	// Sheet is the sheet it sits on, or SheetUnknown when it is not on a sheet
	// at all — a part that could not be read, a link to another workbook.
	Sheet int
	// Row and Col are the cell, both zero when it is not a cell.
	Row int
	Col int
	// Part is the path inside the file it was found in.
	Part string
	// Evidence is the literal text it was read from.
	Evidence string
	// Detail says what was found in this particular place, when the evidence on
	// its own does not. The corpus row says what the construct is and what it
	// leaves open; this says what this one is.
	Detail string
}

// OnCell reports whether the decline is anchored to a particular cell.
func (d Decline) OnCell() bool { return d.Sheet >= 0 && d.Row > 0 && d.Col > 0 }

// Address renders the cell as A1, or the empty string when there is no cell.
func (d Decline) Address() string {
	if !d.OnCell() {
		return ""
	}
	return cellName(d.Row, d.Col)
}

// Graph is a workbook as this app reads it: the sheets, every formula cell with
// the rectangles it reads, the end points, and everything the reader would not
// follow.
//
// It holds no cell values and no formatting. What it is for is one question —
// what reads these cells — and everything in it is there to answer that
// question or to say where the answer stops.
type Graph struct {
	Sheets    []Sheet
	Cells     []FormulaCell
	Terminals []Terminal
	Declines  []Decline
	Names     []DefinedName
	// SizeBytes is the size of the file that was read.
	SizeBytes int
	// LimitBytes is the setting it was measured against.
	LimitBytes int
	// TooLarge is true when the file was over the limit and was not read at all.
	// The graph is then empty and says so, rather than reporting a workbook with
	// no formulas in it.
	TooLarge bool
	// CellsRead is how many formula cells were read, which is capped.
	CellsRead int
	// CellCap is the cap that was in force.
	CellCap int
	// CapReached is true when the cap stopped the reading before the end.
	CapReached bool
}

// SheetName returns a sheet's name by index, or a plain marker when the index
// names no sheet. It never returns an empty string: a finding that says nothing
// about where it is would be worse than one that says the sheet is unknown.
func (g Graph) SheetName(idx int) string {
	if idx < 0 || idx >= len(g.Sheets) {
		return "(no sheet)"
	}
	return g.Sheets[idx].Name
}

// SheetIndex finds a sheet by name, case-insensitively.
func (g Graph) SheetIndex(name string) (int, bool) {
	for _, s := range g.Sheets {
		if equalFold(s.Name, name) {
			return s.Index, true
		}
	}
	return 0, false
}

// FormulaCount is how many formula cells the graph holds.
func (g Graph) FormulaCount() int { return len(g.Cells) }

// sortGraph puts everything in one total order, so the same bytes always
// produce the same report and a saved trace can be compared against a fresh run.
func sortGraph(g *Graph) {
	sort.SliceStable(g.Cells, func(i, j int) bool {
		a, b := g.Cells[i], g.Cells[j]
		if a.Sheet != b.Sheet {
			return a.Sheet < b.Sheet
		}
		if a.Row != b.Row {
			return a.Row < b.Row
		}
		return a.Col < b.Col
	})
	sort.SliceStable(g.Terminals, func(i, j int) bool {
		a, b := g.Terminals[i], g.Terminals[j]
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		if a.Part != b.Part {
			return a.Part < b.Part
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.Evidence < b.Evidence
	})
	sort.SliceStable(g.Declines, func(i, j int) bool {
		a, b := g.Declines[i], g.Declines[j]
		if a.Sheet != b.Sheet {
			return a.Sheet < b.Sheet
		}
		if a.Row != b.Row {
			return a.Row < b.Row
		}
		if a.Col != b.Col {
			return a.Col < b.Col
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.Evidence < b.Evidence
	})
}

// equalFold compares two names the way a spreadsheet compares sheet names: the
// same letters in either case are the same sheet. It is spelled out here rather
// than taken from strings so that the comparison used for sheet names is the
// same one in one place.
func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
