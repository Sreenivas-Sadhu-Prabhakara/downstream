package domain

import (
	"fmt"
	"sort"
	"strings"
)

// Selection is the set of cells somebody asked about: the cells they are about
// to change.
type Selection struct {
	// Text is what was typed, kept so a saved trace can say what was asked.
	Text string
	// Refs are the rectangles it resolved to.
	Refs []Ref
}

// MaxSelectionChars is the longest selection this app accepts, restated from
// the column CHECK so a rejection names the field.
const MaxSelectionChars = 400

// ParseSelection reads a selection written the way a spreadsheet writes one:
// one or more sheet-qualified ranges separated by commas.
//
// The sheet name is required, and that is deliberate. Defaulting an unqualified
// reference to the first sheet would answer a different question from the one
// that was asked, quietly, and quietly answering a different question is the
// failure this whole app is built against.
func ParseSelection(text string, g Graph) (Selection, FieldErrors) {
	errs := FieldErrors{}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		errs.Add("selection", "name the cells you are about to change, for example Sheet1!B2:B10")
		return Selection{}, errs
	}
	if len([]rune(trimmed)) > MaxSelectionChars {
		errs.Add("selection", fmt.Sprintf("the selection must be %d characters or fewer", MaxSelectionChars))
		return Selection{}, errs
	}

	sheets := make(map[string]int, len(g.Sheets))
	for _, s := range g.Sheets {
		sheets[strings.ToLower(s.Name)] = s.Index
	}

	out := Selection{Text: trimmed}
	for _, piece := range splitTopLevel(trimmed, ',') {
		piece = strings.TrimSpace(piece)
		if piece == "" {
			continue
		}
		ref, ok := parseQualifiedRef(piece, sheets)
		if !ok {
			errs.Add("selection", fmt.Sprintf(
				"%q does not name cells on a sheet of this workbook; write it as SheetName!A1 or SheetName!A1:B9", piece))
			return Selection{}, errs
		}
		out.Refs = append(out.Refs, ref)
	}
	if len(out.Refs) == 0 {
		errs.Add("selection", "name the cells you are about to change, for example Sheet1!B2:B10")
		return Selection{}, errs
	}
	return out, errs
}

// Hop is one formula cell that is downstream of the selection, with the step
// that put it there.
type Hop struct {
	Sheet int
	Row   int
	Col   int
	// Depth is how many steps from the selection it is: 1 reads the selection
	// itself, 2 reads something that reads the selection, and so on.
	Depth int
	// Formula is the formula the cell carries.
	Formula string
	// Derived is true when the formula was worked out from a shared group's
	// master rather than stored on this cell.
	Derived bool
	// MasterRow and MasterCol are the cell the formula was shifted from, when
	// Derived.
	MasterRow int
	MasterCol int
	// Construct is the corpus code that explains how the formula was read.
	Construct string
	// Notes are the codes of followed constructs the formula used.
	Notes []string
	// Via is the reference in this cell's formula that reaches back towards the
	// selection, and ViaRow and ViaCol are a cell inside it that was already in
	// the answer. Together they are the step, so a reader can check it.
	Via    Ref
	ViaRow int
	ViaCol int
	// Incomplete is true when something else in this cell's formula was not
	// followed, so the step into this cell is sound and the step out of it may
	// not be.
	Incomplete bool
}

// Address renders the cell as A1.
func (h Hop) Address() string { return cellName(h.Row, h.Col) }

// ViaAddress renders the cell that put this one in the answer as A1.
func (h Hop) ViaAddress() string { return cellName(h.ViaRow, h.ViaCol) }

// TerminalHit is an end point that sits on cells the trace reached.
type TerminalHit struct {
	Terminal
	// Depth is how far into the chain the cell it lands on was, with 0 meaning
	// it lands on the selection itself.
	Depth int
	// HitRow and HitCol are a cell of the answer the end point covers.
	HitRow int
	HitCol int
}

// HitAddress renders the cell of the answer the end point covers.
func (t TerminalHit) HitAddress() string { return cellName(t.HitRow, t.HitCol) }

