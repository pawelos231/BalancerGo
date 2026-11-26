package httpserver

import (
	"net/http"

	"load-balancer/internal/contract"
)

// StorageService exposes a cached status, without querying PostgreSQL per request.
type StorageService interface {
	StorageStatus() contract.StorageStatus
}

func mountStorageRoute(mux *http.ServeMux, service StorageService) {
	serve := func(w http.ResponseWriter, r *http.Request) {
		status := service.StorageStatus()
		code := http.StatusOK
		if status.Status == "unavailable" {
			code = http.StatusServiceUnavailable
		}

		writeScenarioJSON(w, code, status)
	}

	mux.HandleFunc("/storage/status", scenarioRoute(http.MethodGet, serve))
}
