package domain

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
)

// MaxWorkbookBytes is the largest workbook this app will save, restated from the
// column CHECK on the stored copy. It is also the largest one it will read: see
// DefaultMaxWorkbookBytes for why the two must be the same number.
const MaxWorkbookBytes = 4000000

// ErrNotAWorkbook is returned when the bytes are not a readable workbook file at
// all.
var ErrNotAWorkbook = errors.New("not a workbook this app can read")

// Part paths inside the file. They are spelled out here rather than guessed at
// each use, because a typo in one of them is a whole category of finding that
// silently stops being produced.
const (
	partWorkbook     = "xl/workbook.xml"
	prefixWorksheets = "xl/worksheets/"
	prefixCharts     = "xl/charts/chart"
	prefixPivot      = "xl/pivotCache/pivotCacheDefinition"
	prefixExternal   = "xl/externalLinks/"
	prefixTables     = "xl/tables/table"
)

// The two names an encrypted workbook carries instead of its contents.
const (
	encryptedPackage = "EncryptedPackage"
	encryptionInfo   = "EncryptionInfo"
)

// ParseWorkbook reads a workbook and returns what reads what.
//
// It does no file input of its own: it is handed the bytes, which is what keeps
// this package free of the filesystem and lets every test below build a workbook
// in memory rather than checking one in.
//
// It never returns a partly-read graph without saying so. A part it could not
// read, a cap it ran into and a construct it would not follow are all carried in
// the graph as declines, by address, so the caller has no way to mistake a quiet
// failure for a workbook with nothing in it.
func ParseWorkbook(data []byte, settings TraceSettings) (Graph, error) {
	limit := settings.MaxWorkbookBytes
	if limit <= 0 {
		limit = DefaultMaxWorkbookBytes
	}
	cellCap := settings.MaxFormulaCells
	if cellCap <= 0 {
		cellCap = DefaultMaxFormulaCells
	}

	g := Graph{SizeBytes: len(data), LimitBytes: limit, CellCap: cellCap}
	if len(data) > limit {
		g.TooLarge = true
		return g, nil
	}
	if len(data) == 0 {
		return g, fmt.Errorf("%w: it is empty", ErrNotAWorkbook)
	}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return g, fmt.Errorf("%w: %v", ErrNotAWorkbook, err)
	}

	files := make(map[string]*zip.File, len(zr.File))
	names := make([]string, 0, len(zr.File))
	for _, f := range zr.File {
		clean := strings.TrimPrefix(path.Clean(f.Name), "/")
		files[clean] = f
		names = append(names, clean)
	}
	sort.Strings(names)

	for _, n := range names {
		if n == encryptedPackage || n == encryptionInfo {
			g.Declines = append(g.Declines, Decline{
				Code:     ConstructEncryptedPackage,
				Sheet:    SheetUnknown,
				Part:     n,
				Evidence: n,
			})
			sortGraph(&g)
			return g, nil
		}
	}

	wbFile, ok := files[partWorkbook]
	if !ok {
		return g, fmt.Errorf("%w: it carries no %s", ErrNotAWorkbook, partWorkbook)
	}
	wbData, err := readZipFile(wbFile)
	if err != nil {
		return g, fmt.Errorf("%w: %v", ErrNotAWorkbook, err)
	}

	rels := readRelationships(files, partWorkbook, &g)
	if err := readWorkbookPart(wbData, rels, &g); err != nil {
		return g, fmt.Errorf("%w: %v", ErrNotAWorkbook, err)
	}

	sheetIndex := make(map[string]int, len(g.Sheets))
	for _, s := range g.Sheets {
		sheetIndex[strings.ToLower(s.Name)] = s.Index
	}
	resolveDefinedNames(&g, sheetIndex)

	nameEnv := make(map[string]DefinedName, len(g.Names))
	for _, n := range g.Names {
		nameEnv[strings.ToUpper(n.Name)] = n
	}

	for i := range g.Sheets {
		if g.CapReached {
			break
		}
		readSheet(files, &g, i, sheetIndex, nameEnv)
	}

	readCharts(files, names, &g, sheetIndex)
	readPivotCaches(files, names, &g, sheetIndex)
	readExternalLinks(names, &g)

	sortGraph(&g)
	return g, nil
}