// Unfollowed is one construct the reader declined, with whether it could be
// hiding part of the answer.
//
// The three cases are genuinely different and the difference is computable,
// which is why the report makes it rather than leaving a reader to work it out:
//
//   - Hidden: the cell carrying the construct is NOT in the answer. If the
//     reference this app would not follow points at the selection, then that
//     cell, and everything downstream of it, is missing from the answer
//     entirely.
//   - InSelection: the cell carrying the construct is one of the cells that
//     were named. It is in the answer because it was asked about, and what
//     reads it was found by scanning every formula against the selection
//     itself, so nothing this construct reads can hide a chain. What it leaves
//     open is what this cell reads, which is upstream and is not what was
//     asked.
//   - neither: the cell is in the answer already, through some other reference
//     of its own. The construct cannot have hidden this cell; it can still
//     leave open what the cell itself reads.
//
// InSelection implies not Hidden. They are separate fields rather than one
// enumeration because Hidden is the thing every caller branches on and the
// third case is a refinement of the wording, not of the verdict.
type Unfollowed struct {
	Decline
	Hidden      bool
	InSelection bool
}

// Report is one trace: what was asked, what was found, and where the reading
// stopped.
//
// Unfollowed comes first in this struct and first in every rendering of it. A
// closure that is quietly incomplete is worse than no closure, so the list of
// chains this app could not follow is a first output and not a footnote.
type Report struct {
	// WorkbookName is what the caller called the file. It is a label, not a
	// path this app opens: this package does no file input.
	WorkbookName string
	// Selection is what was asked about.
	Selection Selection

	// Unfollowed is every construct the reader declined, anywhere in the
	// workbook, ranked so that the ones that could be hiding part of the answer
	// come first.
	Unfollowed []Unfollowed
	// Downstream is every formula cell that reads the selection, directly or
	// through other formulas.
	Downstream []Hop
	// Terminals are the end points that sit on cells the trace reached.
	Terminals []TerminalHit

	// SheetCount and FormulaCount describe what was read.
	SheetCount   int
	FormulaCount int
	// ConstructsConsidered is how many corpus rows were in use.
	ConstructsConsidered int
	// DepthReached is the deepest step taken.
	DepthReached int
	// DepthCapped is true when the chain was still growing when the depth limit
	// stopped it, so the answer is shorter than the truth.
	DepthCapped bool
	// DepthCap is the limit that was in force.
	DepthCap int
	// Truncated is true when the findings list was cut at the findings limit.
	Truncated   bool
	TruncatedAt int
	// TooLarge is true when the workbook was over the size limit and was not
	// read at all. The report is then empty and says so, rather than reporting a
	// workbook with nothing downstream.
	TooLarge   bool
	SizeBytes  int
	LimitBytes int
	// CellsCapped is true when the reader stopped before the end of the
	// workbook's formulas.
	CellsCapped bool
}

// Complete reports whether the answer has nothing missing from it that this app
// knows about: nothing was declined that could be hiding a chain, no cap was
// reached, and the whole workbook was read.
//
// It is the one thing a script downstream of this wants to branch on, and it is
// deliberately strict: an answer with a single hidden decline in it is not
// complete, however small.
func (r Report) Complete() bool {
	if r.TooLarge || r.DepthCapped || r.Truncated || r.CellsCapped {
		return false
	}
	for _, u := range r.Unfollowed {
		if u.Hidden {
			return false
		}
	}
	return true
}

// HiddenCount is how many declined constructs could be hiding part of the
// answer.
func (r Report) HiddenCount() int {
	n := 0
	for _, u := range r.Unfollowed {
		if u.Hidden {
			n++
		}
	}
	return n
}

// cellKey identifies one cell of one sheet.
type cellKey struct {
	sheet int
	row   int
	col   int
}

// narrowWidth is the widest a precedent rectangle can be and still be filed
// under each of its columns. Anything wider — a whole-column reference, a band
// across a year of months — goes in the list that is scanned, of which there are
// few.
const narrowWidth = 64

