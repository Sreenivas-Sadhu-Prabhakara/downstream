package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sreenivas-Sadhu-Prabhakara/downstream/backend/domain"
)

// newServer wires the handlers onto a store that is a map, with the logger
// pointed at nothing so a deliberate 500 does not print a stack of noise.
func newServer(t *testing.T) (http.Handler, *fakeStore) {
	t.Helper()
	fs := newFakeStore(t)
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewServer(fs, WithLogger(quiet)), fs
}

func do(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	switch v := body.(type) {
	case nil:
		reader = nil
	case string:
		reader = strings.NewReader(v)
	default:
		encoded, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("encode the request: %v", err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	if reader != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder, into any) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("the response is %q, want JSON", ct)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), into); err != nil {
		t.Fatalf("decode the response %q: %v", rec.Body.String(), err)
	}
}

// fieldErrors reads the {"errors":{"field":"message"}} envelope every failure
// uses.
func fieldErrors(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	var body struct {
		Errors map[string]string `json:"errors"`
	}
	decode(t, rec, &body)
	if len(body.Errors) == 0 {
		t.Fatalf("a failure came back with no field errors: %s", rec.Body.String())
	}
	return body.Errors
}

func sampleBase64() string {
	return base64.StdEncoding.EncodeToString(domain.SampleWorkbook())
}