func readZipFile(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", f.Name, err)
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", f.Name, err)
	}
	return data, nil
}

// readRelationships reads the rels file that belongs to a part and returns the
// relationship id to part path map, with the paths already resolved.
func readRelationships(files map[string]*zip.File, forPart string, g *Graph) map[string]string {
	relPath := path.Join(path.Dir(forPart), "_rels", path.Base(forPart)+".rels")
	out := map[string]string{}
	f, ok := files[relPath]
	if !ok {
		return out
	}
	data, err := readZipFile(f)
	if err != nil {
		g.Declines = append(g.Declines, Decline{
			Code: ConstructUnreadablePart, Sheet: SheetUnknown,
			Part: relPath, Evidence: relPath,
		})
		return out
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			g.Declines = append(g.Declines, Decline{
				Code: ConstructUnreadablePart, Sheet: SheetUnknown,
				Part: relPath, Evidence: relPath,
			})
			break
		}
		start, isStart := tok.(xml.StartElement)
		if !isStart || start.Name.Local != "Relationship" {
			continue
		}
		id := attrValue(start, "Id")
		target := attrValue(start, "Target")
		mode := attrValue(start, "TargetMode")
		if id == "" || target == "" || mode == "External" {
			continue
		}
		out[id] = resolveTarget(forPart, target)
	}
	return out
}

func resolveTarget(sourcePart, target string) string {
	if strings.HasPrefix(target, "/") {
		return strings.TrimPrefix(path.Clean(target), "/")
	}
	return path.Join(path.Dir(sourcePart), target)
}

func attrValue(start xml.StartElement, local string) string {
	for _, a := range start.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

// readWorkbookPart reads the sheet order and the defined names.
func readWorkbookPart(data []byte, rels map[string]string, g *Graph) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	idx := 0
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		start, isStart := tok.(xml.StartElement)
		if !isStart {
			continue
		}
		switch start.Name.Local {
		case "sheet":
			name := attrValue(start, "name")
			if name == "" {
				continue
			}
			part := ""
			if rid := attrValue(start, "id"); rid != "" {
				part = rels[rid]
			}
			g.Sheets = append(g.Sheets, Sheet{Index: idx, Name: name, Part: part})
			idx++
		case "definedName":
			name := attrValue(start, "name")
			var text string
			if err := d.DecodeElement(&text, &start); err != nil {
				return err
			}
			if name == "" {
				continue
			}
			scope := SheetUnknown
			if local := attrValue(start, "localSheetId"); local != "" {
				if n, ok := atoi(local); ok {
					scope = n
				}
			}
			g.Names = append(g.Names, DefinedName{
				Name:  name,
				Scope: scope,
				Text:  strings.TrimSpace(text),
			})
		}
	}
	if len(g.Sheets) == 0 {
		return errors.New("it names no worksheet")
	}
	return nil
}

// resolveDefinedNames works out which names stand for a plain range and which
// are expressions, and turns the two print-related names into end points.
//
// The print area and the print titles are stored as defined names with reserved
// spellings. They are exactly the kind of thing that sits at the end of a chain
// and that nothing else reports: change a cell, and the page that gets printed
// changes with it.
func resolveDefinedNames(g *Graph, sheets map[string]int) {
	for i := range g.Names {
		n := &g.Names[i]
		refs, ok := ParseRangeText(n.Text, sheets)
		n.Refs = refs
		n.IsRange = ok && len(refs) > 0

		// A name whose definition is not a plain range is an expression, and
		// what it reads is decided while the sheet is calculating. That is true
		// of an ordinary name and of a print area alike, so it is said once,
		// here, before anything is made an end point.
		if !n.IsRange {
			g.Declines = append(g.Declines, Decline{
				Code: ConstructNameFormula, Sheet: n.Scope,
				Part: partWorkbook, Evidence: n.Text,
				Detail: "the name " + n.Name + " is defined by an expression, not by a range",
			})
			continue
		}

		code := ConstructNameRangeTarget
		switch strings.ToLower(n.Name) {
		case "_xlnm.print_area":
			code = ConstructPrintArea
		case "_xlnm.print_titles":
			code = ConstructPrintTitles
		}

		label := n.Name
		if n.Scope >= 0 && n.Scope < len(g.Sheets) {
			label = n.Name + " on " + g.Sheets[n.Scope].Name
		}
		for _, r := range n.Refs {
			g.Terminals = append(g.Terminals, Terminal{
				Code: code, Name: label, Part: partWorkbook,
				Evidence: n.Text, Ref: r,
			})
		}
	}
}