// precedentIndex answers one question quickly: which formulas read this cell.
//
// Without it the trace is a scan over every formula in the workbook for every
// cell it has found, which on a large model is the difference between an answer
// and a hang. Rectangles narrow enough to file are filed under each of their
// columns; the rest are kept per sheet and scanned, and there are hardly ever
// many of them.
type precedentIndex struct {
	narrow map[int]map[int][]int
	wide   map[int][]int
	refs   []Ref
	owners []int
}

func buildPrecedentIndex(cells []FormulaCell) precedentIndex {
	idx := precedentIndex{
		narrow: map[int]map[int][]int{},
		wide:   map[int][]int{},
	}
	for ci := range cells {
		for _, p := range cells[ci].Precedents {
			if !p.Valid() {
				continue
			}
			id := len(idx.refs)
			idx.refs = append(idx.refs, p)
			idx.owners = append(idx.owners, ci)
			if p.Width() <= narrowWidth {
				bySheet, ok := idx.narrow[p.Sheet]
				if !ok {
					bySheet = map[int][]int{}
					idx.narrow[p.Sheet] = bySheet
				}
				for c := p.C1; c <= p.C2; c++ {
					bySheet[c] = append(bySheet[c], id)
				}
				continue
			}
			idx.wide[p.Sheet] = append(idx.wide[p.Sheet], id)
		}
	}
	return idx
}

// readersOfCell calls fn with the index of every formula cell whose precedent
// covers one cell, and with the precedent that did.
func (idx precedentIndex) readersOfCell(k cellKey, fn func(cell int, via Ref)) {
	if bySheet, ok := idx.narrow[k.sheet]; ok {
		for _, id := range bySheet[k.col] {
			if idx.refs[id].Contains(k.row, k.col) {
				fn(idx.owners[id], idx.refs[id])
			}
		}
	}
	for _, id := range idx.wide[k.sheet] {
		if idx.refs[id].Contains(k.row, k.col) {
			fn(idx.owners[id], idx.refs[id])
		}
	}
}

// readersOfRect calls fn for every formula cell whose precedent overlaps a
// rectangle. It is the first wave only, where the rectangle is what was
// selected and can be any size, so it is a plain scan.
func (idx precedentIndex) readersOfRect(rect Ref, fn func(cell int, via Ref)) {
	for id, ref := range idx.refs {
		if ref.Overlaps(rect) {
			fn(idx.owners[id], ref)
		}
	}
}

