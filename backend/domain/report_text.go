package domain

import (
	"fmt"
	"strings"
)

// TextOptions controls how much of a report the command line prints.
type TextOptions struct {
	// Verbose prints the evidence, the corpus row's wording, what the finding
	// leaves open and what can be done about it under every finding, on lines of
	// their own. Without it every finding is exactly one line, evidence and all,
	// which is the shape an editor or a script already understands.
	//
	// TestBriefOutputIsExactlyOneLinePerFinding holds the second form to that
	// promise, because it is a promise the landing page makes.
	Verbose bool
}

// TextReport is a report with the corpus wording already attached to every row,
// which is what the command line prints and what an interface renders.
//
// It exists because the report carries codes and the corpus carries words.
// Joining the two in one place is what stops the command line and the browser
// interface drifting apart about what a finding says.
type TextReport struct {
	WorkbookName string
	Selection    Selection
	// Unfollowed is first here and first on screen. A chain that is quietly
	// incomplete is worse than no chain, so the list of what could not be
	// followed is a first output and not a footnote.
	Unfollowed []TraceFinding
	Downstream []TraceFinding
	Terminals  []TraceFinding

	SheetCount   int
	FormulaCount int
	DepthReached int
	DepthCap     int
	DepthCapped  bool
	CellsCapped  bool
	Truncated    bool
	TruncatedAt  int
	TooLarge     bool
	SizeBytes    int
	LimitBytes   int
	HiddenCount  int
	Complete     bool
}

// NewTextReport joins a report to the corpus.
func NewTextReport(rep Report, g Graph, corpus ConstructSet) TextReport {
	out := TextReport{
		WorkbookName: rep.WorkbookName,
		Selection:    rep.Selection,
		SheetCount:   rep.SheetCount,
		FormulaCount: rep.FormulaCount,
		DepthReached: rep.DepthReached,
		DepthCap:     rep.DepthCap,
		DepthCapped:  rep.DepthCapped,
		CellsCapped:  rep.CellsCapped,
		Truncated:    rep.Truncated,
		TruncatedAt:  rep.TruncatedAt,
		TooLarge:     rep.TooLarge,
		SizeBytes:    rep.SizeBytes,
		LimitBytes:   rep.LimitBytes,
		HiddenCount:  rep.HiddenCount(),
		Complete:     rep.Complete(),
	}
	for _, f := range FlattenReport(rep, g, corpus) {
		switch f.Kind {
		case KindUnfollowed:
			out.Unfollowed = append(out.Unfollowed, f)
		case KindDownstream:
			out.Downstream = append(out.Downstream, f)
		case KindTerminal:
			out.Terminals = append(out.Terminals, f)
		}
	}
	return out
}

