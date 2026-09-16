package domain

import (
	"sort"
	"strings"
)

// DefinedName is one name defined in the workbook.
//
// A name is either a plain range, in which case a formula using it reads the
// cells it covers and the chain runs straight through, or it is an expression,
// in which case what it reads is worked out while the sheet is calculating and
// this app will not guess at it.
type DefinedName struct {
	// Name is the name as the workbook spells it.
	Name string
	// Scope is the sheet the name is local to, or SheetUnknown for a name that
	// belongs to the whole workbook.
	Scope int
	// Text is the definition exactly as the file stores it.
	Text string
	// Refs are the ranges the definition names, set only when IsRange. There is
	// more than one for a print area covering two blocks, which is a shape the
	// file allows.
	Refs []Ref
	// IsRange is true when every part of the definition is a plain range on a
	// named sheet. A definition with anything else in it is an expression, and
	// what it reads is decided while the sheet is calculating.
	IsRange bool
}

// RefEnv is what a formula needs in order to be read: which sheet it sits on,
// what the sheets are called, and what the workbook's names stand for.
type RefEnv struct {
	// Home is the index of the sheet the formula is on, which is what an
	// unqualified reference means.
	Home int
	// Sheets maps a lower-cased sheet name to its index.
	Sheets map[string]int
	// Names maps an upper-cased defined name to its definition.
	Names map[string]DefinedName
}

// ScanDecline is one construct inside a formula that this app will not follow,
// with the exact text it was read from.
//
// Evidence is a literal substring of the formula as the file stores it. That is
// not decoration: it is what lets a reader find the thing in their own file, and
// it is asserted by a test, so a finding can never describe something that is
// not in the bytes.
type ScanDecline struct {
	Code     string
	Evidence string
}

// FormulaScan is everything one formula's text says about the cells it reads.
type FormulaScan struct {
	// Refs are the references that were read, resolved to sheet indexes.
	Refs []Ref
	// Declines are the constructs the reader would not follow.
	Declines []ScanDecline
	// Notes are the codes of followed constructs that turned up, so the report
	// can say a chain ran through a whole-column reference or a workbook name
	// rather than leaving the reader to guess.
	Notes []string
}

// Complete reports whether the whole formula was read.
func (f FormulaScan) Complete() bool { return len(f.Declines) == 0 }

func (f *FormulaScan) addRef(r Ref) {
	if !r.Valid() {
		return
	}
	for _, existing := range f.Refs {
		if existing == r {
			return
		}
	}
	f.Refs = append(f.Refs, r)
}

func (f *FormulaScan) addDecline(code, evidence string) {
	for _, d := range f.Declines {
		if d.Code == code && d.Evidence == evidence {
			return
		}
	}
	f.Declines = append(f.Declines, ScanDecline{Code: code, Evidence: evidence})
}

func (f *FormulaScan) note(code string) {
	for _, n := range f.Notes {
		if n == code {
			return
		}
	}
	f.Notes = append(f.Notes, code)
	sort.Strings(f.Notes)
}

// ScanFormula reads one formula and reports the cells it reads and the
// constructs it would not follow.
//
// It is a left-to-right scan rather than a set of regular expressions, and the
// difference is not stylistic. A colon inside a quoted sheet name, a bracket
// group inside a structured reference and a cell address that is also a function
// name (LOG10 is a perfectly good cell address) all need the reader to know
// where it is; a pattern that does not know where it is answers confidently and
// wrongly, and this app's whole claim is that it says where it stopped.
func ScanFormula(text string, env RefEnv) FormulaScan {
	out := FormulaScan{}
	s := text
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == '"':
			i = skipQuotedString(s, i)
		case c == '\'':
			i = scanQuotedSheet(s, i, env, &out)
		case c == '[':
			i = scanBracketHead(s, i, env, &out)
		case c == '$' || isIdentStart(c):
			i = scanNameOrRef(s, i, env, &out)
		case c >= '0' && c <= '9':
			// A whole-row reference, 3:3, starts with a digit, so the digits
			// have to be offered to the reference reader too. A run of digits
			// that is not one is stepped over whole, rather than one digit at a
			// time: 100 must not be tried three times.
			if ref, end, ok := matchRefBody(s, i, env.Home); ok && ref.WholeRow() {
				i = out.takePlainRef(s, i, ref, end)
				continue
			}
			for i < len(s) && s[i] >= '0' && s[i] <= '9' {
				i++
			}
		default:
			i++
		}
	}
	return out
}