// ParseRangeText reads a definition made of one or more sheet-qualified ranges,
// the form a defined name, a print area and a chart series all use. It reports
// ok=false for anything else, which is how an expression is told from a range.
func ParseRangeText(text string, sheets map[string]int) ([]Ref, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, false
	}
	parts := splitTopLevel(text, ',')
	out := make([]Ref, 0, len(parts))
	for _, p := range parts {
		ref, ok := parseQualifiedRef(strings.TrimSpace(p), sheets)
		if !ok {
			return nil, false
		}
		out = append(out, ref)
	}
	return out, len(out) > 0
}

// splitTopLevel splits on a separator that is outside apostrophes and brackets.
func splitTopLevel(s string, sep byte) []string {
	var out []string
	start := 0
	i := 0
	for i < len(s) {
		switch s[i] {
		case '\'':
			i = skipQuotedName(s, i)
			continue
		case '[':
			i = skipBracketGroup(s, i)
			continue
		case sep:
			out = append(out, s[start:i])
			i++
			start = i
			continue
		}
		i++
	}
	out = append(out, s[start:])
	return out
}

// parseQualifiedRef reads exactly one Sheet!Range and nothing else. It must
// consume the whole string: a definition with a function call or an operator in
// it is an expression, not a range, and the difference is the whole of what
// NAME-FORMULA reports.
func parseQualifiedRef(s string, sheets map[string]int) (Ref, bool) {
	if s == "" {
		return Ref{}, false
	}
	var sheetName string
	i := 0
	if s[0] == '\'' {
		name, next, closed := readQuotedName(s, 0)
		if !closed {
			return Ref{}, false
		}
		sheetName, i = name, next
	} else {
		name, next := readIdent(s, 0)
		if name == "" {
			return Ref{}, false
		}
		sheetName, i = name, next
	}
	if i >= len(s) || s[i] != '!' {
		return Ref{}, false
	}
	if strings.Contains(sheetName, ":") || strings.HasPrefix(sheetName, "[") {
		return Ref{}, false
	}
	idx, ok := sheets[strings.ToLower(sheetName)]
	if !ok {
		return Ref{}, false
	}
	ref, end, ok := matchRefBody(s, i+1, idx)
	if !ok || end != len(s) {
		return Ref{}, false
	}
	return ref, true
}

// rawCell is one cell as the sheet part stores it, before shared groups are
// resolved.
type rawCell struct {
	row   int
	col   int
	ftype string
	fref  string
	fsi   string
	text  string
}

// readSheet reads one worksheet: its formula cells, its validation rules, its
// conditional formats and the tables attached to it.
func readSheet(files map[string]*zip.File, g *Graph, sheetPos int, sheets map[string]int, names map[string]DefinedName) {
	sheet := &g.Sheets[sheetPos]
	if sheet.Part == "" || !strings.HasPrefix(sheet.Part, prefixWorksheets) {
		g.Declines = append(g.Declines, Decline{
			Code: ConstructUnreadablePart, Sheet: sheet.Index,
			Part: sheet.Part, Evidence: sheet.Name,
		})
		return
	}
	f, ok := files[sheet.Part]
	if !ok {
		g.Declines = append(g.Declines, Decline{
			Code: ConstructUnreadablePart, Sheet: sheet.Index,
			Part: sheet.Part, Evidence: sheet.Part,
		})
		return
	}
	data, err := readZipFile(f)
	if err != nil {
		g.Declines = append(g.Declines, Decline{
			Code: ConstructUnreadablePart, Sheet: sheet.Index,
			Part: sheet.Part, Evidence: sheet.Part,
		})
		return
	}

	raw, tableRels, err := readSheetXML(data, g, sheet.Index, sheet.Part)
	if err != nil {
		g.Declines = append(g.Declines, Decline{
			Code: ConstructUnreadablePart, Sheet: sheet.Index,
			Part: sheet.Part, Evidence: sheet.Part,
		})
		return
	}

	env := RefEnv{Home: sheet.Index, Sheets: sheets, Names: names}
	resolveSheetCells(g, sheet, raw, env)

	if len(tableRels) > 0 {
		readTables(files, g, sheet, tableRels)
	}
}

