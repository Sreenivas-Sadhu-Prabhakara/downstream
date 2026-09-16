package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// SampleReferencePrefix marks a saved trace as made up.
//
// db/seed/demo.sql gives every trace it inserts this prefix, and the interface
// shows a SAMPLE marker on any trace whose reference carries it. That only means
// anything while both directions hold: a made-up trace must always carry it, and
// a real one must never be able to. TraceInput.Validate enforces the second
// half, so nobody can save a trace of their own workbook that the interface
// would then label as fiction. The first half is checked against the live demo
// seed by scripts/verify.sh.
//
// The Flutter side declares the same string in app/lib/domain/models.dart, and
// the gate fails if the two disagree.
const SampleReferencePrefix = "DEMO-"

// FindingKind says which of the report's three outputs a saved row came from.
type FindingKind string

const (
	// KindUnfollowed is a construct the reader would not follow. It is first,
	// in the type and in every rendering, because a chain that is quietly
	// incomplete is worse than no chain.
	KindUnfollowed FindingKind = "unfollowed"
	// KindDownstream is a formula cell that reads the selection.
	KindDownstream FindingKind = "downstream"
	// KindTerminal is an end point sitting on cells the trace reached.
	KindTerminal FindingKind = "terminal"
)

// Known reports whether k is one of the three.
func (k FindingKind) Known() bool {
	return k == KindUnfollowed || k == KindDownstream || k == KindTerminal
}

// TraceFinding is one row of a report, in the shape a saved trace keeps.
//
// The corpus row's wording, tier, what it leaves open and its guidance are
// copied in rather than joined at read time, so a saved trace keeps the words it
// was produced under. Editing a corpus row changes what the NEXT trace says,
// never what an old one said. ConstructCode still points at the corpus, because
// a saved trace has to be able to say which row it is and follow that row if it
// is renamed.
type TraceFinding struct {
	// FindingNo is the row's 1-based position in the report, in report order.
	FindingNo int
	Kind      FindingKind
	// ConstructCode is the corpus row this finding is explained by.
	ConstructCode string
	// SheetName is the sheet it is on, or the empty string when it is not on a
	// sheet at all.
	SheetName string
	// CellRef is the cell or the range, as a spreadsheet writes it.
	CellRef string
	// Depth is how many steps from the selection it is; 0 for a row that is not
	// part of the chain.
	Depth int
	// Hidden is true for an unfollowed construct that could be hiding part of
	// the answer: the cell carrying it is not in the answer, so if the reference
	// this app would not follow points at the selection, that cell and
	// everything downstream of it is missing.
	Hidden bool
	// Detail says what was found in this place, in this workbook.
	Detail string
	// Evidence is the literal text from the file the finding was read from.
	Evidence string
	// Part is the path inside the file it was read from.
	Part string

	// Copied from the corpus row at trace time.
	Tier           Tier
	ConstructTitle string
	LeavesOpen     string
	Guidance       string
}

// Location renders where the finding is, in one string.
func (f TraceFinding) Location() string {
	switch {
	case f.SheetName != "" && f.CellRef != "":
		return f.SheetName + "!" + f.CellRef
	case f.SheetName != "":
		return f.SheetName
	case f.Part != "":
		return f.Part
	default:
		return "(nowhere in particular)"
	}
}

