package api

import (
	"encoding/base64"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Sreenivas-Sadhu-Prabhakara/downstream/backend/domain"
)

// The shapes that cross the HTTP boundary.
//
// They are separate types from the domain's on purpose. A domain type changing
// shape must not silently change the wire format, and a field this app does not
// mean to publish must not appear in a response because somebody added it to a
// struct somewhere else.
//
// Every response carries the provenance of every reference-seeded row, because
// the interface has to be able to say which values are still untouched defaults
// and which somebody has written.

type constructDTO struct {
	Code string `json:"code"`
	// Title, LeavesOpen and Guidance are what the corpus says. They are editable
	// defaults with no citation, and the interface says so.
	Title string `json:"title"`
	// Disposition is what the app does with the construct. It is reported and
	// never accepted: what the reader can follow is a fact about the reader.
	Disposition      string `json:"disposition"`
	DispositionLabel string `json:"dispositionLabel"`
	Editable         bool   `json:"editable"`
	Switchable       bool   `json:"switchable"`
	Tier             int    `json:"tier"`
	TierLabel        string `json:"tierLabel"`
	TierShort        string `json:"tierShort"`
	LeavesOpen       string `json:"leavesOpen"`
	Guidance         string `json:"guidance"`
	Active           bool   `json:"active"`
	Source           string `json:"source"`
	IsDefault        bool   `json:"isDefault"`
	UpdatedAt        string `json:"updatedAt"`
}

