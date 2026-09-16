package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Sreenivas-Sadhu-Prabhakara/downstream/backend/domain"
)

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- the construct corpus --------------------------------------------------

func (s *Server) handleListConstructs(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	includeInactive := r.URL.Query().Get("includeInactive") == "true"

	rows, err := s.store.ListConstructs(r.Context(), pid, includeInactive)
	if err != nil {
		s.writeStoreError(w, r, "ListConstructs", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"constructs": constructsToDTO(rows)})
}

func (s *Server) handleGetConstruct(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	c, err := s.store.GetConstruct(r.Context(), pid, r.PathValue("code"))
	if err != nil {
		s.writeStoreError(w, r, "GetConstruct", err)
		return
	}
	writeJSON(w, http.StatusOK, constructToDTO(c))
}

func (s *Server) handleUpdateConstruct(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}

	var req constructUpdateRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "body", err.Error())
		return
	}
	update, errs := req.toDomain()
	if !errs.OK() {
		writeFieldErrors(w, http.StatusBadRequest, errs)
		return
	}

	c, err := s.store.UpdateConstruct(r.Context(), pid, r.PathValue("code"), update)
	if err != nil {
		s.writeStoreError(w, r, "UpdateConstruct", err)
		return
	}
	writeJSON(w, http.StatusOK, constructToDTO(c))
}

// handleSetConstructActive switches a corpus row off or back on.
//
// A construct the chain runs through cannot be switched off, and the refusal is
// here rather than in the store because it is a rule about what the report may
// claim: a cell is downstream of the selection or it is not, and hiding the row
// that explains how the formula was read would leave the chain unexplained
// rather than shorter.
func (s *Server) handleSetConstructActive(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}

	var req activeRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "body", err.Error())
		return
	}

	code := r.PathValue("code")
	existing, err := s.store.GetConstruct(r.Context(), pid, code)
	if err != nil {
		s.writeStoreError(w, r, "GetConstruct", err)
		return
	}
	if !req.Active && existing.Disposition == domain.DispositionFollowed {
		writeError(w, http.StatusBadRequest, "active",
			"a construct the chain runs through cannot be switched off: a cell is "+
				"downstream of the selection or it is not, and hiding this row would "+
				"leave the chain unexplained rather than shorter")
		return
	}

	c, err := s.store.SetConstructActive(r.Context(), pid, code, req.Active)
	if err != nil {
		s.writeStoreError(w, r, "SetConstructActive", err)
		return
	}
	writeJSON(w, http.StatusOK, constructToDTO(c))
}

// --- settings --------------------------------------------------------------

func (s *Server) handleListSettings(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	rows, err := s.store.ListSettings(r.Context(), pid)
	if err != nil {
		s.writeStoreError(w, r, "ListSettings", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": settingsToDTO(rows)})
}

func (s *Server) handleUpdateSetting(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}

	var req settingUpdateRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "body", err.Error())
		return
	}
	key := r.PathValue("key")
	if errs := domain.ValidateSettingValue(key, req.ValueInt); !errs.OK() {
		writeFieldErrors(w, http.StatusBadRequest, errs)
		return
	}

	setting, err := s.store.UpdateSetting(r.Context(), pid, key, req.ValueInt)
	if err != nil {
		s.writeStoreError(w, r, "UpdateSetting", err)
		return
	}
	writeJSON(w, http.StatusOK, settingToDTO(setting))
}

// --- tracing ---------------------------------------------------------------

// traced is everything one run produces, kept together so the preview handler
// and the save handler cannot compute it two different ways.
type traced struct {
	graph  domain.Graph
	report domain.Report
	text   domain.TextReport
	corpus domain.ConstructSet
	sheets []string
}

// runTrace reads the corpus and the settings out of the store, reads the
// workbook and answers the question. It writes the response itself on any
// failure and reports whether the caller may carry on.
func (s *Server) runTrace(w http.ResponseWriter, r *http.Request, pid int64,
	workbookName string, data []byte, selection string) (traced, bool) {

	name, errs := validateWorkbookName(workbookName)
	if !errs.OK() {
		writeFieldErrors(w, http.StatusBadRequest, errs)
		return traced{}, false
	}

	rows, err := s.store.ListConstructs(r.Context(), pid, true)
	if err != nil {
		s.writeStoreError(w, r, "ListConstructs", err)
		return traced{}, false
	}
	corpus := domain.NewConstructSet(rows)

	settingRows, err := s.store.ListSettings(r.Context(), pid)
	if err != nil {
		s.writeStoreError(w, r, "ListSettings", err)
		return traced{}, false
	}
	settings := domain.TraceSettingsFrom(settingRows)

	graph, err := domain.ParseWorkbook(data, settings)
	if err != nil {
		writeError(w, http.StatusBadRequest, "workbookBase64", err.Error())
		return traced{}, false
	}

	sel, selErrs := domain.ParseSelection(selection, graph)
	if !selErrs.OK() {
		// A workbook that was never read cannot have a sheet named in it, so the
		// reason a selection did not resolve would be misleading. Say the real
		// one instead.
		if graph.TooLarge {
			writeError(w, http.StatusBadRequest, "workbookBase64",
				"the workbook is larger than the limit and was not read, so nothing in it can be traced")
			return traced{}, false
		}
		writeFieldErrors(w, http.StatusBadRequest, selErrs)
		return traced{}, false
	}

	rep := domain.TraceDownstream(graph, sel, corpus, settings)
	rep.WorkbookName = name

	sheets := make([]string, 0, len(graph.Sheets))
	for _, sh := range graph.Sheets {
		sheets = append(sheets, sh.Name)
	}
	return traced{
		graph:  graph,
		report: rep,
		text:   domain.NewTextReport(rep, graph, corpus),
		corpus: corpus,
		sheets: sheets,
	}, true
}

