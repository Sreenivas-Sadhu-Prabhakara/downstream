package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Source records where a row's current values came from. It is the whole of the
// reference-seed merge rule: the seed updates rows that are still 'seed' and
// never touches rows that are 'user', and any write through the app flips a row
// to 'user' permanently.
type Source string

const (
	// SourceSeed marks a row whose values are still the shipped ones. The
	// reference seed may update it.
	SourceSeed Source = "seed"
	// SourceUser marks a row somebody has written to. The reference seed must
	// never touch it again.
	SourceUser Source = "user"
)

// Valid reports whether s is one of the two permitted values.
func (s Source) Valid() bool { return s == SourceSeed || s == SourceUser }

// IsDefault reports whether the row still carries the shipped values. Every
// screen that shows a construct has to show this, so a reader can tell the
// wording they wrote from the wording that arrived in the box.
func (s Source) IsDefault() bool { return s == SourceSeed }

// Disposition is what this app does with a construct when it meets one.
//
// It is not editable through the app, and that is deliberate. A disposition is
// a fact about what the reader in backend/domain can actually do, not a
// preference: letting somebody turn "declined" into "followed" would make the
// report claim a chain was followed that no code follows. The wording, the tier
// and what a finding says it leaves open are all editable; this is not.
type Disposition string

const (
	// DispositionFollowed means the chain runs through the construct and the
	// trace carries on past it.
	DispositionFollowed Disposition = "followed"
	// DispositionDeclined means the chain stops at the construct, and the
	// report names the cell it stopped at.
	DispositionDeclined Disposition = "declined"
	// DispositionTerminal means the construct reads cells without being a
	// formula, so a chain can end in it.
	DispositionTerminal Disposition = "terminal"
)

// Known reports whether d is one of the three.
func (d Disposition) Known() bool {
	return d == DispositionFollowed || d == DispositionDeclined || d == DispositionTerminal
}

// Label is the disposition in words, for a screen and for the command line.
func (d Disposition) Label() string {
	switch d {
	case DispositionFollowed:
		return "followed"
	case DispositionDeclined:
		return "not followed"
	case DispositionTerminal:
		return "end point"
	default:
		return "outside the three dispositions"
	}
}

// Tier is what a construct costs the answer, on a four-way axis about this
// report and nothing else.
//
// The axis is deliberately NOT "how dangerous the spreadsheet is". This app
// cannot see what a workbook is for. What it can say is exactly how much of the
// answer it is about to print is missing, and why, and that is what the four
// tiers are.
type Tier int

const (
	// TierChainCut means the chain stops here, so something downstream of the
	// cells you asked about may be missing from the answer entirely.
	TierChainCut Tier = 1
	// TierEndPointMissed means the chain carries on, but an end point — a
	// chart, a pivot source, a print area — may not be named.
	TierEndPointMissed Tier = 2
	// TierWiderThanAsked means everything downstream is in the answer, and the
	// answer is broader than the author of the formula probably intended.
	TierWiderThanAsked Tier = 3
	// TierPlain means the construct was read without difficulty and leaves
	// nothing open.
	TierPlain Tier = 4
)

// TierLowest and TierHighest bound the axis. The database column is not
// constrained to this range on purpose: the range is a semantic rule about a
// scale this app defines, and a semantic rule belongs where it can be answered
// with a message naming the field rather than as a driver error. Tier.Known is
// that answer.
const (
	TierLowest  = 1
	TierHighest = 4
)

// Known reports whether t is one of the four tiers this app defines.
func (t Tier) Known() bool { return t >= TierLowest && t <= TierHighest }

// Label is the tier in words. A tier outside the four says so rather than
// rendering as a number the reader has no way to read.
func (t Tier) Label() string {
	switch t {
	case TierChainCut:
		return "the chain stops here, so something downstream may be missing"
	case TierEndPointMissed:
		return "the chain carries on, and an end point may not be named"
	case TierWiderThanAsked:
		return "in the answer, and wider than the formula's author meant"
	case TierPlain:
		return "read without difficulty"
	default:
		return "outside the four-way scale"
	}
}

// Short is the one-word form used in the command line's left column.
func (t Tier) Short() string {
	switch t {
	case TierChainCut:
		return "cut"
	case TierEndPointMissed:
		return "endpoint"
	case TierWiderThanAsked:
		return "wide"
	case TierPlain:
		return "plain"
	default:
		return "other"
	}
}

