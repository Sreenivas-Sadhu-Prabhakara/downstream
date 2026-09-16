package domain

import (
	"fmt"
	"strings"
)

// The grid a worksheet offers. These are the limits the file format itself
// fixes, and they matter here because a whole-column reference such as A:A is
// stored with no row bounds at all: it has to be given some, or a rectangle
// test cannot be written.
const (
	// MaxRow is the highest row number a worksheet can carry.
	MaxRow = 1048576
	// MaxCol is the highest column number a worksheet can carry, which is XFD.
	MaxCol = 16384
)

// SheetUnknown is the sheet index of a reference whose sheet this app could not
// resolve — a name that is not in the workbook, or a reference it declined to
// follow. A reference carrying it is never matched against anything: a
// rectangle on a sheet nobody can name is not a rectangle.
const SheetUnknown = -1

// Ref is a rectangle of cells on one sheet, in 1-based row and column numbers,
// both ends included.
//
// One rectangle covers every shape a reference can take. A single cell is a
// rectangle one cell wide; A1:B9 is a rectangle nine rows deep; A:A is a
// rectangle that runs the full height of the grid. That is what lets the trace
// ask one question — do these two rectangles overlap — instead of expanding a
// whole-column reference into a million cell addresses it would then have to
// hold in memory.
type Ref struct {
	// Sheet is the index of the sheet in the workbook's own sheet order, or
	// SheetUnknown.
	Sheet int
	R1    int
	C1    int
	R2    int
	C2    int
}

// NewRef builds a rectangle, putting the corners in order so that a reference
// written B9:A1 covers the same cells as A1:B9. A file can carry either.
func NewRef(sheet, r1, c1, r2, c2 int) Ref {
	if r1 > r2 {
		r1, r2 = r2, r1
	}
	if c1 > c2 {
		c1, c2 = c2, c1
	}
	return Ref{Sheet: sheet, R1: r1, C1: c1, R2: r2, C2: c2}
}

// CellRef builds a rectangle covering one cell.
func CellRef(sheet, row, col int) Ref {
	return Ref{Sheet: sheet, R1: row, C1: col, R2: row, C2: col}
}

// Valid reports whether the rectangle names cells that can exist. A reference
// this app could not resolve to a sheet is not valid, which is what keeps it
// out of every overlap test.
func (r Ref) Valid() bool {
	return r.Sheet >= 0 &&
		r.R1 >= 1 && r.C1 >= 1 &&
		r.R2 <= MaxRow && r.C2 <= MaxCol &&
		r.R1 <= r.R2 && r.C1 <= r.C2
}

// Single reports whether the rectangle is one cell.
func (r Ref) Single() bool { return r.R1 == r.R2 && r.C1 == r.C2 }

// WholeColumn reports whether the rectangle runs the full height of the grid,
// which is how A:A arrives. It is worth telling apart because a formula reading
// a whole column is downstream of every cell in that column, including the
// empty ones, so the chain it produces is correct and much wider than the
// author probably had in mind.
func (r Ref) WholeColumn() bool { return r.R1 == 1 && r.R2 == MaxRow }

// WholeRow reports whether the rectangle runs the full width of the grid.
func (r Ref) WholeRow() bool { return r.C1 == 1 && r.C2 == MaxCol }

// Contains reports whether the rectangle covers one cell.
func (r Ref) Contains(row, col int) bool {
	return row >= r.R1 && row <= r.R2 && col >= r.C1 && col <= r.C2
}

// Overlaps reports whether two rectangles on the same sheet share a cell.
// Rectangles on different sheets never overlap, and a rectangle whose sheet is
// unknown overlaps nothing at all.
func (r Ref) Overlaps(o Ref) bool {
	if r.Sheet != o.Sheet || r.Sheet == SheetUnknown {
		return false
	}
	return r.R1 <= o.R2 && o.R1 <= r.R2 && r.C1 <= o.C2 && o.C1 <= r.C2
}

// String renders the rectangle the way a spreadsheet writes it, without the
// sheet name: A1, A1:B9, A:A or 3:3.
func (r Ref) String() string {
	switch {
	case r.WholeColumn() && r.WholeRow():
		return "A1:" + colName(MaxCol) + fmt.Sprint(MaxRow)
	case r.WholeColumn():
		if r.C1 == r.C2 {
			return colName(r.C1) + ":" + colName(r.C2)
		}
		return colName(r.C1) + ":" + colName(r.C2)
	case r.WholeRow():
		return fmt.Sprintf("%d:%d", r.R1, r.R2)
	case r.Single():
		return cellName(r.R1, r.C1)
	default:
		return cellName(r.R1, r.C1) + ":" + cellName(r.R2, r.C2)
	}
}

// Width and Height are the rectangle's extent in cells.
func (r Ref) Width() int  { return r.C2 - r.C1 + 1 }
func (r Ref) Height() int { return r.R2 - r.R1 + 1 }

// cellName renders a row and column as A1.
func cellName(row, col int) string {
	return colName(col) + fmt.Sprint(row)
}

// colName renders a 1-based column number as its letters: 1 is A, 27 is AA.
//
// The loop subtracts one before each division because the alphabet used here is
// bijective — there is no zero digit, so AA is 27 and not 1 followed by 1.
func colName(col int) string {
	if col < 1 {
		return ""
	}
	var out []byte
	for col > 0 {
		col--
		out = append([]byte{byte('A' + col%26)}, out...)
		col /= 26
	}
	return string(out)
}

// colNumber reads column letters back to a 1-based number. It reports ok=false
// for anything that is not one to three letters, so XFE and an empty string are
// both refused rather than folded into some number.
func colNumber(letters string) (int, bool) {
	if len(letters) == 0 || len(letters) > 3 {
		return 0, false
	}
	n := 0
	for i := 0; i < len(letters); i++ {
		c := letters[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if c < 'A' || c > 'Z' {
			return 0, false
		}
		n = n*26 + int(c-'A') + 1
	}
	if n < 1 || n > MaxCol {
		return 0, false
	}
	return n, true
}

// ParseCellAddress reads a plain A1 cell address, the form the file uses for a
// cell's own r attribute. Dollar signs are accepted and ignored: a cell's own
// address never carries them, but a reference inside a formula does, and the
// same reader serves both.
func ParseCellAddress(s string) (row, col int, err error) {
	letters, digits, ok := splitAddress(s)
	if !ok || letters == "" || digits == "" {
		return 0, 0, fmt.Errorf("%q is not a cell address", s)
	}
	col, ok = colNumber(letters)
	if !ok {
		return 0, 0, fmt.Errorf("%q names no column", s)
	}
	row, ok = rowNumber(digits)
	if !ok {
		return 0, 0, fmt.Errorf("%q names no row", s)
	}
	return row, col, nil
}

func rowNumber(digits string) (int, bool) {
	if len(digits) == 0 || len(digits) > 7 {
		return 0, false
	}
	n := 0
	for i := 0; i < len(digits); i++ {
		c := digits[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	if n < 1 || n > MaxRow {
		return 0, false
	}
	return n, true
}

// splitAddress separates the letters from the digits of an A1 address, dropping
// any dollar signs.
func splitAddress(s string) (letters, digits string, ok bool) {
	var l, d strings.Builder
	seenDigit := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '$':
			continue
		case c >= '0' && c <= '9':
			seenDigit = true
			d.WriteByte(c)
		case (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z'):
			if seenDigit {
				return "", "", false
			}
			l.WriteByte(c)
		default:
			return "", "", false
		}
	}
	return l.String(), d.String(), true
}