// readSheetXML walks one sheet part once, collecting the cells and the two
// attached things that read cells without being formulas.
func readSheetXML(data []byte, g *Graph, sheetIdx int, part string) ([]rawCell, []string, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	var (
		raw       []rawCell
		tableRels []string
		curRow    int
		curCol    int
	)
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return raw, tableRels, err
		}
		start, isStart := tok.(xml.StartElement)
		if !isStart {
			continue
		}
		switch start.Name.Local {
		case "c":
			curRow, curCol = 0, 0
			if r := attrValue(start, "r"); r != "" {
				if row, col, addrErr := ParseCellAddress(r); addrErr == nil {
					curRow, curCol = row, col
				}
			}
		case "f":
			ftype := attrValue(start, "t")
			fref := attrValue(start, "ref")
			fsi := attrValue(start, "si")
			var text string
			if err := d.DecodeElement(&text, &start); err != nil {
				return raw, tableRels, err
			}
			if curRow == 0 || curCol == 0 {
				continue
			}
			raw = append(raw, rawCell{
				row: curRow, col: curCol,
				ftype: ftype, fref: fref, fsi: fsi,
				text: strings.TrimSpace(text),
			})
		case "dataValidation":
			addSqrefTerminal(g, ConstructDataValidation, "validation rule", part, sheetIdx, start)
		case "conditionalFormatting":
			addSqrefTerminal(g, ConstructConditionalFormat, "conditional format", part, sheetIdx, start)
		case "tablePart":
			if rid := attrValue(start, "id"); rid != "" {
				tableRels = append(tableRels, rid)
			}
		}
	}
	return raw, tableRels, nil
}

// addSqrefTerminal records an end point whose range is in a sqref attribute.
//
// The evidence is written back out as the attribute, quotes and all, so it is a
// literal run of characters somebody can search their own file for.
func addSqrefTerminal(g *Graph, code, label, part string, sheetIdx int, start xml.StartElement) {
	sqref := attrValue(start, "sqref")
	if sqref == "" {
		return
	}
	evidence := `sqref="` + sqref + `"`
	added := false
	for _, piece := range strings.Fields(sqref) {
		ref, end, ok := matchRefBody(piece, 0, sheetIdx)
		if !ok || end != len(piece) {
			continue
		}
		g.Terminals = append(g.Terminals, Terminal{
			Code: code, Name: label + " on " + g.SheetName(sheetIdx),
			Part: part, Evidence: evidence, Ref: ref,
		})
		added = true
	}
	if !added {
		g.Declines = append(g.Declines, Decline{
			Code: ConstructUnreadablePart, Sheet: sheetIdx,
			Part: part, Evidence: evidence,
		})
	}
}