// Text renders the report for a terminal.
//
// The order is fixed and is the point: what could not be followed comes first,
// before the chain and before the end points. A reader who stops after the first
// screen has read the part that decides whether the rest can be trusted.
func (r TextReport) Text(opt TextOptions) string {
	var b strings.Builder
	name := r.WorkbookName
	if name == "" {
		name = "(workbook)"
	}

	if r.TooLarge {
		fmt.Fprintf(&b, "%s: not read. It is %d bytes and the limit is %d, so nothing in it was traced.\n",
			name, r.SizeBytes, r.LimitBytes)
		return b.String()
	}

	fmt.Fprintf(&b, "%s: what is downstream of %s\n", name, r.Selection.Text)

	b.WriteString("\n--- chains this trace could not follow ---\n")
	if len(r.Unfollowed) == 0 {
		b.WriteString("  nothing: every construct in this workbook was read\n")
	}
	for _, f := range r.Unfollowed {
		mark := "covered"
		if f.Hidden {
			mark = "HIDING?"
		}
		fmt.Fprintf(&b, "%s:%s: %-7s %-22s %s%s\n", name, f.Location(), mark, f.ConstructCode,
			detailFor(opt, f.Detail), inlineEvidence(opt, f.Evidence))
		if opt.Verbose {
			writeEvidence(&b, f.Evidence)
			writeVerbose(&b, f)
		}
	}

	fmt.Fprintf(&b, "\n--- formulas downstream of the selection (%d) ---\n", len(r.Downstream))
	if len(r.Downstream) == 0 {
		b.WriteString("  nothing: no formula in this workbook reads those cells\n")
	}
	for _, f := range r.Downstream {
		fmt.Fprintf(&b, "%s:%s: step %-2d %-22s %s%s\n", name, f.Location(), f.Depth, f.ConstructCode,
			detailFor(opt, f.Detail), inlineEvidence(opt, "="+f.Evidence))
		if opt.Verbose {
			writeEvidence(&b, "="+f.Evidence)
			writeVerbose(&b, f)
		}
	}
	if r.Truncated {
		fmt.Fprintf(&b, "  the list stops at %d findings, so it is not the whole list\n", r.TruncatedAt)
	}

	fmt.Fprintf(&b, "\n--- what sits at the end of the chain (%d) ---\n", len(r.Terminals))
	if len(r.Terminals) == 0 {
		b.WriteString("  nothing: no chart, pivot source, print area, workbook name, validation\n" +
			"  rule, conditional format or table covers a cell this trace reached\n")
	}
	for _, f := range r.Terminals {
		fmt.Fprintf(&b, "%s:%s: end     %-22s %s%s\n", name, f.Location(), f.ConstructCode,
			detailFor(opt, f.Detail), inlineEvidence(opt, f.Evidence))
		if opt.Verbose {
			writeEvidence(&b, f.Evidence)
			writeVerbose(&b, f)
		}
	}

	fmt.Fprintf(&b, "\n%s: %d downstream over %d sheet(s) and %d formula(s); %d end point(s); %d not followed\n",
		name, len(r.Downstream), r.SheetCount, r.FormulaCount, len(r.Terminals), len(r.Unfollowed))
	if r.Complete {
		b.WriteString("  the answer is complete: nothing was left unread and no chain was cut\n")
		return b.String()
	}
	fmt.Fprintf(&b, "  the answer is INCOMPLETE: %d construct(s) not followed could be hiding a chain\n",
		r.HiddenCount)
	if r.DepthCapped {
		fmt.Fprintf(&b, "  the chain was still growing at step %d, which is where the trace stops\n", r.DepthCap)
	}
	if r.CellsCapped {
		b.WriteString("  the reader stopped before the end of the workbook's formulas\n")
	}
	return b.String()
}

// detailFor keeps a finding to one line when the verbose form is off. Nothing
// this app writes into a detail carries a newline, but a detail that came back
// out of a saved trace is data, and one line per finding is a promise.
func detailFor(opt TextOptions, detail string) string {
	if opt.Verbose {
		return detail
	}
	return flatten(detail)
}

// inlineEvidence puts the evidence on the finding's own line in the brief form,
// where it would otherwise be lost: the evidence is the part a reader checks
// against their own file, so it is folded in rather than dropped.
func inlineEvidence(opt TextOptions, evidence string) string {
	if opt.Verbose {
		return ""
	}
	text := oneLine(evidence)
	if text == "" || text == "=" {
		return ""
	}
	return "  | " + text
}

func writeEvidence(b *strings.Builder, evidence string) {
	text := oneLine(evidence)
	if text == "" || text == "=" {
		return
	}
	fmt.Fprintf(b, "        | %s\n", text)
}

func writeVerbose(b *strings.Builder, f TraceFinding) {
	if f.ConstructTitle != "" {
		fmt.Fprintf(b, "        construct:   %s\n", f.ConstructTitle)
	}
	fmt.Fprintf(b, "        costs:       %s\n", f.Tier.Label())
	if f.LeavesOpen != "" {
		fmt.Fprintf(b, "        leaves open: %s\n", f.LeavesOpen)
	}
	if f.Guidance != "" {
		fmt.Fprintf(b, "        by hand:     %s\n", f.Guidance)
	}
}

// flatten puts a string on one line, whatever whitespace it arrived with.
func flatten(s string) string { return strings.Join(strings.Fields(s), " ") }

// oneLine flattens a formula onto one line so a finding is one grep away, and
// caps it so a thousand-character formula does not take the screen.
func oneLine(s string) string {
	s = flatten(s)
	const limit = 160
	if len([]rune(s)) <= limit {
		return s
	}
	return string([]rune(s)[:limit]) + "…"
}
