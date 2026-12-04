package httpserver

import (
	"io"
	"net/http"

	"load-balancer/internal/results/metrics"
)

// Metrics routes validate recording preferences without constructing a world.
func mountMetricsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/metrics/defaults", scenarioRoute(http.MethodGet, func(w http.ResponseWriter, r *http.Request) {
		writeScenarioJSON(w, http.StatusOK, metrics.DefaultConfig())
	}))
	mux.HandleFunc("/api/metrics/catalog", scenarioRoute(http.MethodGet, func(w http.ResponseWriter, r *http.Request) {
		catalogue := make(map[string][]metrics.Field)
		for _, kind := range []string{metrics.KindLoadBalancer, metrics.KindBackend, metrics.KindClient} {
			catalogue[kind] = metrics.FieldsForKind(kind)
		}
		writeScenarioJSON(w, http.StatusOK, catalogue)
	}))
	mux.HandleFunc("/api/metrics/validate", scenarioRoute(http.MethodPost, validateMetrics))
}

func validateMetrics(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxScenarioBytes)
	document, err := io.ReadAll(r.Body)
	if err != nil {
		writeScenarioError(w, http.StatusBadRequest, "metrics configuration is too large or unreadable")
		return
	}
	config, err := metrics.Decode(document)
	if err != nil {
		writeScenarioError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeScenarioJSON(w, http.StatusOK, config)
}
