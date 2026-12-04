package httpserver

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func mountSeriesRoutes(mux *http.ServeMux, service ResultsService) {
	api := seriesAPI{service: service}
	mux.HandleFunc("/api/series", api.serve)
	mux.HandleFunc("/api/series/", api.serve)
}

type seriesAPI struct{ service ResultsService }

func (api seriesAPI) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET, OPTIONS")
		writeScenarioError(w, http.StatusMethodNotAllowed, "method is not allowed")
		return
	}
	store := (resultsAPI{service: api.service}).readyStore(w)
	if store == nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if r.URL.Path == "/api/series" {
		if !knownQueryParameters(r.URL.Query()) {
			writeScenarioError(w, 400, "Invalid series query.")
			return
		}
		series, err := store.SeriesList(ctx)
		if err != nil {
			writeResultError(w, err)
			return
		}
		writeScenarioJSON(w, 200, map[string]any{"series": series})
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.EscapedPath(), "/api/series/"), "/")
	if len(parts) > 2 || parts[0] == "" {
		writeScenarioError(w, 404, "Series route was not found.")
		return
	}
	id, err := url.PathUnescape(parts[0])
	if err != nil || len(id) > 128 || strings.TrimSpace(id) == "" {
		writeScenarioError(w, 400, "Invalid series ID.")
		return
	}
	if len(parts) == 1 {
		if !knownQueryParameters(r.URL.Query()) {
			writeScenarioError(w, 400, "Invalid series query.")
			return
		}
		series, err := store.GetSeries(ctx, id)
		if err != nil {
			writeResultError(w, err)
			return
		}
		writeScenarioJSON(w, 200, series)
		return
	}
	if parts[1] != "comparison" {
		writeScenarioError(w, 404, "Series route was not found.")
		return
	}
	if !knownQueryParameters(r.URL.Query(), "phase", "fromNanoseconds", "toNanoseconds") {
		writeScenarioError(w, 400, "Invalid series comparison query.")
		return
	}
	query, err := readPercentileQuery(r.URL.Query())
	if err != nil {
		writeResultError(w, err)
		return
	}
	report, err := store.CompareSeries(ctx, id, query)
	if err != nil {
		writeResultError(w, err)
		return
	}
	writeScenarioJSON(w, 200, report)
}