// Construct is one row of the corpus: something this app can meet in a
// workbook, what it does with it, and what that leaves the reader not knowing.
//
// Every field except Code and Disposition is editable. A reader who thinks a
// whole-column reference deserves a louder tier in their models changes it, the
// row flips to source 'user', and no later version of this app overwrites that
// judgement.
type Construct struct {
	ID int64
	// Code is the stable identifier a finding reports and a script greps for.
	Code string
	// Title is the construct in plain words.
	Title string
	// Disposition is what this app does with it. Not editable: see the type.
	Disposition Disposition
	// Tier is what it costs the answer, on the four-way axis.
	Tier Tier
	// LeavesOpen is what a reader is left not knowing when this construct is in
	// the file — the thing the report cannot settle. It is the field this app
	// exists to keep honest, and it is stated for an end point and a followed
	// construct just as much as for one that was declined.
	LeavesOpen string
	// Guidance is what somebody can do about it by hand, in one sentence.
	Guidance string
	// Active is false for a construct that has been switched off. A switched-off
	// construct produces no finding. Switching off is how a row is taken out of
	// use; deleting it would only invite the next reference seed to put it back.
	Active    bool
	Source    Source
	UpdatedAt time.Time
}

// ConstructUpdate is an edit to one corpus row. Every editable field is
// replaced, so the caller sends the whole row back and there is no partial
// update to reason about. Code and Disposition are not here: the first is the
// row's identity, the second is a fact about the reader rather than a
// preference.
type ConstructUpdate struct {
	Title      string
	Tier       Tier
	LeavesOpen string
	Guidance   string
}

// Field length limits. They are the same numbers db/migrations spells as column
// CHECKs, so a rejection arrives as a 400 naming the field rather than as a
// driver error.
const (
	MaxConstructTitleChars      = 200
	MaxConstructLeavesOpenChars = 600
	MaxConstructGuidanceChars   = 400
)

// Validate checks a corpus edit.
func (u ConstructUpdate) Validate() FieldErrors {
	errs := FieldErrors{}
	// Rune counts, not byte counts: the column constraints use SQL length(),
	// which counts characters.
	if n := utf8.RuneCountInString(strings.TrimSpace(u.Title)); n < 1 || n > MaxConstructTitleChars {
		errs.Add("title", fmt.Sprintf("the title must be between 1 and %d characters", MaxConstructTitleChars))
	}
	if !u.Tier.Known() {
		errs.Add("tier", "the tier must be 1 (the chain stops here), 2 (an end point may be missed), 3 (wider than intended) or 4 (read without difficulty)")
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(u.LeavesOpen)); n < 1 || n > MaxConstructLeavesOpenChars {
		errs.Add("leavesOpen", fmt.Sprintf("what it leaves open must be between 1 and %d characters", MaxConstructLeavesOpenChars))
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(u.Guidance)); n < 1 || n > MaxConstructGuidanceChars {
		errs.Add("guidance", fmt.Sprintf("the guidance must be between 1 and %d characters", MaxConstructGuidanceChars))
	}
	return errs
}

// ConstructSet is the corpus as the tracer uses it: rows by code.
//
// The corpus is the product. The reader in this package can notice a construct,
// but it cannot report it unless the corpus carries a row with that code and
// that row is active. That is what makes the seeded rows load-bearing rather
// than documentation: switch a row off in the interface and the findings for it
// stop, on the next trace, with no code change.
type ConstructSet struct {
	byCode map[string]Construct
}

// NewConstructSet indexes the corpus.
func NewConstructSet(rows []Construct) ConstructSet {
	byCode := make(map[string]Construct, len(rows))
	for _, c := range rows {
		byCode[c.Code] = c
	}
	return ConstructSet{byCode: byCode}
}

// Lookup returns the row with this code and whether it is there and active.
func (s ConstructSet) Lookup(code string) (Construct, bool) {
	c, ok := s.byCode[code]
	if !ok || !c.Active {
		return Construct{}, false
	}
	return c, true
}

// Len is how many rows the set carries, switched-off ones included.
func (s ConstructSet) Len() int { return len(s.byCode) }

