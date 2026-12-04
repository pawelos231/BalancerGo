package httpserver_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	httpserver "load-balancer/http/server"
	"load-balancer/internal/results/metrics"
)

// Recording preferences can be checked while no simulation is configured.
func TestMetricsConfigurationRoutes(t *testing.T) {
	server := httpserver.NewServer(httpserver.NewHub(nil), "")
	defaults := httptest.NewRecorder()
	server.Handler.ServeHTTP(defaults, httptest.NewRequest(http.MethodGet, "/api/metrics/defaults", nil))
	if defaults.Code != http.StatusOK {
		t.Fatalf("defaults HTTP status = %d", defaults.Code)
	}
	config, err := metrics.Decode(defaults.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if config.History.Clients != nil {
		t.Fatal("default recording must not collect every individual client")
	}

	// The same JSON can be validated without creating a model or database row.
	validated := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/metrics/validate", bytes.NewReader(defaults.Body.Bytes()))
	server.Handler.ServeHTTP(validated, request)
	if validated.Code != http.StatusOK {
		t.Fatalf("validation failed: %s", validated.Body.String())
	}

	// A backend-only field cannot silently become an unavailable client field.
	config.History.Clients = &metrics.Section{EveryVirtualSeconds: 1, Fields: []string{"baseWeight"}}
	invalid, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	rejected := httptest.NewRecorder()
	server.Handler.ServeHTTP(rejected, httptest.NewRequest(http.MethodPost, "/api/metrics/validate", bytes.NewReader(invalid)))
	if rejected.Code != http.StatusBadRequest {
		t.Fatalf("invalid endpoint field HTTP status = %d", rejected.Code)
	}
}