// FlattenReport turns a report into the rows a saved trace keeps, in report
// order: what could not be followed, then the chain, then the end points.
//
// The corpus row is looked up once here and copied in. A finding whose row is
// missing from the corpus is dropped rather than shipped with empty wording: a
// finding nothing can explain is a finding nobody can act on.
func FlattenReport(rep Report, g Graph, corpus ConstructSet) []TraceFinding {
	out := make([]TraceFinding, 0,
		len(rep.Unfollowed)+len(rep.Downstream)+len(rep.Terminals))

	for _, u := range rep.Unfollowed {
		row, ok := corpus.Lookup(u.Code)
		if !ok {
			continue
		}
		detail := u.Detail
		if detail == "" {
			detail = defaultDeclineDetail(u)
		}
		out = append(out, TraceFinding{
			Kind: KindUnfollowed, ConstructCode: u.Code,
			SheetName: sheetLabel(g, u.Sheet), CellRef: u.Address(),
			Hidden: u.Hidden, Detail: detail, Evidence: u.Evidence, Part: u.Part,
			Tier: row.Tier, ConstructTitle: row.Title,
			LeavesOpen: row.LeavesOpen, Guidance: row.Guidance,
		})
	}

	for _, h := range rep.Downstream {
		row, ok := corpus.Lookup(h.Construct)
		if !ok {
			// A followed construct's row cannot be switched off — the API
			// refuses it — so this is a corpus that has lost a row, not a
			// preference. The cell is still in the answer; it is reported with
			// the plain wording rather than dropped, because a cell that reads
			// the selection reads it whatever the corpus says.
			row = Construct{Code: h.Construct, Title: h.Construct, Tier: TierPlain}
		}
		out = append(out, TraceFinding{
			Kind: KindDownstream, ConstructCode: h.Construct,
			SheetName: sheetLabel(g, h.Sheet), CellRef: h.Address(),
			Depth: h.Depth, Detail: hopDetail(g, h), Evidence: h.Formula,
			Part: sheetPartOf(g, h.Sheet),
			Tier: row.Tier, ConstructTitle: row.Title,
			LeavesOpen: row.LeavesOpen, Guidance: row.Guidance,
		})
	}

	for _, t := range rep.Terminals {
		row, ok := corpus.Lookup(t.Code)
		if !ok {
			continue
		}
		out = append(out, TraceFinding{
			Kind: KindTerminal, ConstructCode: t.Code,
			SheetName: sheetLabel(g, t.Ref.Sheet), CellRef: t.Ref.String(),
			Depth: t.Depth,
			Detail: fmt.Sprintf("%s covers %s, which is in the answer",
				t.Name, t.HitAddress()),
			Evidence: t.Evidence, Part: t.Part,
			Tier: row.Tier, ConstructTitle: row.Title,
			LeavesOpen: row.LeavesOpen, Guidance: row.Guidance,
		})
	}

	for i := range out {
		out[i].FindingNo = i + 1
	}
	return out
}

func sheetLabel(g Graph, idx int) string {
	if idx < 0 || idx >= len(g.Sheets) {
		return ""
	}
	return g.Sheets[idx].Name
}

// defaultDeclineDetail says what this particular decline means for this
// particular answer.
//
// It deliberately does not repeat the construct's title, which is printed beside
// it anyway. What a reader needs here is the one thing only the trace knows:
// whether this decline could be hiding part of the answer, or whether the cell
// carrying it is in the answer already — either because it was one of the cells
// named, or through some reference of its own that was followed.
func defaultDeclineDetail(u Unfollowed) string {
	switch {
	case !u.OnCell():
		return "found in " + u.Part + ", which is not a cell of any sheet"
	case u.InSelection:
		return "this cell is one of the cells you named, so it is in the answer " +
			"whatever this construct reads, and what reads it was found from the " +
			"selection itself; this construct leaves open only what this cell reads"
	case u.Hidden:
		return "this cell is not in the answer, so if what this construct reads " +
			"points at your selection, this cell and everything downstream of it is missing"
	default:
		return "this cell is in the answer already, through a reference that was " +
			"followed, so this construct cannot be hiding it"
	}
}

func hopDetail(g Graph, h Hop) string {
	var b strings.Builder
	b.WriteString("reads ")
	b.WriteString(sheetLabel(g, h.Via.Sheet))
	b.WriteString("!")
	b.WriteString(h.Via.String())
	b.WriteString(", which covers ")
	b.WriteString(h.ViaAddress())
	if h.Derived {
		b.WriteString("; the formula shown is derived from the shared group's master at ")
		b.WriteString(cellName(h.MasterRow, h.MasterCol))
	}
	if h.Incomplete {
		b.WriteString("; something else in this formula was not followed")
	}
	return b.String()
}