// skipQuotedString steps over a "..." literal, in which "" is one quote.
func skipQuotedString(s string, i int) int {
	j := i + 1
	for j < len(s) {
		if s[j] == '"' {
			if j+1 < len(s) && s[j+1] == '"' {
				j += 2
				continue
			}
			return j + 1
		}
		j++
	}
	return len(s)
}

// readQuotedName reads a '...' sheet name, in which two of them in a row is one apostrophe, and
// returns the name, the index after the closing quote, and whether it closed.
func readQuotedName(s string, i int) (string, int, bool) {
	var b strings.Builder
	j := i + 1
	for j < len(s) {
		if s[j] == '\'' {
			if j+1 < len(s) && s[j+1] == '\'' {
				b.WriteByte('\'')
				j += 2
				continue
			}
			return b.String(), j + 1, true
		}
		b.WriteByte(s[j])
		j++
	}
	return b.String(), len(s), false
}

// skipQuotedName steps over a '...' name and returns the index after it. It is
// the index-only form of readQuotedName, for the callers that want to move past
// a name rather than read it.
func skipQuotedName(s string, i int) int {
	_, next, closed := readQuotedName(s, i)
	if !closed {
		return len(s)
	}
	return next
}

// skipBracketGroup steps over a balanced [...] group and returns the index
// after it.
func skipBracketGroup(s string, i int) int {
	_, next, ok := readBracketGroup(s, i)
	if !ok {
		return i + 1
	}
	return next
}

func isIdentStart(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_' || c == '\\' || c >= 0x80
}

func isIdentByte(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9') || c == '.' || c == '?'
}

// readIdent reads a run of identifier bytes and returns it with the index after
// it.
func readIdent(s string, i int) (string, int) {
	j := i
	for j < len(s) && isIdentByte(s[j]) {
		j++
	}
	return s[i:j], j
}

// scanQuotedSheet handles a reference whose sheet name is in apostrophes:
// 'Op Build'!C4, 'Sheet 1:Sheet 5'!A1, '[2]Prices'!$A$1.
func scanQuotedSheet(s string, i int, env RefEnv, out *FormulaScan) int {
	name, after, closed := readQuotedName(s, i)
	if !closed || after >= len(s) || s[after] != '!' {
		return i + 1
	}
	body, end, ok := matchRefBody(s, after+1, SheetUnknown)
	if !ok {
		return after + 1
	}
	evidence := s[i:end]

	switch {
	case strings.HasPrefix(name, "["):
		out.addDecline(ConstructExternalRef, evidence)
	case strings.Contains(name, ":"):
		out.addDecline(ConstructThreeDRef, evidence)
	default:
		out.resolveSheetRef(name, body, evidence, env)
	}
	return end
}

// scanBracketHead handles the two things a '[' can start: a reference into
// another workbook, [1]Sheet1!A1, and a structured reference written from
// inside the table it belongs to, [@Column].
func scanBracketHead(s string, i int, env RefEnv, out *FormulaScan) int {
	inner, afterGroup, ok := readBracketGroup(s, i)
	if !ok {
		return i + 1
	}
	if isAllDigits(inner) {
		// [1]Sheet1!A1 — the number is the index of another workbook.
		_, afterIdent := readIdent(s, afterGroup)
		if afterIdent > afterGroup && afterIdent < len(s) && s[afterIdent] == '!' {
			if _, end, refOK := matchRefBody(s, afterIdent+1, SheetUnknown); refOK {
				out.addDecline(ConstructExternalRef, s[i:end])
				return end
			}
		}
		out.addDecline(ConstructExternalRef, s[i:afterGroup])
		return afterGroup
	}
	out.addDecline(ConstructTableRef, s[i:afterGroup])
	return afterGroup
}