func (s *Server) handleTracePreview(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	var req tracePreviewRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "body", err.Error())
		return
	}
	data, errs := decodeWorkbook("workbookBase64", req.WorkbookBase64)
	if !errs.OK() {
		writeFieldErrors(w, http.StatusBadRequest, errs)
		return
	}
	run, ok := s.runTrace(w, r, pid, req.WorkbookName, data, req.Selection)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, reportToDTO(run.text, run.sheets))
}

// handleRetrace asks the same question of a workbook that is already saved,
// with different cells selected, and keeps nothing.
//
// It exists because the workbook is already on this machine: the interface has
// no business sending a copy back to the machine it came from, and asking a
// reader to find the file again to ask a second question about it would be
// asking them to do the app's job.
func (s *Server) handleRetrace(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id", "the trace id must be a positive whole number")
		return
	}
	var req retraceRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "body", err.Error())
		return
	}
	source, err := s.store.GetTrace(r.Context(), pid, id)
	if err != nil {
		s.writeStoreError(w, r, "GetTrace", err)
		return
	}
	run, ok := s.runTrace(w, r, pid, source.WorkbookName, source.Workbook, req.Selection)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, reportToDTO(run.text, run.sheets))
}

func (s *Server) handleListTraces(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	limit := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, convErr := strconv.Atoi(raw)
		if convErr != nil || n < 0 {
			writeError(w, http.StatusBadRequest, "limit", "limit must be a whole number that is not negative")
			return
		}
		limit = n
	}

	rows, err := s.store.ListTraces(r.Context(), pid, limit)
	if err != nil {
		s.writeStoreError(w, r, "ListTraces", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"traces": tracesToDTO(rows)})
}

func (s *Server) handleGetTrace(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id", "the trace id must be a positive whole number")
		return
	}
	tr, err := s.store.GetTrace(r.Context(), pid, id)
	if err != nil {
		s.writeStoreError(w, r, "GetTrace", err)
		return
	}
	writeJSON(w, http.StatusOK, traceToDTO(tr))
}

func (s *Server) handleCreateTrace(w http.ResponseWriter, r *http.Request) {
	pid, err := profileID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "X-Profile-Id", err.Error())
		return
	}
	var req createTraceRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "body", err.Error())
		return
	}

	tracedOn, dateErr := domain.ParseDate(strings.TrimSpace(req.TracedOn))
	if dateErr != nil {
		writeError(w, http.StatusBadRequest, "tracedOn", dateErr.Error())
		return
	}
	// Two ways in, and exactly one of them per request.
	var (
		data         []byte
		workbookName = strings.TrimSpace(req.WorkbookName)
	)
	switch {
	case req.FromTraceID > 0 && strings.TrimSpace(req.WorkbookBase64) != "":
		writeError(w, http.StatusBadRequest, "fromTraceId",
			"send a workbook or name a saved trace to take one from, not both")
		return
	case req.FromTraceID > 0:
		source, srcErr := s.store.GetTrace(r.Context(), pid, req.FromTraceID)
		if srcErr != nil {
			s.writeStoreError(w, r, "GetTrace", srcErr)
			return
		}
		data = source.Workbook
		if workbookName == "" {
			workbookName = source.WorkbookName
		}
	default:
		var errs domain.FieldErrors
		data, errs = decodeWorkbook("workbookBase64", req.WorkbookBase64)
		if !errs.OK() {
			writeFieldErrors(w, http.StatusBadRequest, errs)
			return
		}
	}

	in := domain.TraceInput{
		Reference:     strings.TrimSpace(req.Reference),
		Title:         strings.TrimSpace(req.Title),
		WorkbookName:  workbookName,
		TracedOn:      tracedOn,
		SelectionText: strings.TrimSpace(req.Selection),
		Workbook:      data,
	}
	if errs := in.Validate(); !errs.OK() {
		writeFieldErrors(w, http.StatusBadRequest, errs)
		return
	}

	run, ok := s.runTrace(w, r, pid, workbookName, data, req.Selection)
	if !ok {
		return
	}
	if run.report.TooLarge {
		writeError(w, http.StatusBadRequest, "workbookBase64",
			"the workbook was not read, so there is no trace to keep")
		return
	}
	if run.report.Truncated {
		writeError(w, http.StatusBadRequest, "selection",
			"this trace stops at the findings limit, so it is not the whole list and is not kept; "+
				"narrow the selection or raise the limit")
		return
	}

	findings := domain.FlattenReport(run.report, run.graph, run.corpus)
	saved, err := s.store.CreateTrace(r.Context(), pid, in, run.report, findings)
	if err != nil {
		s.writeStoreError(w, r, "CreateTrace", err)
		return
	}
	writeJSON(w, http.StatusCreated, traceToDTO(saved))
}