func constructToDTO(c domain.Construct) constructDTO {
	return constructDTO{
		Code:             c.Code,
		Title:            c.Title,
		Disposition:      string(c.Disposition),
		DispositionLabel: c.Disposition.Label(),
		Editable:         true,
		// A construct the chain runs through cannot be switched off: a cell is
		// downstream of the selection or it is not, and hiding the rows that
		// say how it was read would leave the chain unexplained rather than
		// shorter.
		Switchable: c.Disposition != domain.DispositionFollowed,
		Tier:       int(c.Tier),
		TierLabel:  c.Tier.Label(),
		TierShort:  c.Tier.Short(),
		LeavesOpen: c.LeavesOpen,
		Guidance:   c.Guidance,
		Active:     c.Active,
		Source:     string(c.Source),
		IsDefault:  c.Source.IsDefault(),
		UpdatedAt:  c.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

func constructsToDTO(rows []domain.Construct) []constructDTO {
	out := make([]constructDTO, 0, len(rows))
	for _, c := range rows {
		out = append(out, constructToDTO(c))
	}
	return out
}

type settingDTO struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	Unit      string `json:"unit"`
	ValueInt  int64  `json:"valueInt"`
	Source    string `json:"source"`
	IsDefault bool   `json:"isDefault"`
	UpdatedAt string `json:"updatedAt"`
}

func settingToDTO(s domain.Setting) settingDTO {
	return settingDTO{
		Key: s.Key, Label: s.Label, Unit: s.Unit, ValueInt: s.ValueInt,
		Source: string(s.Source), IsDefault: s.Source.IsDefault(),
		UpdatedAt: s.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

func settingsToDTO(rows []domain.Setting) []settingDTO {
	out := make([]settingDTO, 0, len(rows))
	for _, s := range rows {
		out = append(out, settingToDTO(s))
	}
	return out
}

type findingDTO struct {
	FindingNo     int    `json:"findingNo"`
	Kind          string `json:"kind"`
	ConstructCode string `json:"constructCode"`
	SheetName     string `json:"sheetName"`
	CellRef       string `json:"cellRef"`
	Location      string `json:"location"`
	Depth         int    `json:"depth"`
	// Hidden is true for a construct that was not followed on a cell which is
	// NOT in the answer, so it could be hiding a chain. It is the one field that
	// tells a reader which warnings to act on.
	Hidden bool   `json:"hidden"`
	Detail string `json:"detail"`
	// Evidence is the literal text from the file the finding was read out of.
	Evidence       string `json:"evidence"`
	Part           string `json:"part"`
	Tier           int    `json:"tier"`
	TierLabel      string `json:"tierLabel"`
	ConstructTitle string `json:"constructTitle"`
	LeavesOpen     string `json:"leavesOpen"`
	Guidance       string `json:"guidance"`
}

func findingToDTO(f domain.TraceFinding) findingDTO {
	return findingDTO{
		FindingNo: f.FindingNo, Kind: string(f.Kind), ConstructCode: f.ConstructCode,
		SheetName: f.SheetName, CellRef: f.CellRef, Location: f.Location(),
		Depth: f.Depth, Hidden: f.Hidden, Detail: f.Detail, Evidence: f.Evidence,
		Part: f.Part, Tier: int(f.Tier), TierLabel: f.Tier.Label(),
		ConstructTitle: f.ConstructTitle, LeavesOpen: f.LeavesOpen, Guidance: f.Guidance,
	}
}

func findingsToDTO(rows []domain.TraceFinding) []findingDTO {
	out := make([]findingDTO, 0, len(rows))
	for _, f := range rows {
		out = append(out, findingToDTO(f))
	}
	return out
}

// reportDTO is one trace, with its three outputs in their fixed order.
type reportDTO struct {
	WorkbookName string   `json:"workbookName"`
	Selection    string   `json:"selection"`
	Sheets       []string `json:"sheets"`
	// Unfollowed is first here, first in the API and first on screen. A chain
	// that is quietly incomplete is worse than no chain.
	Unfollowed []findingDTO `json:"unfollowed"`
	Downstream []findingDTO `json:"downstream"`
	Terminals  []findingDTO `json:"terminals"`

	SheetCount   int  `json:"sheetCount"`
	FormulaCount int  `json:"formulaCount"`
	DepthReached int  `json:"depthReached"`
	DepthCap     int  `json:"depthCap"`
	DepthCapped  bool `json:"depthCapped"`
	CellsCapped  bool `json:"cellsCapped"`
	Truncated    bool `json:"truncated"`
	TruncatedAt  int  `json:"truncatedAt"`
	TooLarge     bool `json:"tooLarge"`
	SizeBytes    int  `json:"sizeBytes"`
	LimitBytes   int  `json:"limitBytes"`
	HiddenCount  int  `json:"hiddenCount"`
	Complete     bool `json:"complete"`
}

func reportToDTO(rep domain.TextReport, sheets []string) reportDTO {
	return reportDTO{
		WorkbookName: rep.WorkbookName,
		Selection:    rep.Selection.Text,
		Sheets:       sheets,
		Unfollowed:   findingsToDTO(rep.Unfollowed),
		Downstream:   findingsToDTO(rep.Downstream),
		Terminals:    findingsToDTO(rep.Terminals),
		SheetCount:   rep.SheetCount, FormulaCount: rep.FormulaCount,
		DepthReached: rep.DepthReached, DepthCap: rep.DepthCap,
		DepthCapped: rep.DepthCapped, CellsCapped: rep.CellsCapped,
		Truncated: rep.Truncated, TruncatedAt: rep.TruncatedAt,
		TooLarge: rep.TooLarge, SizeBytes: rep.SizeBytes, LimitBytes: rep.LimitBytes,
		HiddenCount: rep.HiddenCount, Complete: rep.Complete,
	}
}

// traceDTO is a saved trace. The workbook it was made from is not in it: it is
// megabytes, and nothing on screen needs it.
type traceDTO struct {
	ID              int64        `json:"id"`
	Reference       string       `json:"reference"`
	Title           string       `json:"title"`
	WorkbookName    string       `json:"workbookName"`
	TracedOn        string       `json:"tracedOn"`
	Selection       string       `json:"selection"`
	SheetCount      int          `json:"sheetCount"`
	FormulaCount    int          `json:"formulaCount"`
	DownstreamCount int          `json:"downstreamCount"`
	UnfollowedCount int          `json:"unfollowedCount"`
	TerminalCount   int          `json:"terminalCount"`
	HiddenCount     int          `json:"hiddenCount"`
	Complete        bool         `json:"complete"`
	IsSample        bool         `json:"isSample"`
	Source          string       `json:"source"`
	Findings        []findingDTO `json:"findings"`
}

func traceToDTO(tr domain.Trace) traceDTO {
	return traceDTO{
		ID: tr.ID, Reference: tr.Reference, Title: tr.Title,
		WorkbookName: tr.WorkbookName, TracedOn: tr.TracedOn.String(),
		Selection:  tr.SelectionText,
		SheetCount: tr.SheetCount, FormulaCount: tr.FormulaCount,
		DownstreamCount: tr.DownstreamCount, UnfollowedCount: tr.UnfollowedCount,
		TerminalCount: tr.TerminalCount, HiddenCount: tr.HiddenCount,
		Complete: tr.Complete, IsSample: tr.IsSample(), Source: string(tr.Provenance),
		Findings: findingsToDTO(tr.Findings),
	}
}

func tracesToDTO(rows []domain.Trace) []traceDTO {
	out := make([]traceDTO, 0, len(rows))
	for _, tr := range rows {
		out = append(out, traceToDTO(tr))
	}
	return out
}

// --- requests --------------------------------------------------------------

// constructUpdateRequest is an edit to one corpus row.
//
// The disposition is deliberately not a field. Accepting it would let somebody
// mark a construct "followed" that no code follows, and the report would then
// claim a chain it never walked.
type constructUpdateRequest struct {
	Title      string `json:"title"`
	Tier       int    `json:"tier"`
	LeavesOpen string `json:"leavesOpen"`
	Guidance   string `json:"guidance"`
}

func (r constructUpdateRequest) toDomain() (domain.ConstructUpdate, domain.FieldErrors) {
	update := domain.ConstructUpdate{
		Title:      strings.TrimSpace(r.Title),
		Tier:       domain.Tier(r.Tier),
		LeavesOpen: strings.TrimSpace(r.LeavesOpen),
		Guidance:   strings.TrimSpace(r.Guidance),
	}
	return update, update.Validate()
}

type activeRequest struct {
	Active bool `json:"active"`
}

type settingUpdateRequest struct {
	ValueInt int64 `json:"valueInt"`
}

// tracePreviewRequest asks what is downstream of a selection, without saving
// anything.
type tracePreviewRequest struct {
	WorkbookName   string `json:"workbookName"`
	WorkbookBase64 string `json:"workbookBase64"`
	Selection      string `json:"selection"`
}

// createTraceRequest asks for the same thing, and to keep the answer.
//
// The workbook can arrive two ways: encoded in the request, which is what a
// script does, or by naming a trace that is already saved, which is what the
// interface does — the workbook is already on this machine and sending it back
// to the machine it came from would be silly.
type createTraceRequest struct {
	Reference      string `json:"reference"`
	Title          string `json:"title"`
	WorkbookName   string `json:"workbookName"`
	WorkbookBase64 string `json:"workbookBase64"`
	FromTraceID    int64  `json:"fromTraceId"`
	Selection      string `json:"selection"`
	TracedOn       string `json:"tracedOn"`
}

// retraceRequest asks the same question of a workbook that is already saved,
// with different cells selected.
type retraceRequest struct {
	Selection string `json:"selection"`
}

// maxWorkbookBase64Chars is the longest encoded workbook this app accepts. Four
// characters carry three bytes, so it is the byte limit grown by a third, and it
// is checked before the string is decoded rather than after: decoding first
// would mean allocating whatever was sent.
var maxWorkbookBase64Chars = 4 * ((domain.MaxWorkbookBytes + 2) / 3)

// decodeWorkbook reads the workbook out of a request, checking its size before
// it is decoded and reporting every failure against the field that carried it.
func decodeWorkbook(field, encoded string) ([]byte, domain.FieldErrors) {
	errs := domain.FieldErrors{}
	encoded = strings.TrimSpace(encoded)
	if encoded == "" {
		errs.Add(field, "there is no workbook to read")
		return nil, errs
	}
	if len(encoded) > maxWorkbookBase64Chars {
		errs.Add(field, fmt.Sprintf(
			"this app does not read a workbook larger than %d bytes", domain.MaxWorkbookBytes))
		return nil, errs
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		errs.Add(field, "the workbook is not valid base64")
		return nil, errs
	}
	if len(data) > domain.MaxWorkbookBytes {
		errs.Add(field, fmt.Sprintf(
			"this app does not read a workbook larger than %d bytes", domain.MaxWorkbookBytes))
		return nil, errs
	}
	return data, errs
}

// validateWorkbookName checks the label a workbook was sent under. It is a
// label, not a path: nothing here opens a file.
func validateWorkbookName(name string) (string, domain.FieldErrors) {
	errs := domain.FieldErrors{}
	trimmed := strings.TrimSpace(name)
	if n := utf8.RuneCountInString(trimmed); n < 1 || n > domain.MaxWorkbookNameChars {
		errs.Add("workbookName", fmt.Sprintf(
			"the workbook's name must be between 1 and %d characters", domain.MaxWorkbookNameChars))
	}
	return trimmed, errs
}
