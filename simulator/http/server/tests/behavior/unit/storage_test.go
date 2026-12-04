package httpserver_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"load-balancer/http/contract"
	httpserver "load-balancer/http/server"
	"load-balancer/internal/experiment/scenario/compilation"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// The HTTP test service supplies prepared status data; it never opens a database.
type storageService struct {
	status contract.StorageStatus
}

func (service storageService) StorageStatus() contract.StorageStatus {
	return service.status
}

func (storageService) Defaults() scenariomodels.Scenario {
	return scenariomodels.Scenario{}
}

func (storageService) CurrentRun() *contract.RunRecord {
	return nil
}

func (storageService) StartScenario(
	context.Context,
	scenariomodels.Scenario,
	*compilation.Compiled,
) (contract.RunReceipt, error) {
	return contract.RunReceipt{}, nil
}

// An unavailable database returns 503, while HTTP liveness stays successful.
func TestStorageStatusIsSeparateFromHTTPLiveness(t *testing.T) {
	cases := []struct {
		name     string
		status   contract.StorageStatus
		wantCode int
	}{
		{
			name:     "no database configured",
			status:   contract.StorageStatus{Status: "disabled"},
			wantCode: http.StatusOK,
		},
		{
			name: "database or migrations unavailable",
			status: contract.StorageStatus{
				Status:  "unavailable",
				Message: "PostgreSQL is unavailable",
			},
			wantCode: http.StatusServiceUnavailable,
		},
		{
			name: "migrations ready",
			status: contract.StorageStatus{
				Status:        "ready",
				SchemaVersion: 1,
			},
			wantCode: http.StatusOK,
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			service := storageService{status: test.status}
			server := httpserver.NewServer(httpserver.NewHub(nil), "", service)

			// Storage failures must not make the application healthcheck fail.
			health := httptest.NewRecorder()
			server.Handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
			if health.Code != http.StatusNoContent {
				t.Fatalf("HTTP liveness = %d, want 204", health.Code)
			}

			response := httptest.NewRecorder()
			server.Handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/storage/status", nil))
			if response.Code != test.wantCode {
				t.Fatalf("storage HTTP code = %d, want %d", response.Code, test.wantCode)
			}

			var got contract.StorageStatus
			if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got != test.status {
				t.Fatalf("storage status = %+v, want %+v", got, test.status)
			}
			if response.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("storage availability must not be cached by the browser")
			}
		})
	}
}