// Input limits. They restate the column CHECKs, so a rejection names the field
// instead of arriving as a driver error.
const (
	MaxReferenceChars    = 40
	MaxTitleChars        = 120
	MaxWorkbookNameChars = 200
)

// TraceInput is a trace somebody asked to save: which workbook, under what
// reference, traced on what date, from what selection.
type TraceInput struct {
	Reference     string
	Title         string
	WorkbookName  string
	TracedOn      Date
	SelectionText string
	Workbook      []byte
}

// Validate checks a save request against the same rules the column constraints
// enforce, plus the cross-field rules no column constraint can express.
func (in TraceInput) Validate() FieldErrors {
	errs := FieldErrors{}

	ref := strings.TrimSpace(in.Reference)
	switch {
	case ref == "":
		errs.Add("reference", "a reference is needed so the trace can be found again")
	case utf8.RuneCountInString(ref) > MaxReferenceChars:
		errs.Add("reference", fmt.Sprintf("the reference must be %d characters or fewer", MaxReferenceChars))
	case strings.HasPrefix(strings.ToUpper(ref), SampleReferencePrefix):
		// The interface labels a trace whose reference starts with the marker
		// as sample data. A real trace must not be able to wear that label, or
		// the marker stops meaning anything in either direction.
		errs.Add("reference", "a reference starting with "+SampleReferencePrefix+
			" is reserved for the sample traces, which are made up")
	}

	if n := utf8.RuneCountInString(strings.TrimSpace(in.Title)); n < 1 || n > MaxTitleChars {
		errs.Add("title", fmt.Sprintf("the title must be between 1 and %d characters", MaxTitleChars))
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(in.WorkbookName)); n < 1 || n > MaxWorkbookNameChars {
		errs.Add("workbookName", fmt.Sprintf("the workbook's name must be between 1 and %d characters", MaxWorkbookNameChars))
	}
	if in.TracedOn.IsZero() {
		errs.Add("tracedOn", "the date the workbook was traced is needed")
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(in.SelectionText)); n < 1 || n > MaxSelectionChars {
		errs.Add("selection", fmt.Sprintf("the selection must be between 1 and %d characters", MaxSelectionChars))
	}
	switch {
	case len(in.Workbook) == 0:
		errs.Add("workbook", "there is no workbook to trace")
	case len(in.Workbook) > MaxWorkbookBytes:
		errs.Add("workbook", fmt.Sprintf(
			"this app does not save a workbook larger than %d bytes", MaxWorkbookBytes))
	}
	return errs
}

// Trace is a saved trace: what was asked, the workbook it was asked of, and the
// findings that came back.
type Trace struct {
	ID            int64
	Reference     string
	Title         string
	WorkbookName  string
	TracedOn      Date
	SelectionText string
	// Workbook is the bytes the trace was made from, kept so the trace can be
	// re-derived. A list of traces leaves it empty; only reading one trace fills
	// it in.
	Workbook        []byte
	SheetCount      int
	FormulaCount    int
	DownstreamCount int
	UnfollowedCount int
	TerminalCount   int
	HiddenCount     int
	Complete        bool
	Provenance      Source
	Findings        []TraceFinding
}

// IsSample reports whether this trace is one of the made-up ones.
func (t Trace) IsSample() bool {
	return strings.HasPrefix(strings.ToUpper(t.Reference), SampleReferencePrefix)
}

// CountsFrom fills the summary counts from a report, so the stored numbers and
// the stored rows can never disagree about what was found.
func (t *Trace) CountsFrom(rep Report) {
	t.SheetCount = rep.SheetCount
	t.FormulaCount = rep.FormulaCount
	t.DownstreamCount = len(rep.Downstream)
	t.UnfollowedCount = len(rep.Unfollowed)
	t.TerminalCount = len(rep.Terminals)
	t.HiddenCount = rep.HiddenCount()
	t.Complete = rep.Complete()
}