// readBracketGroup reads a balanced [...] group and returns its contents, the
// index after it, and whether it closed.
func readBracketGroup(s string, i int) (string, int, bool) {
	depth := 0
	j := i
	for j < len(s) {
		switch s[j] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return s[i+1 : j], j + 1, true
			}
		}
		j++
	}
	return "", i + 1, false
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// scanNameOrRef handles everything that starts with a letter or a dollar sign:
// a function call, a sheet-qualified reference, a plain reference, a structured
// reference and a workbook name, in that order of precedence.
func scanNameOrRef(s string, i int, env RefEnv, out *FormulaScan) int {
	// A reference first, because a cell address is made of the same bytes as an
	// identifier and the address reading is the narrower one. It is refused
	// below if what follows is an opening parenthesis, which makes it a
	// function name and not an address: LOG10 is both.
	if ref, end, ok := matchRefBody(s, i, env.Home); ok {
		if end >= len(s) || (s[end] != '(' && s[end] != '[' && s[end] != '!') {
			return out.takePlainRef(s, i, ref, end)
		}
	}

	ident, after := readIdent(s, i)
	if ident == "" {
		return i + 1
	}

	if after < len(s) && s[after] == '(' {
		out.noteFunction(ident, s[i:after+1])
		return after + 1
	}
	if after < len(s) && s[after] == '[' {
		if _, afterGroup, ok := readBracketGroup(s, after); ok {
			out.addDecline(ConstructTableRef, s[i:afterGroup])
			return afterGroup
		}
	}
	if after < len(s) && s[after] == ':' {
		// Sheet1:Sheet5!A1 — a run of sheets, which this app does not follow.
		if second, afterSecond := readIdent(s, after+1); second != "" &&
			afterSecond < len(s) && s[afterSecond] == '!' {
			if _, end, ok := matchRefBody(s, afterSecond+1, SheetUnknown); ok {
				out.addDecline(ConstructThreeDRef, s[i:end])
				return end
			}
		}
	}
	if after < len(s) && s[after] == '!' {
		if body, end, ok := matchRefBody(s, after+1, SheetUnknown); ok {
			out.resolveSheetRef(ident, body, s[i:end], env)
			return end
		}
		return after + 1
	}
	out.takeDefinedName(ident, env)
	return after
}

// takePlainRef records a reference with no sheet name on it, and the spill
// operator that can follow one.
func (f *FormulaScan) takePlainRef(s string, start int, ref Ref, end int) int {
	if end < len(s) && s[end] == '#' {
		// A1# reads whatever the formula in A1 spilled into. The anchor is
		// certainly read, so it is recorded; the rest of the block is not
		// followed, and that is said rather than left out.
		f.addRef(ref)
		f.addDecline(ConstructSpillRef, s[start:end+1])
		return end + 1
	}
	f.addRef(ref)
	f.noteRefShape(ref)
	return end
}

func (f *FormulaScan) noteRefShape(ref Ref) {
	switch {
	case ref.WholeColumn() || ref.WholeRow():
		f.note(ConstructWholeColumnRef)
	case !ref.Single():
		f.note(ConstructRangeRef)
	}
}

// resolveSheetRef attaches a sheet name to a reference body.
func (f *FormulaScan) resolveSheetRef(sheetName string, body Ref, evidence string, env RefEnv) {
	idx, ok := env.Sheets[strings.ToLower(sheetName)]
	if !ok {
		f.addDecline(ConstructUnreadablePart, evidence)
		return
	}
	body.Sheet = idx
	f.addRef(body)
	f.noteRefShape(body)
	if idx != env.Home {
		f.note(ConstructCrossSheetRef)
	}
}