// TraceDownstream walks forward from a selection and reports everything downstream of it.
//
// The three outputs are produced together and are all of one piece: the chain,
// the end points the chain finishes in, and the constructs the reader would not
// follow. None of them is derived from the others afterwards, and none of them
// is optional.
func TraceDownstream(g Graph, sel Selection, corpus ConstructSet, settings TraceSettings) Report {
	rep := Report{
		Selection:            sel,
		SheetCount:           len(g.Sheets),
		FormulaCount:         len(g.Cells),
		ConstructsConsidered: corpus.ActiveCount(),
		DepthCap:             settings.MaxDepth,
		TooLarge:             g.TooLarge,
		SizeBytes:            g.SizeBytes,
		LimitBytes:           g.LimitBytes,
		CellsCapped:          g.CapReached,
	}
	if settings.MaxDepth <= 0 {
		rep.DepthCap = DefaultMaxDepth
	}
	maxFindings := settings.MaxFindings
	if maxFindings <= 0 {
		maxFindings = DefaultMaxFindings
	}
	rep.TruncatedAt = maxFindings

	if g.TooLarge {
		// Nothing was read, so nothing is in the answer — not even the cells
		// that were named, because no formula of theirs was ever looked at.
		// An empty selection is passed rather than sel so that every decline
		// ranks as one that could be hiding something, which is the truth here.
		rep.Unfollowed = rankUnfollowed(g.Declines, Selection{}, nil, corpus)
		return rep
	}

	idx := buildPrecedentIndex(g.Cells)
	used := make([]bool, len(g.Cells))
	inAnswer := map[cellKey]int{}

	// A cell of the selection that carries a formula is not downstream of
	// itself: it is what was asked about. Marking it used keeps it out of the
	// chain while leaving it in the answer, which is what an end point sitting
	// on the selection has to land on.
	for ci := range g.Cells {
		c := g.Cells[ci]
		for _, s := range sel.Refs {
			if s.Sheet == c.Sheet && s.Contains(c.Row, c.Col) {
				used[ci] = true
				break
			}
		}
	}

	frontier := make([]cellKey, 0, 64)
	addHop := func(ci int, via Ref, depth int, viaRow, viaCol int) {
		c := g.Cells[ci]
		rep.Downstream = append(rep.Downstream, Hop{
			Sheet: c.Sheet, Row: c.Row, Col: c.Col, Depth: depth,
			Formula: c.Text, Derived: c.Derived,
			MasterRow: c.MasterRow, MasterCol: c.MasterCol,
			Construct: c.Construct, Notes: c.Notes,
			Via: via, ViaRow: viaRow, ViaCol: viaCol,
			Incomplete: c.Incomplete,
		})
		key := cellKey{c.Sheet, c.Row, c.Col}
		inAnswer[key] = depth
		frontier = append(frontier, key)
	}

	// Wave one: every formula whose reference overlaps something selected.
	for _, s := range sel.Refs {
		if !s.Valid() {
			continue
		}
		idx.readersOfRect(s, func(ci int, via Ref) {
			if used[ci] {
				return
			}
			used[ci] = true
			row, col := overlapCorner(via, s)
			addHop(ci, via, 1, row, col)
		})
	}
	if len(rep.Downstream) > 0 {
		rep.DepthReached = 1
	}

	depth := 2
	for len(frontier) > 0 && depth <= rep.DepthCap {
		next := frontier
		frontier = make([]cellKey, 0, len(next))
		for _, k := range next {
			idx.readersOfCell(k, func(ci int, via Ref) {
				if used[ci] {
					return
				}
				used[ci] = true
				addHop(ci, via, depth, k.row, k.col)
			})
		}
		if len(frontier) > 0 {
			rep.DepthReached = depth
		}
		depth++
	}
	// The limit was reached. That is only worth reporting if the chain was
	// still growing when it stopped: a trace that ran out of steps at exactly
	// the point it ran out of cells is complete, and calling it capped would be
	// a warning about nothing.
	for _, k := range frontier {
		idx.readersOfCell(k, func(ci int, via Ref) {
			if used[ci] {
				return
			}
			used[ci] = true
			rep.DepthCapped = true
			c := g.Cells[ci]
			g.Declines = append(g.Declines, Decline{
				Code: ConstructDepthCap, Sheet: c.Sheet, Row: c.Row, Col: c.Col,
				Part:     sheetPartOf(g, c.Sheet),
				Evidence: c.Text,
				Detail: fmt.Sprintf("it reads %s, which is already %d steps from the selection, and the trace stops at %d",
					cellName(k.row, k.col), rep.DepthCap, rep.DepthCap),
			})
		})
	}

	sort.SliceStable(rep.Downstream, func(i, j int) bool {
		a, b := rep.Downstream[i], rep.Downstream[j]
		if a.Depth != b.Depth {
			return a.Depth < b.Depth
		}
		if a.Sheet != b.Sheet {
			return a.Sheet < b.Sheet
		}
		if a.Row != b.Row {
			return a.Row < b.Row
		}
		return a.Col < b.Col
	})
	if len(rep.Downstream) > maxFindings {
		rep.Downstream = rep.Downstream[:maxFindings]
		rep.Truncated = true
	}

	rep.Terminals = terminalsOn(g, sel, inAnswer, corpus)
	rep.Unfollowed = rankUnfollowed(g.Declines, sel, inAnswer, corpus)
	return rep
}

// sheetPartOf is the part a sheet was read from, or the workbook part when the
// index names no sheet.
func sheetPartOf(g Graph, sheet int) string {
	if sheet >= 0 && sheet < len(g.Sheets) {
		return g.Sheets[sheet].Part
	}
	return partWorkbook
}

