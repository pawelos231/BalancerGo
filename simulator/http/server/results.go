package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
)

// ResultsService supplies a detached I/O repository and cached worker progress.
// None of these operations read the live simulation world.
type ResultsService interface {
	ResultStore() *storage.Store
	RecordingProgress(string) (recording.Progress, bool)
}

func mountResultsRoutes(mux *http.ServeMux, service ResultsService) {
	api := resultsAPI{service: service}
	mux.HandleFunc("/api/results", api.serve)
	mux.HandleFunc("/api/results/", api.serve)
}

type resultsAPI struct{ service ResultsService }

func (api resultsAPI) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodDelete {
		w.Header().Set("Allow", "GET, DELETE, OPTIONS")
		writeScenarioError(w, http.StatusMethodNotAllowed, "method is not allowed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if r.URL.Path == "/api/results" {
		if r.Method != http.MethodGet {
			writeScenarioError(w, http.StatusMethodNotAllowed, "method is not allowed")
			return
		}
		api.list(ctx, w, r)
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.EscapedPath(), "/api/results/"), "/")
	if len(parts) > 2 || parts[0] == "" {
		writeScenarioError(w, http.StatusNotFound, "result route was not found")
		return
	}
	runID, err := url.PathUnescape(parts[0])
	if err != nil || strings.TrimSpace(runID) == "" || len(runID) > 128 {
		writeScenarioError(w, http.StatusBadRequest, "invalid result run ID")
		return
	}
	operation := ""
	if len(parts) == 2 {
		operation = parts[1]
	}
	if operation == "progress" && r.Method == http.MethodGet {
		if progress, exists := api.service.RecordingProgress(runID); exists {
			writeScenarioJSON(w, http.StatusOK, progress)
			return
		}
	}
	store := api.readyStore(w)
	if store == nil {
		return
	}
	var run storage.RunRow
	if operation == "" && r.Method == http.MethodGet {
		run, err = store.FindRun(ctx, runID)
	} else {
		run, err = store.FindRunHeader(ctx, runID)
	}
	if err != nil {
		writeResultError(w, err)
		return
	}
	if operation == "progress" && r.Method == http.MethodGet {
		writeScenarioJSON(w, http.StatusOK, recording.Progress{
			RunID: run.RunID, Status: run.PersistenceStatus,
			SavedSamples: run.SavedSamples, SavedPayloadBytes: run.SavedPayloadBytes,
		})
		return
	}
	if run.PersistenceStatus != "success" {
		writeResultError(w, storage.ErrNotFinalized)
		return
	}
	if r.Method == http.MethodDelete {
		if operation != "" {
			writeScenarioError(w, http.StatusMethodNotAllowed, "method is not allowed")
			return
		}
		if _, err := store.DeleteRun(ctx, run.ID); err != nil {
			writeResultError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	switch operation {
	case "":
		writeScenarioJSON(w, http.StatusOK, run)
	case "metrics":
		query, err := readMetricQuery(r.URL.Query())
		if err != nil {
			writeResultError(w, err)
			return
		}
		history, err := store.QueryMetric(ctx, run.ID, query)
		if err != nil {
			writeResultError(w, err)
			return
		}
		writeScenarioJSON(w, http.StatusOK, history)
	case "percentiles":
		query, err := readPercentileQuery(r.URL.Query())
		if err != nil {
			writeResultError(w, err)
			return
		}
		result, err := store.QueryPercentiles(ctx, run.ID, query)
		if err != nil {
			writeResultError(w, err)
			return
		}
		writeScenarioJSON(w, http.StatusOK, result)
	default:
		writeScenarioError(w, http.StatusNotFound, "result route was not found")
	}
}

func (api resultsAPI) readyStore(w http.ResponseWriter) *storage.Store {
	store := api.service.ResultStore()
	if store == nil || store.Status().State != "ready" {
		writeResultError(w, storage.ErrUnavailable)
		return nil
	}
	return store
}

func (api resultsAPI) list(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	if !knownQueryParameters(r.URL.Query(), "limit") {
		writeResultError(w, storage.ErrInvalid)
		return
	}
	limit := 100
	if supplied := r.URL.Query().Get("limit"); supplied != "" {
		parsed, err := strconv.Atoi(supplied)
		if err != nil || parsed < 1 {
			writeResultError(w, storage.ErrInvalid)
			return
		}
		limit = parsed
	}
	store := api.readyStore(w)
	if store == nil {
		return
	}
	runs, err := store.ListRuns(ctx, limit)
	if err != nil {
		writeResultError(w, err)
		return
	}
	writeScenarioJSON(w, http.StatusOK, struct {
		Runs []storage.RunRow `json:"runs"`
	}{Runs: runs})
}

func knownQueryParameters(query url.Values, names ...string) bool {
	for name, values := range query {
		known := false
		for _, allowed := range names {
			known = known || name == allowed
		}
		if !known || len(values) != 1 {
			return false
		}
	}
	return true
}

func queryNanoseconds(query url.Values, name string) (int64, error) {
	text := query.Get(name)
	if text == "" {
		return 0, nil
	}
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil || value < 0 {
		return 0, storage.ErrInvalid
	}
	return value, nil
}

func readMetricQuery(query url.Values) (storage.MetricQuery, error) {
	if !knownQueryParameters(query, "endpointKind", "endpointId", "clientGroupId", "field", "mode", "fromNanoseconds", "toNanoseconds", "maxPoints") {
		return storage.MetricQuery{}, storage.ErrInvalid
	}
	result := storage.MetricQuery{
		EndpointKind: query.Get("endpointKind"), EndpointID: query.Get("endpointId"),
		ClientGroupID: query.Get("clientGroupId"), Field: query.Get("field"), Mode: query.Get("mode"),
	}
	var err error
	result.FromNanoseconds, err = queryNanoseconds(query, "fromNanoseconds")
	if err != nil {
		return storage.MetricQuery{}, err
	}
	result.ToNanoseconds, err = queryNanoseconds(query, "toNanoseconds")
	if err != nil {
		return storage.MetricQuery{}, err
	}
	if text := query.Get("maxPoints"); text != "" {
		result.MaxPoints, err = strconv.Atoi(text)
		if err != nil || result.MaxPoints < 1 {
			return storage.MetricQuery{}, storage.ErrInvalid
		}
	}
	return result, nil
}

func readPercentileQuery(query url.Values) (storage.PercentileQuery, error) {
	if !knownQueryParameters(query, "phase", "backendId", "clientGroupId", "clientId", "fromNanoseconds", "toNanoseconds") {
		return storage.PercentileQuery{}, storage.ErrInvalid
	}
	result := storage.PercentileQuery{
		Phase: query.Get("phase"), BackendID: query.Get("backendId"),
		ClientGroupID: query.Get("clientGroupId"), ClientID: query.Get("clientId"),
	}
	var err error
	result.FromNanoseconds, err = queryNanoseconds(query, "fromNanoseconds")
	if err != nil {
		return storage.PercentileQuery{}, err
	}
	result.ToNanoseconds, err = queryNanoseconds(query, "toNanoseconds")
	return result, err
}

func writeResultError(w http.ResponseWriter, err error) {
	status, message := http.StatusServiceUnavailable, "Result storage is temporarily unavailable."
	switch {
	case errors.Is(err, storage.ErrInvalid):
		status, message = http.StatusBadRequest, "Invalid result query."
	case errors.Is(err, storage.ErrNotFound):
		status, message = http.StatusNotFound, "The result was not found."
	case errors.Is(err, storage.ErrNotFinalized):
		status, message = http.StatusConflict, "The result is still being saved."
	}
	writeScenarioError(w, status, message)
}