// noteFunction records the four functions whose reference this app will not
// work out, and the one that stands for the spill operator.
//
// The _xlfn. and _xlws. prefixes are how the file stores a function that was
// added after the format was fixed, so they are taken off before the name is
// compared. Without that, LET arrives as _xlfn.LET and is not recognised at all.
func (f *FormulaScan) noteFunction(ident, evidence string) {
	name := strings.ToUpper(ident)
	name = strings.TrimPrefix(name, "_XLFN.")
	name = strings.TrimPrefix(name, "_XLWS.")
	switch name {
	case "INDIRECT":
		f.addDecline(ConstructIndirect, evidence)
	case "OFFSET":
		f.addDecline(ConstructOffset, evidence)
	case "LET":
		f.addDecline(ConstructLetFormula, evidence)
	case "LAMBDA":
		f.addDecline(ConstructLambdaFormula, evidence)
	case "ANCHORARRAY":
		// This is how the spill operator, A1#, is stored.
		f.addDecline(ConstructSpillRef, evidence)
	}
}

// takeDefinedName resolves a bare name. A name that stands for a plain range is
// followed; a name defined as an expression is not, and says so.
func (f *FormulaScan) takeDefinedName(ident string, env RefEnv) {
	def, ok := env.Names[strings.ToUpper(ident)]
	if !ok {
		return
	}
	if def.IsRange && len(def.Refs) > 0 {
		for _, r := range def.Refs {
			f.addRef(r)
			f.noteRefShape(r)
		}
		f.note(ConstructNameRangeUsed)
		return
	}
	f.addDecline(ConstructNameFormula, def.Name)
}

// addrKind says what an address part turned out to be.
type addrKind int

const (
	addrNone addrKind = iota
	addrCell
	addrColumn
	addrRow
)

// matchAddrPart reads one side of a reference: $A$1, A1, $A, A, $3 or 3.
func matchAddrPart(s string, i int) (letters, digits string, end int, kind addrKind) {
	j := i
	if j < len(s) && s[j] == '$' {
		j++
	}
	lStart := j
	for j < len(s) && ((s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z')) {
		j++
	}
	letters = s[lStart:j]
	if j < len(s) && s[j] == '$' {
		j++
	}
	dStart := j
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}
	digits = s[dStart:j]

	switch {
	case letters != "" && digits != "":
		return letters, digits, j, addrCell
	case letters != "":
		return letters, "", j, addrColumn
	case digits != "":
		return "", digits, j, addrRow
	default:
		return "", "", i, addrNone
	}
}

// matchRefBody reads a reference with no sheet name on it and returns the
// rectangle it covers. A bare column letter or a bare row number is a reference
// only as one end of a range, so A on its own is refused and A:A is not.
func matchRefBody(s string, i int, sheet int) (Ref, int, bool) {
	l1, d1, end1, kind1 := matchAddrPart(s, i)
	if kind1 == addrNone {
		return Ref{}, i, false
	}

	if end1 < len(s) && s[end1] == ':' {
		l2, d2, end2, kind2 := matchAddrPart(s, end1+1)
		if kind2 == kind1 {
			if ref, ok := buildRef(sheet, kind1, l1, d1, l2, d2); ok {
				return ref, end2, true
			}
		}
	}

	if kind1 != addrCell {
		return Ref{}, i, false
	}
	row, ok := rowNumber(d1)
	if !ok {
		return Ref{}, i, false
	}
	col, colOK := colNumber(l1)
	if !colOK {
		return Ref{}, i, false
	}
	return CellRef(sheet, row, col), end1, true
}

// buildRef assembles the rectangle for a two-ended reference.
func buildRef(sheet int, kind addrKind, l1, d1, l2, d2 string) (Ref, bool) {
	switch kind {
	case addrCell:
		r1, ok1 := rowNumber(d1)
		c1, ok2 := colNumber(l1)
		r2, ok3 := rowNumber(d2)
		c2, ok4 := colNumber(l2)
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return Ref{}, false
		}
		return NewRef(sheet, r1, c1, r2, c2), true
	case addrColumn:
		c1, ok1 := colNumber(l1)
		c2, ok2 := colNumber(l2)
		if !ok1 || !ok2 {
			return Ref{}, false
		}
		return NewRef(sheet, 1, c1, MaxRow, c2), true
	case addrRow:
		r1, ok1 := rowNumber(d1)
		r2, ok2 := rowNumber(d2)
		if !ok1 || !ok2 {
			return Ref{}, false
		}
		return NewRef(sheet, r1, 1, r2, MaxCol), true
	default:
		return Ref{}, false
	}
}