// Codes lists every code in the set, sorted, switched-off ones included.
func (s ConstructSet) Codes() []string {
	out := make([]string, 0, len(s.byCode))
	for c := range s.byCode {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

// ActiveCount is how many rows are in use.
func (s ConstructSet) ActiveCount() int {
	n := 0
	for _, c := range s.byCode {
		if c.Active {
			n++
		}
	}
	return n
}

// Setting keys. A setting missing from the database is not an error:
// TraceSettingsFrom falls back to the figure named beside each key below, and
// the interface says the figure is a default.
const (
	// SettingMaxWorkbookBytes caps the size of a workbook this app will read.
	SettingMaxWorkbookBytes = "max_workbook_bytes"
	// SettingMaxFormulaCells caps how many formula cells it reads out of one
	// workbook.
	SettingMaxFormulaCells = "max_formula_cells"
	// SettingMaxDepth caps how many steps forward the trace walks.
	SettingMaxDepth = "max_depth"
	// SettingMaxFindings caps how many findings one report carries.
	SettingMaxFindings = "max_findings_per_report"
)

// Fallback values for the four settings, used only when the row is missing.
// They are round numbers chosen so a report stays readable and a trace finishes,
// not measurements of anything; the interface labels them editable defaults with
// no source.
const (
	// DefaultMaxWorkbookBytes is MaxWorkbookBytes, deliberately, and the two
	// must stay equal. This is the size of a workbook the app will READ;
	// MaxWorkbookBytes is the size of one it will SAVE. A limit shown to a
	// reader has to be one the app can honour, and a workbook that was read,
	// traced in full and then refused at the save is the shape of that promise
	// being broken.
	DefaultMaxWorkbookBytes = MaxWorkbookBytes
	DefaultMaxFormulaCells  = 60000
	DefaultMaxDepth         = 25
	DefaultMaxFindings      = 2000
)

// Setting is one operational default. Like Construct it is reference-seeded, so
// it carries provenance.
type Setting struct {
	ID        int64
	Key       string
	Label     string
	Unit      string
	ValueInt  int64
	Source    Source
	UpdatedAt time.Time
}

// TraceSettings is the four figures the tracer actually uses, resolved from the
// stored rows.
type TraceSettings struct {
	MaxWorkbookBytes int
	MaxFormulaCells  int
	MaxDepth         int
	MaxFindings      int
}

// TraceSettingsFrom resolves stored rows into the values the tracer needs.
// Unknown keys are ignored and a missing or non-positive value falls back to the
// constant above, so a database that has not been seeded yet still produces a
// report rather than an error.
func TraceSettingsFrom(settings []Setting) TraceSettings {
	out := TraceSettings{
		MaxWorkbookBytes: DefaultMaxWorkbookBytes,
		MaxFormulaCells:  DefaultMaxFormulaCells,
		MaxDepth:         DefaultMaxDepth,
		MaxFindings:      DefaultMaxFindings,
	}
	for _, s := range settings {
		if s.ValueInt <= 0 {
			continue
		}
		switch s.Key {
		case SettingMaxWorkbookBytes:
			out.MaxWorkbookBytes = int(s.ValueInt)
		case SettingMaxFormulaCells:
			out.MaxFormulaCells = int(s.ValueInt)
		case SettingMaxDepth:
			out.MaxDepth = int(s.ValueInt)
		case SettingMaxFindings:
			out.MaxFindings = int(s.ValueInt)
		}
	}
	return out
}

// ValidateSettingValue checks a setting edit. The upper bounds are the column
// CHECKs restated, so the rejection names the field.
func ValidateSettingValue(key string, value int64) FieldErrors {
	errs := FieldErrors{}
	if value <= 0 {
		errs.Add("valueInt", "the value must be greater than zero")
		return errs
	}
	switch key {
	case SettingMaxWorkbookBytes:
		if value > MaxWorkbookBytes {
			errs.Add("valueInt", fmt.Sprintf(
				"this app does not read a workbook larger than %d bytes", MaxWorkbookBytes))
		}
	case SettingMaxFormulaCells:
		if value > 2000000 {
			errs.Add("valueInt", "it does not read more than 2000000 formula cells out of one workbook")
		}
	case SettingMaxDepth:
		if value > 500 {
			errs.Add("valueInt", "the trace does not walk more than 500 steps forward")
		}
	case SettingMaxFindings:
		if value > 100000 {
			errs.Add("valueInt", "a report cannot carry more than 100000 findings")
		}
	}
	return errs
}