func TestHealth(t *testing.T) {
	h, _ := newServer(t)
	rec := do(t, h, http.MethodGet, "/api/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
}

func TestListConstructs_CarriesProvenanceAndTheScalesItUses(t *testing.T) {
	h, _ := newServer(t)
	rec := do(t, h, http.MethodGet, "/api/constructs", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Constructs []constructDTO `json:"constructs"`
	}
	decode(t, rec, &body)
	if len(body.Constructs) == 0 {
		t.Fatal("the corpus came back empty")
	}
	for _, c := range body.Constructs {
		if c.Source != string(domain.SourceSeed) || !c.IsDefault {
			t.Errorf("%s comes back as %q; a freshly seeded row is an untouched default", c.Code, c.Source)
		}
		if c.TierLabel == "" || c.DispositionLabel == "" {
			t.Errorf("%s comes back with a bare number and no words for it", c.Code)
		}
		if c.Disposition == string(domain.DispositionFollowed) && c.Switchable {
			t.Errorf("%s is followed, so it cannot be switched off, and the response says it can", c.Code)
		}
	}
}

func TestUpdateConstruct_MarksTheRowAsTheUsersOwn(t *testing.T) {
	h, _ := newServer(t)
	rec := do(t, h, http.MethodPut, "/api/constructs/"+domain.ConstructIndirect, constructUpdateRequest{
		Title:      "INDIRECT, which we never allow in a model",
		Tier:       1,
		LeavesOpen: "Everything: we do not let this into a workbook at all.",
		Guidance:   "Rewrite the formula without it.",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var got constructDTO
	decode(t, rec, &got)
	if got.Source != string(domain.SourceUser) || got.IsDefault {
		t.Errorf("after a write the row is %q, want the user's own", got.Source)
	}
	if got.Tier != 1 {
		t.Errorf("the tier came back as %d, want 1", got.Tier)
	}
}

// The disposition is not a field a client can send. A row that said "followed"
// while no code follows it would make the report claim a chain it never walked,
// so the request shape has no way to say it and an attempt to is refused.
func TestUpdateConstruct_RefusesToLetAClientSetTheDisposition(t *testing.T) {
	h, _ := newServer(t)
	rec := do(t, h, http.MethodPut, "/api/constructs/"+domain.ConstructIndirect,
		`{"title":"x","tier":1,"leavesOpen":"y","guidance":"z","disposition":"followed"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if _, ok := fieldErrors(t, rec)["body"]; !ok {
		t.Errorf("the rejection does not name the body: %s", rec.Body.String())
	}
}

func TestUpdateConstruct_RejectsBadInputWithTheFieldThatWasWrong(t *testing.T) {
	tests := []struct {
		name  string
		body  any
		field string
	}{
		{"no title", constructUpdateRequest{Title: "  ", Tier: 1, LeavesOpen: "x", Guidance: "y"}, "title"},
		{"a tier outside the scale", constructUpdateRequest{Title: "x", Tier: 9, LeavesOpen: "x", Guidance: "y"}, "tier"},
		{"nothing said about what it leaves open", constructUpdateRequest{Title: "x", Tier: 1, LeavesOpen: "", Guidance: "y"}, "leavesOpen"},
		{"no guidance", constructUpdateRequest{Title: "x", Tier: 1, LeavesOpen: "x", Guidance: ""}, "guidance"},
		{"a title longer than the column", constructUpdateRequest{
			Title: strings.Repeat("x", domain.MaxConstructTitleChars+1), Tier: 1, LeavesOpen: "x", Guidance: "y"}, "title"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, _ := newServer(t)
			rec := do(t, h, http.MethodPut, "/api/constructs/"+domain.ConstructIndirect, tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400: %s", rec.Code, rec.Body.String())
			}
			if _, ok := fieldErrors(t, rec)[tc.field]; !ok {
				t.Errorf("the rejection does not name %s: %s", tc.field, rec.Body.String())
			}
		})
	}
}

func TestSetConstructActive_RefusesToSwitchOffAConstructTheChainRunsThrough(t *testing.T) {
	h, _ := newServer(t)

	rec := do(t, h, http.MethodPut, "/api/constructs/"+domain.ConstructCellFormula+"/active",
		activeRequest{Active: false})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if _, ok := fieldErrors(t, rec)["active"]; !ok {
		t.Errorf("the rejection does not name the field: %s", rec.Body.String())
	}

	// A construct that is declined or is an end point can be switched off.
	rec = do(t, h, http.MethodPut, "/api/constructs/"+domain.ConstructConditionalFormat+"/active",
		activeRequest{Active: false})
	if rec.Code != http.StatusOK {
		t.Fatalf("switching off an end point gave %d: %s", rec.Code, rec.Body.String())
	}
	var got constructDTO
	decode(t, rec, &got)
	if got.Active {
		t.Error("the row came back still in use")
	}
	if got.Source != string(domain.SourceUser) {
		t.Errorf("switching a row off left it as %q, want the user's own", got.Source)
	}
}

func TestUpdateSetting_RejectsAValueTheAppCouldNotHonour(t *testing.T) {
	h, _ := newServer(t)
	tests := []struct {
		name  string
		key   string
		value int64
	}{
		{"zero", domain.SettingMaxDepth, 0},
		{"negative", domain.SettingMaxFindings, -1},
		{"a workbook bigger than the app will ever read", domain.SettingMaxWorkbookBytes, domain.MaxWorkbookBytes + 1},
		{"more steps than the trace will walk", domain.SettingMaxDepth, 100000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, h, http.MethodPut, "/api/settings/"+tc.key, settingUpdateRequest{ValueInt: tc.value})
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400: %s", rec.Code, rec.Body.String())
			}
			if _, ok := fieldErrors(t, rec)["valueInt"]; !ok {
				t.Errorf("the rejection does not name valueInt: %s", rec.Body.String())
			}
		})
	}
}

func TestTracePreview_AnswersTheQuestionAndKeepsNothing(t *testing.T) {
	h, fs := newServer(t)
	rec := do(t, h, http.MethodPost, "/api/traces/preview", tracePreviewRequest{
		WorkbookName:   domain.SampleWorkbookName,
		WorkbookBase64: sampleBase64(),
		Selection:      domain.SampleSelection,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var rep reportDTO
	decode(t, rec, &rep)

	if len(rep.Downstream) != 13 {
		t.Errorf("the preview found %d formulas downstream, want 13", len(rep.Downstream))
	}
	if len(rep.Terminals) != 8 {
		t.Errorf("the preview found %d end points, want 8", len(rep.Terminals))
	}
	if len(rep.Unfollowed) != 13 || rep.HiddenCount != 12 {
		t.Errorf("the preview found %d constructs it could not follow, %d of them hiding; want 13 and 12",
			len(rep.Unfollowed), rep.HiddenCount)
	}
	if rep.Complete {
		t.Error("a report with twelve hidden constructs in it calls itself complete")
	}
	if len(rep.Sheets) != 3 {
		t.Errorf("the preview named %d sheets, want 3", len(rep.Sheets))
	}
	for _, f := range rep.Unfollowed {
		if f.LeavesOpen == "" {
			t.Errorf("%s came back without saying what it leaves open", f.ConstructCode)
		}
	}

	fs.mu.Lock()
	saved := len(fs.traces)
	fs.mu.Unlock()
	if saved != 0 {
		t.Errorf("a preview saved %d traces; a preview is a question, not a record", saved)
	}
}

func TestTracePreview_RejectsWhatItCannotRead(t *testing.T) {
	tests := []struct {
		name  string
		body  tracePreviewRequest
		field string
	}{
		{
			"no workbook",
			tracePreviewRequest{WorkbookName: "a.xlsx", WorkbookBase64: "", Selection: "Inputs!C4"},
			"workbookBase64",
		},
		{
			"not base64",
			tracePreviewRequest{WorkbookName: "a.xlsx", WorkbookBase64: "!!! not base64 !!!", Selection: "Inputs!C4"},
			"workbookBase64",
		},
		{
			"base64 of something that is not a workbook",
			tracePreviewRequest{WorkbookName: "a.xlsx",
				WorkbookBase64: base64.StdEncoding.EncodeToString([]byte("hello")), Selection: "Inputs!C4"},
			"workbookBase64",
		},
		{
			"no name for the workbook",
			tracePreviewRequest{WorkbookName: " ", WorkbookBase64: sampleBase64(), Selection: "Inputs!C4"},
			"workbookName",
		},
		{
			"a selection naming no sheet",
			tracePreviewRequest{WorkbookName: "a.xlsx", WorkbookBase64: sampleBase64(), Selection: "C4"},
			"selection",
		},
		{
			"a selection on a sheet that is not there",
			tracePreviewRequest{WorkbookName: "a.xlsx", WorkbookBase64: sampleBase64(), Selection: "Ledger!C4"},
			"selection",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, _ := newServer(t)
			rec := do(t, h, http.MethodPost, "/api/traces/preview", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400: %s", rec.Code, rec.Body.String())
			}
			if _, ok := fieldErrors(t, rec)[tc.field]; !ok {
				t.Errorf("the rejection does not name %s: %s", tc.field, rec.Body.String())
			}
		})
	}
}

func TestCreateTrace_SavesTheAnswerAndReadsItBack(t *testing.T) {
	h, _ := newServer(t)
	rec := do(t, h, http.MethodPost, "/api/traces", createTraceRequest{
		Reference: "TRACE-0001", Title: "Before I change the input",
		WorkbookName: domain.SampleWorkbookName, WorkbookBase64: sampleBase64(),
		Selection: domain.SampleSelection, TracedOn: "2026-03-02",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var saved traceDTO
	decode(t, rec, &saved)
	if saved.ID == 0 {
		t.Fatal("the saved trace came back with no id")
	}
	if saved.IsSample {
		t.Error("a trace of somebody's own workbook came back marked as a sample")
	}
	if len(saved.Findings) == 0 {
		t.Fatal("the saved trace carries no findings")
	}

	read := do(t, h, http.MethodGet, "/api/traces/1", nil)
	if read.Code != http.StatusOK {
		t.Fatalf("read back gave %d: %s", read.Code, read.Body.String())
	}
	var got traceDTO
	decode(t, read, &got)
	if got.Reference != "TRACE-0001" || got.Selection != domain.SampleSelection {
		t.Errorf("read back %+v", got)
	}
	if got.DownstreamCount != 13 || got.UnfollowedCount != 13 || got.TerminalCount != 8 {
		t.Errorf("the stored counts are %d/%d/%d, want 13/13/8",
			got.DownstreamCount, got.UnfollowedCount, got.TerminalCount)
	}
}

func TestCreateTrace_RefusesTheSampleMarkerForARealTrace(t *testing.T) {
	h, _ := newServer(t)
	rec := do(t, h, http.MethodPost, "/api/traces", createTraceRequest{
		Reference: domain.SampleReferencePrefix + "9999", Title: "Mine",
		WorkbookName: domain.SampleWorkbookName, WorkbookBase64: sampleBase64(),
		Selection: domain.SampleSelection, TracedOn: "2026-03-02",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if _, ok := fieldErrors(t, rec)["reference"]; !ok {
		t.Errorf("the rejection does not name the reference: %s", rec.Body.String())
	}
}

func TestCreateTrace_RejectsADateThatIsNotADate(t *testing.T) {
	h, _ := newServer(t)
	for _, date := range []string{"", "2026-13-01", "02/03/2026", "2026-02-30", "2026-2-3"} {
		rec := do(t, h, http.MethodPost, "/api/traces", createTraceRequest{
			Reference: "TRACE-0002", Title: "Mine", WorkbookName: domain.SampleWorkbookName,
			WorkbookBase64: sampleBase64(), Selection: domain.SampleSelection, TracedOn: date,
		})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%q gave %d, want 400", date, rec.Code)
			continue
		}
		if _, ok := fieldErrors(t, rec)["tracedOn"]; !ok {
			t.Errorf("%q: the rejection does not name tracedOn: %s", date, rec.Body.String())
		}
	}
}

func TestCreateTrace_DuplicateReferenceIsAConflict(t *testing.T) {
	h, _ := newServer(t)
	req := createTraceRequest{
		Reference: "TRACE-0001", Title: "Mine", WorkbookName: domain.SampleWorkbookName,
		WorkbookBase64: sampleBase64(), Selection: domain.SampleSelection, TracedOn: "2026-03-02",
	}
	if rec := do(t, h, http.MethodPost, "/api/traces", req); rec.Code != http.StatusCreated {
		t.Fatalf("first save gave %d: %s", rec.Code, rec.Body.String())
	}
	rec := do(t, h, http.MethodPost, "/api/traces", req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("the second save gave %d, want 409: %s", rec.Code, rec.Body.String())
	}
	if _, ok := fieldErrors(t, rec)["reference"]; !ok {
		t.Errorf("the conflict does not name the reference: %s", rec.Body.String())
	}
}

// A misspelled field is told it was misspelled rather than silently ignored.
// A client sending "leaveOpen" for "leavesOpen" should hear about it, not have
// the sentence blanked.
func TestUnknownFieldsAreRejected(t *testing.T) {
	h, _ := newServer(t)
	tests := []struct {
		path string
		body string
	}{
		{"/api/settings/" + domain.SettingMaxDepth, `{"valueInt": 10, "note": "why"}`},
		{"/api/constructs/" + domain.ConstructIndirect,
			`{"title":"x","tier":1,"leaveOpen":"y","guidance":"z"}`},
	}
	for _, tc := range tests {
		rec := do(t, h, http.MethodPut, tc.path, tc.body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s gave %d, want 400: %s", tc.path, rec.Code, rec.Body.String())
			continue
		}
		if _, ok := fieldErrors(t, rec)["body"]; !ok {
			t.Errorf("%s: the rejection does not name the body: %s", tc.path, rec.Body.String())
		}
	}
}

// What DisallowUnknownFields does NOT do, written down here because it is
// surprising and because a reader of these tests should not have to discover it
// the hard way: Go matches a JSON key to a struct field case-insensitively, so
// "valueint" is not an unknown field, it is ValueInt. Nothing here can tell the
// two apart, and this test records the behaviour rather than claiming a
// protection the code does not have.
func TestAKeyDifferingOnlyInCaseIsNotAnUnknownField(t *testing.T) {
	h, _ := newServer(t)
	rec := do(t, h, http.MethodPut, "/api/settings/"+domain.SettingMaxDepth, `{"valueint": 11}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var got settingDTO
	decode(t, rec, &got)
	if got.ValueInt != 11 {
		t.Errorf("the value came back as %d, want 11", got.ValueInt)
	}
}

func TestMoreThanOneJSONObjectIsRejected(t *testing.T) {
	h, _ := newServer(t)
	rec := do(t, h, http.MethodPut, "/api/settings/"+domain.SettingMaxDepth,
		`{"valueInt": 10}{"valueInt": 11}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400: %s", rec.Code, rec.Body.String())
	}
}

func TestMissingRowsAreFourOhFourInJSON(t *testing.T) {
	h, _ := newServer(t)
	for _, path := range []string{"/api/constructs/NO-SUCH-CODE", "/api/traces/9999"} {
		rec := do(t, h, http.MethodGet, path, nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s gave %d, want 404", path, rec.Code)
			continue
		}
		fieldErrors(t, rec)
	}
}

// The router's own failures are answered in JSON too. A client that parses every
// response as JSON must not be handed "404 page not found" in plain text.
func TestRouterFailuresAreJSON(t *testing.T) {
	h, _ := newServer(t)

	rec := do(t, h, http.MethodGet, "/api/nothing-here", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("an unknown path gave %d, want 404", rec.Code)
	}
	fieldErrors(t, rec)

	rec = do(t, h, http.MethodDelete, "/api/constructs", nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("a method that is not allowed gave %d, want 405", rec.Code)
	}
	fieldErrors(t, rec)
}

func TestProfileHeaderIsValidated(t *testing.T) {
	h, _ := newServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/constructs", nil)
	req.Header.Set("X-Profile-Id", "not a number")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if _, ok := fieldErrors(t, rec)["X-Profile-Id"]; !ok {
		t.Errorf("the rejection does not name the header: %s", rec.Body.String())
	}
}

// A store failure is a 500 with a plain body. The driver error is logged at the
// boundary and never reaches the client.
func TestAStoreFailureIsAPlainFiveHundred(t *testing.T) {
	h, fs := newServer(t)
	fs.failWith = errors.New("the disk caught fire at /Users/someone/secret.db")

	rec := do(t, h, http.MethodGet, "/api/constructs", nil)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret.db") {
		t.Errorf("the driver error reached the client: %s", rec.Body.String())
	}
	fieldErrors(t, rec)
}

func TestListTracesRejectsALimitThatIsNotANumber(t *testing.T) {
	h, _ := newServer(t)
	for _, q := range []string{"?limit=lots", "?limit=-1"} {
		rec := do(t, h, http.MethodGet, "/api/traces"+q, nil)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s gave %d, want 400", q, rec.Code)
			continue
		}
		if _, ok := fieldErrors(t, rec)["limit"]; !ok {
			t.Errorf("%s: the rejection does not name the limit", q)
		}
	}
}

// The workbook is already on this machine. Asking the same question of it with
// different cells selected must not mean sending a copy back to the machine it
// came from.
func TestRetrace_AsksAgainOfAWorkbookThatIsAlreadySaved(t *testing.T) {
	h, _ := newServer(t)
	if rec := do(t, h, http.MethodPost, "/api/traces", createTraceRequest{
		Reference: "TRACE-0001", Title: "First", WorkbookName: domain.SampleWorkbookName,
		WorkbookBase64: sampleBase64(), Selection: domain.SampleSelection, TracedOn: "2026-03-02",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("save gave %d: %s", rec.Code, rec.Body.String())
	}

	rec := do(t, h, http.MethodPost, "/api/traces/1/retrace",
		retraceRequest{Selection: domain.SampleEmptySelection})
	if rec.Code != http.StatusOK {
		t.Fatalf("retrace gave %d: %s", rec.Code, rec.Body.String())
	}
	var rep reportDTO
	decode(t, rec, &rep)
	if rep.Selection != domain.SampleEmptySelection {
		t.Errorf("the report answers %q, want %q", rep.Selection, domain.SampleEmptySelection)
	}
	if len(rep.Downstream) != 0 {
		t.Errorf("%s has %d formulas downstream of it, want none",
			domain.SampleEmptySelection, len(rep.Downstream))
	}
	if len(rep.Terminals) != 1 {
		t.Errorf("%s is covered by %d end points, want 1 (the print area)",
			domain.SampleEmptySelection, len(rep.Terminals))
	}

	// A selection that does not read is still reported against the field that
	// carried it.
	rec = do(t, h, http.MethodPost, "/api/traces/1/retrace", retraceRequest{Selection: "Ledger!A1"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("a selection naming no sheet gave %d, want 400", rec.Code)
	}
	if _, ok := fieldErrors(t, rec)["selection"]; !ok {
		t.Errorf("the rejection does not name the selection: %s", rec.Body.String())
	}

	// And a trace that is not there is a 404, not a 500.
	if rec := do(t, h, http.MethodPost, "/api/traces/999/retrace",
		retraceRequest{Selection: domain.SampleSelection}); rec.Code != http.StatusNotFound {
		t.Errorf("retracing a trace that is not there gave %d, want 404", rec.Code)
	}
}

func TestCreateTrace_CanTakeItsWorkbookFromATraceAlreadySaved(t *testing.T) {
	h, _ := newServer(t)
	if rec := do(t, h, http.MethodPost, "/api/traces", createTraceRequest{
		Reference: "TRACE-0001", Title: "First", WorkbookName: domain.SampleWorkbookName,
		WorkbookBase64: sampleBase64(), Selection: domain.SampleSelection, TracedOn: "2026-03-02",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("the first save gave %d: %s", rec.Code, rec.Body.String())
	}

	rec := do(t, h, http.MethodPost, "/api/traces", createTraceRequest{
		Reference: "TRACE-0002", Title: "Second question, same workbook",
		FromTraceID: 1, Selection: domain.SampleEmptySelection, TracedOn: "2026-03-03",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var saved traceDTO
	decode(t, rec, &saved)
	if saved.WorkbookName != domain.SampleWorkbookName {
		t.Errorf("the second trace calls the workbook %q, want the first one's name", saved.WorkbookName)
	}
	if saved.DownstreamCount != 0 {
		t.Errorf("the second trace found %d downstream, want none", saved.DownstreamCount)
	}

	// Sending both a workbook and a trace to take one from is refused rather
	// than one of them being silently preferred.
	rec = do(t, h, http.MethodPost, "/api/traces", createTraceRequest{
		Reference: "TRACE-0003", Title: "Both", FromTraceID: 1,
		WorkbookBase64: sampleBase64(), WorkbookName: domain.SampleWorkbookName,
		Selection: domain.SampleSelection, TracedOn: "2026-03-03",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("sending both gave %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if _, ok := fieldErrors(t, rec)["fromTraceId"]; !ok {
		t.Errorf("the rejection does not name the field: %s", rec.Body.String())
	}
}