// overlapCorner is the top-left cell two overlapping rectangles share. It is
// what a step names when the reference that reached back into the answer is a
// range rather than a cell.
func overlapCorner(a, b Ref) (int, int) {
	row := a.R1
	if b.R1 > row {
		row = b.R1
	}
	col := a.C1
	if b.C1 > col {
		col = b.C1
	}
	return row, col
}

// terminalsOn finds the end points that sit on the answer: on the selection
// itself, or on any cell the chain reached.
func terminalsOn(g Graph, sel Selection, inAnswer map[cellKey]int, corpus ConstructSet) []TerminalHit {
	var out []TerminalHit
	for _, t := range g.Terminals {
		if !t.Ref.Valid() {
			continue
		}
		if _, ok := corpus.Lookup(t.Code); !ok {
			continue
		}
		hit := false
		depth := 0
		var row, col int
		for _, s := range sel.Refs {
			if t.Ref.Overlaps(s) {
				row, col = overlapCorner(t.Ref, s)
				hit, depth = true, 0
				break
			}
		}
		if !hit {
			best := -1
			for k, d := range inAnswer {
				if k.sheet != t.Ref.Sheet || !t.Ref.Contains(k.row, k.col) {
					continue
				}
				if best < 0 || d < best || (d == best && (k.row < row || (k.row == row && k.col < col))) {
					best, row, col = d, k.row, k.col
				}
			}
			if best < 0 {
				continue
			}
			hit, depth = true, best
		}
		if hit {
			out = append(out, TerminalHit{Terminal: t, Depth: depth, HitRow: row, HitCol: col})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.Ref.Sheet != b.Ref.Sheet {
			return a.Ref.Sheet < b.Ref.Sheet
		}
		if a.Ref.R1 != b.Ref.R1 {
			return a.Ref.R1 < b.Ref.R1
		}
		return a.Ref.C1 < b.Ref.C1
	})
	return out
}

// declineOnSelection reports whether a decline sits on a cell that was named.
//
// It is checked against the selection's rectangles rather than against the
// cells that were indexed, exactly as terminalsOn checks its end points, so a
// decline on a named cell is recognised whatever the reader made of that cell.
func declineOnSelection(d Decline, sel Selection) bool {
	if !d.OnCell() {
		return false
	}
	for _, s := range sel.Refs {
		if s.Sheet == d.Sheet && s.Contains(d.Row, d.Col) {
			return true
		}
	}
	return false
}

// rankUnfollowed turns the reader's declines into the report's first output,
// with the ones that could be hiding part of the answer first.
//
// A decline on a cell of the selection is never hiding anything. Whether a cell
// is downstream of the selection is decided by what reads it, and wave one
// finds the readers of a named cell by scanning every formula's references
// against the selection's rectangles — it never consults the named cell's own
// formula. So a construct this app will not follow, sitting on a cell that was
// named, cannot remove anything from the answer. It can only leave open what
// that cell itself reads, which is upstream of the question.
//
// A decline whose corpus row has been switched off produces nothing, exactly as
// a followed construct's does. That is what makes the corpus load-bearing: a
// reader who has decided that the workbooks they audit never use OFFSET in a way
// that matters switches the row off and stops seeing it, and the report says how
// many rows were in use when it was made.
func rankUnfollowed(declines []Decline, sel Selection, inAnswer map[cellKey]int, corpus ConstructSet) []Unfollowed {
	out := make([]Unfollowed, 0, len(declines))
	for _, d := range declines {
		if _, ok := corpus.Lookup(d.Code); !ok {
			continue
		}
		hidden := true
		inSelection := declineOnSelection(d, sel)
		if inSelection {
			hidden = false
		} else if d.OnCell() && inAnswer != nil {
			if _, inside := inAnswer[cellKey{d.Sheet, d.Row, d.Col}]; inside {
				hidden = false
			}
		}
		out = append(out, Unfollowed{Decline: d, Hidden: hidden, InSelection: inSelection})
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Hidden != b.Hidden {
			return a.Hidden
		}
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
	return out
}