// resolveSheetCells turns the raw cells of one sheet into formula cells,
// resolving shared groups and declining the two kinds of formula this app will
// not follow.
func resolveSheetCells(g *Graph, sheet *Sheet, raw []rawCell, env RefEnv) {
	masters := map[string]rawCell{}
	for _, rc := range raw {
		if rc.ftype == "shared" && rc.text != "" && rc.fsi != "" {
			if _, seen := masters[rc.fsi]; !seen {
				masters[rc.fsi] = rc
			}
		}
	}

	for _, rc := range raw {
		if g.CellsRead >= g.CellCap {
			g.CapReached = true
			g.Declines = append(g.Declines, Decline{
				Code: ConstructFormulaCap, Sheet: sheet.Index,
				Row: rc.row, Col: rc.col, Part: sheet.Part,
				Evidence: cellName(rc.row, rc.col),
			})
			return
		}

		switch rc.ftype {
		case "array":
			detail := "entered over one cell"
			if rc.fref != "" {
				detail = "entered over the block " + rc.fref
			}
			g.Declines = append(g.Declines, Decline{
				Code: ConstructArrayFormula, Sheet: sheet.Index,
				Row: rc.row, Col: rc.col, Part: sheet.Part,
				Evidence: rc.text, Detail: detail,
			})
			continue
		case "dataTable":
			evidence := rc.text
			if evidence == "" {
				evidence = cellName(rc.row, rc.col)
			}
			g.Declines = append(g.Declines, Decline{
				Code: ConstructDataTableFormula, Sheet: sheet.Index,
				Row: rc.row, Col: rc.col, Part: sheet.Part,
				Evidence: evidence,
			})
			continue
		}

		cell := FormulaCell{
			Sheet: sheet.Index, Row: rc.row, Col: rc.col,
			Text: rc.text, Construct: ConstructCellFormula,
		}

		if rc.ftype == "shared" {
			if rc.text != "" {
				cell.Construct = ConstructSharedMaster
			} else {
				master, ok := masters[rc.fsi]
				if !ok {
					g.Declines = append(g.Declines, Decline{
						Code: ConstructUnreadablePart, Sheet: sheet.Index,
						Row: rc.row, Col: rc.col, Part: sheet.Part,
						Evidence: `si="` + rc.fsi + `"`,
					})
					continue
				}
				cell.Construct = ConstructSharedSibling
				cell.Derived = true
				cell.MasterRow, cell.MasterCol = master.row, master.col
				cell.Text = ShiftFormula(master.text, rc.row-master.row, rc.col-master.col)
			}
		}

		if cell.Text == "" {
			continue
		}

		scan := ScanFormula(cell.Text, env)
		cell.Precedents = scan.Refs
		cell.Notes = scan.Notes
		cell.Incomplete = len(scan.Declines) > 0
		for _, dec := range scan.Declines {
			g.Declines = append(g.Declines, Decline{
				Code: dec.Code, Sheet: sheet.Index,
				Row: rc.row, Col: rc.col, Part: sheet.Part,
				Evidence: dec.Evidence,
			})
		}

		g.Cells = append(g.Cells, cell)
		g.CellsRead++
		sheet.FormulaCells++
	}
}

// readTables reads the tables attached to one sheet. A table is an end point:
// its block of cells is what a structured reference elsewhere is talking about,
// and its extent changes what those references mean.
func readTables(files map[string]*zip.File, g *Graph, sheet *Sheet, rids []string) {
	rels := readRelationships(files, sheet.Part, g)
	for _, rid := range rids {
		target, ok := rels[rid]
		if !ok || !strings.HasPrefix(target, prefixTables) {
			continue
		}
		f, present := files[target]
		if !present {
			g.Declines = append(g.Declines, Decline{
				Code: ConstructUnreadablePart, Sheet: sheet.Index,
				Part: target, Evidence: target,
			})
			continue
		}
		data, err := readZipFile(f)
		if err != nil {
			g.Declines = append(g.Declines, Decline{
				Code: ConstructUnreadablePart, Sheet: sheet.Index,
				Part: target, Evidence: target,
			})
			continue
		}
		d := xml.NewDecoder(bytes.NewReader(data))
		for {
			tok, tokErr := d.Token()
			if errors.Is(tokErr, io.EOF) {
				break
			}
			if tokErr != nil {
				g.Declines = append(g.Declines, Decline{
					Code: ConstructUnreadablePart, Sheet: sheet.Index,
					Part: target, Evidence: target,
				})
				break
			}
			start, isStart := tok.(xml.StartElement)
			if !isStart || start.Name.Local != "table" {
				continue
			}
			name := attrValue(start, "displayName")
			if name == "" {
				name = attrValue(start, "name")
			}
			area := attrValue(start, "ref")
			ref, end, refOK := matchRefBody(area, 0, sheet.Index)
			if !refOK || end != len(area) {
				continue
			}
			g.Terminals = append(g.Terminals, Terminal{
				Code: ConstructTableRange, Name: name, Part: target,
				Evidence: `ref="` + area + `"`, Ref: ref,
			})
		}
	}
}

