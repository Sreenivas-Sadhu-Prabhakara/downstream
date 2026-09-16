package domain

import (
	"archive/zip"
	"bytes"
	"sort"
)

// The sample workbook.
//
// It is a real workbook file, built here rather than checked in as bytes, and it
// carries one of every construct this app knows about — including every one it
// declines to follow. That is what it is for: the claim this app makes is that
// it says where it gave up, and a claim like that is worth nothing without a
// file that makes it give up in each of the ways it can.
//
// It is made up. Every number in it is a round number chosen to be obviously
// invented, the sheets are called Inputs, Model and Summary, and the saved
// traces of it all carry the sample marker.
//
// db/seed/demo.sql stores exactly these bytes, and a test in backend/store
// compares the two, so the sample nobody can see cannot drift from the sample
// everybody does.
const (
	// SampleWorkbookName is what the sample workbook is called.
	SampleWorkbookName = "sample-model.xlsx"
	// SampleSelection is the selection the shipped sample trace was made from.
	SampleSelection = "Inputs!C4"
	// SampleEmptySelection is a second selection, of a cell nothing reads, so
	// the shipped traces include one whose chain is empty.
	SampleEmptySelection = "Summary!D9"
)

// sampleParts is the whole of the sample workbook, part by part.
//
// It is written out in full rather than produced by a library, because the point
// of it is the awkward constructs — a shared group whose siblings store no text,
// an array formula, a reference into a workbook that is not here — and a library
// that writes clean files cannot produce those.
var sampleParts = map[string]string{
	"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
<Override PartName="/xl/worksheets/sheet2.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
<Override PartName="/xl/worksheets/sheet3.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
<Override PartName="/xl/tables/table1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.table+xml"/>
<Override PartName="/xl/charts/chart1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawingml.chart+xml"/>
<Override PartName="/xl/pivotCache/pivotCacheDefinition1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.pivotCacheDefinition+xml"/>
<Override PartName="/xl/externalLinks/externalLink1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.externalLink+xml"/>
</Types>`,

	"_rels/.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`,

	"xl/workbook.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheets>
<sheet name="Inputs" sheetId="1" r:id="rId1"/>
<sheet name="Model" sheetId="2" r:id="rId2"/>
<sheet name="Summary" sheetId="3" r:id="rId3"/>
</sheets>
<definedNames>
<definedName name="BaseInput">Inputs!$C$4</definedName>
<definedName name="GrowthGuess">Inputs!$C$4*1.1</definedName>
<definedName name="_xlnm.Print_Area" localSheetId="2">Summary!$A$1:$D$10</definedName>
<definedName name="_xlnm.Print_Titles" localSheetId="1">Model!$A:$A</definedName>
</definedNames>
</workbook>`,

	"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet2.xml"/>
<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet3.xml"/>
<Relationship Id="rId4" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/externalLink" Target="externalLinks/externalLink1.xml"/>
</Relationships>`,

	// Inputs carries the cell everything is traced from, C4, and one cell for
	// each construct the reader declines. E4 is the master of a shared group
	// whose three siblings store no formula text at all.
	"xl/worksheets/sheet1.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheetData>
<row r="4">
<c r="C4"><v>100</v></c>
<c r="D4"><f>C4*2</f><v>200</v></c>
<c r="E4"><f t="shared" ref="E4:E7" si="0">$C$4*2</f><v>200</v></c>
<c r="F4"><f>INDIRECT("Inputs!C"&amp;4)</f><v>100</v></c>
<c r="G4"><f>OFFSET($C$4,0,0)</f><v>100</v></c>
<c r="H4"><f t="array" ref="H4:H6">SUM($C$4:$C$6)</f><v>330</v></c>
<c r="I4"><f t="dataTable" ref="I4:I6" dt2D="0" dtr="0" r1="C4"/><v>0</v></c>
<c r="K4"><f>[1]Prices!$A$1</f><v>1</v></c>
<c r="L4"><f>Inputs:Summary!A1</f><v>0</v></c>
<c r="M4"><f>SUM(Table1[Amount])</f><v>0</v></c>
<c r="N4"><f>SUM(Q4#)</f><v>0</v></c>
<c r="O4"><f>_xlfn.LET(x,1,x*2)</f><v>2</v></c>
<c r="P4"><f>_xlfn.LAMBDA(a,a*2)(1)</f><v>2</v></c>
<c r="R4"><f>BaseInput+1</f><v>101</v></c>
<c r="S4"><f>GrowthGuess</f><v>110</v></c>
</row>
<row r="5">
<c r="C5"><v>110</v></c>
<c r="D5"><f>D4+1</f><v>201</v></c>
<c r="E5"><f t="shared" si="0"/><v>200</v></c>
</row>
<row r="6">
<c r="C6"><v>120</v></c>
<c r="E6"><f t="shared" si="0"/><v>200</v></c>
</row>
<row r="7">
<c r="E7"><f t="shared" si="0"/><v>200</v></c>
</row>
</sheetData>
</worksheet>`,

	// Model reads Inputs across a sheet boundary, once by cell, once down a
	// whole column, and once through a comparison that the file stores escaped.
	// It also carries the two things attached to cells that are not formulas.
	"xl/worksheets/sheet2.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheetData>
<row r="2"><c r="A2"><f>Inputs!C4+Inputs!D4</f><v>300</v></c></row>
<row r="3"><c r="A3"><f>SUM(Inputs!C:C)</f><v>330</v></c></row>
<row r="4"><c r="A4"><f>A2*2</f><v>600</v></c></row>
<row r="5"><c r="A5"><f>IF(Inputs!C4&lt;100,1,0)</f><v>0</v></c></row>
</sheetData>
<dataValidations count="1"><dataValidation type="whole" operator="greaterThan" sqref="A2"><formula1>0</formula1></dataValidation></dataValidations>
<conditionalFormatting sqref="A2:A5"><cfRule type="cellIs" dxfId="0" priority="1" operator="greaterThan"><formula>0</formula></cfRule></conditionalFormatting>
<tableParts count="1"><tablePart r:id="rId1"/></tableParts>
</worksheet>`,

	"xl/worksheets/_rels/sheet2.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/table" Target="../tables/table1.xml"/>
</Relationships>`,

	"xl/worksheets/sheet3.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<sheetData>
<row r="2"><c r="B2"><f>Model!A2*3</f><v>900</v></c></row>
</sheetData>
</worksheet>`,

	"xl/tables/table1.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<table xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" id="1" name="Table1" displayName="Table1" ref="A2:B6" totalsRowShown="0">
<autoFilter ref="A2:B6"/>
<tableColumns count="2"><tableColumn id="1" name="Amount"/><tableColumn id="2" name="Note"/></tableColumns>
</table>`,

	"xl/charts/chart1.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<c:chartSpace xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart">
<c:chart><c:plotArea><c:barChart><c:ser>
<c:val><c:numRef><c:f>Summary!$B$2:$B$5</c:f></c:numRef></c:val>
</c:ser></c:barChart></c:plotArea></c:chart>
</c:chartSpace>`,

	"xl/pivotCache/pivotCacheDefinition1.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<pivotCacheDefinition xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" recordCount="0">
<cacheSource type="worksheet"><worksheetSource ref="A1:D20" sheet="Model"/></cacheSource>
</pivotCacheDefinition>`,

	"xl/externalLinks/externalLink1.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<externalLink xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<externalBook/>
</externalLink>`,
}

// SampleWorkbook builds the sample workbook and returns its bytes.
//
// The parts are written in sorted order with no modification time, so the same
// source produces the same bytes every time. That is what lets a test assert
// that the copy in db/seed/demo.sql is this workbook and not some other one.
func SampleWorkbook() []byte {
	names := make([]string, 0, len(sampleParts))
	for n := range sampleParts {
		names = append(names, n)
	}
	sort.Strings(names)

	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, n := range names {
		f, err := w.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate})
		if err != nil {
			// Writing to a bytes.Buffer cannot fail for any reason a caller
			// could act on, and returning an error here would put a check on
			// every call site for something that cannot happen.
			return nil
		}
		if _, err := f.Write([]byte(sampleParts[n])); err != nil {
			return nil
		}
	}
	if err := w.Close(); err != nil {
		return nil
	}
	return buf.Bytes()
}

// SamplePart returns one part of the sample workbook as text, which is what a
// test uses to prove a finding quotes the file it came from.
func SamplePart(name string) (string, bool) {
	text, ok := sampleParts[name]
	return text, ok
}