// ShiftFormula rewrites a formula's relative references by a number of rows and
// columns.
//
// This is what a shared formula needs. The file stores the text of a shared
// group once, on one cell, and every other cell of the group carries the group's
// number and nothing else — so the formula for those cells has to be worked out
// from the master's text and the distance between the two cells. A reference
// anchored with a dollar sign does not move; one without does.
//
// The result is derived, not stored, and every finding produced from it says so.
func ShiftFormula(text string, rowDelta, colDelta int) string {
	var b strings.Builder
	s := text
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == '"':
			end := skipQuotedString(s, i)
			b.WriteString(s[i:end])
			i = end
		case c == '\'':
			_, end, closed := readQuotedName(s, i)
			if !closed {
				b.WriteString(s[i:])
				return b.String()
			}
			b.WriteString(s[i:end])
			i = end
		case c == '[':
			_, end, ok := readBracketGroup(s, i)
			if !ok {
				b.WriteByte(c)
				i++
				continue
			}
			b.WriteString(s[i:end])
			i = end
		case c == '$' || isIdentStart(c):
			shifted, end, ok := shiftAt(s, i, rowDelta, colDelta)
			if !ok {
				ident, after := readIdent(s, i)
				if ident == "" {
					b.WriteByte(c)
					i++
					continue
				}
				b.WriteString(ident)
				i = after
				continue
			}
			b.WriteString(shifted)
			i = end
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

// shiftAt rewrites one address part or range at i, keeping whatever sheet name
// or function name precedes it untouched.
func shiftAt(s string, i, rowDelta, colDelta int) (string, int, bool) {
	// A function name is not an address, however much LOG10 looks like one.
	if _, after := readIdent(s, i); after > i && after < len(s) && (s[after] == '(' || s[after] == '!' || s[after] == '[') {
		return "", i, false
	}
	first, end1, ok := shiftAddrPart(s, i, rowDelta, colDelta)
	if !ok {
		return "", i, false
	}
	if end1 < len(s) && s[end1] == ':' {
		second, end2, ok2 := shiftAddrPart(s, end1+1, rowDelta, colDelta)
		if ok2 {
			return first + ":" + second, end2, true
		}
	}
	return first, end1, true
}

// shiftAddrPart rewrites one $A$1-style address, moving only the halves that
// carry no dollar sign.
func shiftAddrPart(s string, i, rowDelta, colDelta int) (string, int, bool) {
	j := i
	colFixed := false
	if j < len(s) && s[j] == '$' {
		colFixed = true
		j++
	}
	lStart := j
	for j < len(s) && ((s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z')) {
		j++
	}
	letters := s[lStart:j]
	rowFixed := false
	if j < len(s) && s[j] == '$' {
		rowFixed = true
		j++
	}
	dStart := j
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}
	digits := s[dStart:j]
	if letters == "" && digits == "" {
		return "", i, false
	}

	var b strings.Builder
	if letters != "" {
		col, ok := colNumber(letters)
		if !ok {
			return "", i, false
		}
		if !colFixed {
			col += colDelta
		}
		if col < 1 || col > MaxCol {
			return "", i, false
		}
		if colFixed {
			b.WriteByte('$')
		}
		b.WriteString(colName(col))
	}
	if digits != "" {
		row, ok := rowNumber(digits)
		if !ok {
			return "", i, false
		}
		if !rowFixed {
			row += rowDelta
		}
		if row < 1 || row > MaxRow {
			return "", i, false
		}
		if rowFixed {
			b.WriteByte('$')
		}
		b.WriteString(itoa(row))
	}
	return b.String(), j, true
}

// itoa avoids pulling strconv in for one call site.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