// readCharts reads every chart part and records each series that draws its
// values from cells.
func readCharts(files map[string]*zip.File, names []string, g *Graph, sheets map[string]int) {
	for _, n := range names {
		if !strings.HasPrefix(n, prefixCharts) || !strings.HasSuffix(n, ".xml") {
			continue
		}
		data, err := readZipFile(files[n])
		if err != nil {
			g.Declines = append(g.Declines, Decline{
				Code: ConstructUnreadablePart, Sheet: SheetUnknown,
				Part: n, Evidence: n,
			})
			continue
		}
		d := xml.NewDecoder(bytes.NewReader(data))
		for {
			tok, tokErr := d.Token()
			if errors.Is(tokErr, io.EOF) {
				break
			}
			if tokErr != nil {
				g.Declines = append(g.Declines, Decline{
					Code: ConstructUnreadablePart, Sheet: SheetUnknown,
					Part: n, Evidence: n,
				})
				break
			}
			start, isStart := tok.(xml.StartElement)
			if !isStart || start.Name.Local != "f" {
				continue
			}
			var text string
			if decErr := d.DecodeElement(&text, &start); decErr != nil {
				break
			}
			text = strings.TrimSpace(text)
			if text == "" {
				continue
			}
			refs, ok := ParseRangeText(text, sheets)
			if !ok {
				g.Declines = append(g.Declines, Decline{
					Code: ConstructUnreadablePart, Sheet: SheetUnknown,
					Part: n, Evidence: text,
				})
				continue
			}
			for _, r := range refs {
				g.Terminals = append(g.Terminals, Terminal{
					Code: ConstructChartSeries, Name: "series in " + path.Base(n),
					Part: n, Evidence: text, Ref: r,
				})
			}
		}
	}
}

// readPivotCaches reads the range each pivot table was built from.
func readPivotCaches(files map[string]*zip.File, names []string, g *Graph, sheets map[string]int) {
	for _, n := range names {
		if !strings.HasPrefix(n, prefixPivot) || !strings.HasSuffix(n, ".xml") {
			continue
		}
		data, err := readZipFile(files[n])
		if err != nil {
			g.Declines = append(g.Declines, Decline{
				Code: ConstructUnreadablePart, Sheet: SheetUnknown,
				Part: n, Evidence: n,
			})
			continue
		}
		d := xml.NewDecoder(bytes.NewReader(data))
		for {
			tok, tokErr := d.Token()
			if errors.Is(tokErr, io.EOF) {
				break
			}
			if tokErr != nil {
				break
			}
			start, isStart := tok.(xml.StartElement)
			if !isStart || start.Name.Local != "worksheetSource" {
				continue
			}
			sheetName := attrValue(start, "sheet")
			area := attrValue(start, "ref")
			evidence := `ref="` + area + `" sheet="` + sheetName + `"`
			idx, known := sheets[strings.ToLower(sheetName)]
			if !known || area == "" {
				g.Declines = append(g.Declines, Decline{
					Code: ConstructUnreadablePart, Sheet: SheetUnknown,
					Part: n, Evidence: evidence,
				})
				continue
			}
			ref, end, ok := matchRefBody(area, 0, idx)
			if !ok || end != len(area) {
				g.Declines = append(g.Declines, Decline{
					Code: ConstructUnreadablePart, Sheet: idx,
					Part: n, Evidence: evidence,
				})
				continue
			}
			g.Terminals = append(g.Terminals, Terminal{
				Code: ConstructPivotSource, Name: "pivot source in " + path.Base(n),
				Part: n, Evidence: evidence, Ref: ref,
			})
		}
	}
}

// readExternalLinks records that this workbook is joined to another one.
//
// Nothing here opens the other workbook, and nothing here could: it is not in
// the file. What can be said is that the link is there, which is the honest
// answer and the one a reader can act on.
func readExternalLinks(names []string, g *Graph) {
	for _, n := range names {
		if !strings.HasPrefix(n, prefixExternal) || !strings.HasSuffix(n, ".xml") {
			continue
		}
		if strings.Contains(n, "/_rels/") {
			continue
		}
		g.Declines = append(g.Declines, Decline{
			Code: ConstructExternalLinkPart, Sheet: SheetUnknown,
			Part: n, Evidence: n,
		})
	}
}

// atoi reads a small non-negative number, reporting whether it could.
func atoi(s string) (int, bool) {
	if s == "" || len(s) > 9 {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		n = n*10 + int(s[i]-'0')
	}
	return n, true
}
