package domain

// The construct codes.
//
// A code names one thing this app can meet inside a workbook, and it is a
// promise: it means the same thing in every version, so a script that greps for
// one keeps working and a row somebody has edited keeps its identity. A code is
// never reused for a different construct and never renamed to mean something
// else.
//
// The three groups below are the three things the report can do with a
// construct, and they are what the disposition column records:
//
//	followed  the chain runs through it, and the trace carries on
//	declined  the chain stops here, and the report says so by cell address
//	terminal  it is an end point: something that reads a cell without being a
//	          formula, so the chain finishes in it
const (
	// --- followed -----------------------------------------------------------

	// ConstructCellFormula is an ordinary formula stored in the cell it belongs
	// to.
	ConstructCellFormula = "CELL-FORMULA"
	// ConstructSharedMaster is the one cell of a shared group that stores the
	// formula text for the whole group.
	ConstructSharedMaster = "SHARED-MASTER"
	// ConstructSharedSibling is a cell of a shared group that stores no formula
	// text at all, only the group's number.
	ConstructSharedSibling = "SHARED-SIBLING"
	// ConstructCrossSheetRef is a reference that names another sheet.
	ConstructCrossSheetRef = "CROSS-SHEET-REF"
	// ConstructRangeRef is a reference to a rectangle of more than one cell.
	ConstructRangeRef = "RANGE-REF"
	// ConstructWholeColumnRef is a reference to a whole column or a whole row.
	ConstructWholeColumnRef = "WHOLE-COLUMN-REF"
	// ConstructNameRangeUsed is a workbook name standing for a plain range,
	// used inside a formula.
	ConstructNameRangeUsed = "NAME-RANGE-USED"

	// --- declined -----------------------------------------------------------

	// ConstructIndirect is INDIRECT, which builds a reference out of text while
	// the sheet is being calculated.
	ConstructIndirect = "INDIRECT"
	// ConstructOffset is OFFSET, which moves a reference by a number of rows
	// and columns worked out while the sheet is being calculated.
	ConstructOffset = "OFFSET"
	// ConstructExternalRef is a reference into another workbook.
	ConstructExternalRef = "EXTERNAL-REF"
	// ConstructExternalLinkPart is the part of the file that lists the other
	// workbooks this one is joined to.
	ConstructExternalLinkPart = "EXTERNAL-LINK-PART"
	// ConstructArrayFormula is a formula entered over a block of cells.
	ConstructArrayFormula = "ARRAY-FORMULA"
	// ConstructDataTableFormula is a what-if data table.
	ConstructDataTableFormula = "DATA-TABLE-FORMULA"
	// ConstructThreeDRef is a reference across a run of sheets, Sheet1:Sheet5!A1.
	ConstructThreeDRef = "THREE-D-REF"
	// ConstructTableRef is a structured reference into a table, Table1[Column].
	ConstructTableRef = "TABLE-REF"
	// ConstructSpillRef is a reference to whatever a formula spilled into, A1#.
	ConstructSpillRef = "SPILL-REF"
	// ConstructLetFormula is LET, which binds names inside the formula itself.
	ConstructLetFormula = "LET-FORMULA"
	// ConstructLambdaFormula is LAMBDA, which makes the formula a function.
	ConstructLambdaFormula = "LAMBDA-FORMULA"
	// ConstructNameFormula is a workbook name defined as an expression rather
	// than as a plain range.
	ConstructNameFormula = "NAME-FORMULA"
	// ConstructFormulaCap is the point at which this app stopped reading
	// formulas out of the workbook.
	ConstructFormulaCap = "FORMULA-CAP"
	// ConstructDepthCap is the point at which the trace stopped walking
	// forwards.
	ConstructDepthCap = "DEPTH-CAP"
	// ConstructUnreadablePart is a part of the file this app could not read.
	ConstructUnreadablePart = "UNREADABLE-PART"
	// ConstructEncryptedPackage is a workbook whose contents are encrypted.
	ConstructEncryptedPackage = "ENCRYPTED-PACKAGE"

	// --- terminal -----------------------------------------------------------

	// ConstructChartSeries is a chart series drawing its values from cells.
	ConstructChartSeries = "CHART-SERIES"
	// ConstructPivotSource is the range a pivot table was built from.
	ConstructPivotSource = "PIVOT-SOURCE"
	// ConstructPrintArea is a sheet's print area.
	ConstructPrintArea = "PRINT-AREA"
	// ConstructPrintTitles is the rows or columns repeated on every printed
	// page.
	ConstructPrintTitles = "PRINT-TITLES"
	// ConstructNameRangeTarget is a workbook name whose range lands on cells the
	// trace reached.
	ConstructNameRangeTarget = "NAME-RANGE-TARGET"
	// ConstructDataValidation is a validation rule attached to cells.
	ConstructDataValidation = "DATA-VALIDATION"
	// ConstructConditionalFormat is a conditional format attached to cells.
	ConstructConditionalFormat = "CONDITIONAL-FORMAT"
	// ConstructTableRange is the block of cells a table covers.
	ConstructTableRange = "TABLE-RANGE"
)

// AllConstructCodes is every code this package can produce, in the order the
// corpus ships them.
//
// It exists so a test can assert that the corpus and the reader have not
// drifted apart: a corpus row nothing produces is a promise nobody keeps, and a
// code with no corpus row produces a finding that cannot be explained, re-graded
// or switched off.
var AllConstructCodes = []string{
	ConstructCellFormula,
	ConstructSharedMaster,
	ConstructSharedSibling,
	ConstructCrossSheetRef,
	ConstructRangeRef,
	ConstructWholeColumnRef,
	ConstructNameRangeUsed,

	ConstructIndirect,
	ConstructOffset,
	ConstructExternalRef,
	ConstructExternalLinkPart,
	ConstructArrayFormula,
	ConstructDataTableFormula,
	ConstructThreeDRef,
	ConstructTableRef,
	ConstructSpillRef,
	ConstructLetFormula,
	ConstructLambdaFormula,
	ConstructNameFormula,
	ConstructFormulaCap,
	ConstructDepthCap,
	ConstructUnreadablePart,
	ConstructEncryptedPackage,

	ConstructChartSeries,
	ConstructPivotSource,
	ConstructPrintArea,
	ConstructPrintTitles,
	ConstructNameRangeTarget,
	ConstructDataValidation,
	ConstructConditionalFormat,
	ConstructTableRange,
}
