package storage_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"load-balancer/http/contract"
	httpserver "load-balancer/http/server"
	"load-balancer/internal/experiment/scenario/compilation"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
)

type resultHTTPService struct{ store *storage.Store }

func (service resultHTTPService) Defaults() scenariomodels.Scenario { return scenariomodels.Scenario{} }
func (service resultHTTPService) StartScenario(context.Context, scenariomodels.Scenario, *compilation.Compiled) (contract.RunReceipt, error) {
	return contract.RunReceipt{}, httpserver.ErrServiceClosed
}
func (service resultHTTPService) CurrentRun() *contract.RunRecord { return nil }
func (service resultHTTPService) ResultStore() *storage.Store     { return service.store }
func (service resultHTTPService) RecordingProgress(string) (recording.Progress, bool) {
	return recording.Progress{}, false
}

func TestResultsHTTPReadsFinalizedQueriesAndDeletesCascadingHistory(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	id, err := store.CreateRun(ctx, resultMetadata("http-result"))
	if err != nil {
		t.Fatal(err)
	}
	zero := int64(0)
	if _, err := store.WriteRecords(ctx, id, []metrics.Record{
		metricSample(1, "backend", 0, "1", "0", "1"),
		metricSample(2, "backend", 1, "3", "0", "2"),
		{Transfer: &metrics.TransferMeasurement{
			TransferID: "client", ClientID: "client", Outcome: "inProgress",
			TransferStartedAtNanoseconds: &zero, HandshakeCompletedAtNanoseconds: &zero,
			HandshakeDurationNanoseconds: &zero,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	hub := httpserver.NewHub(func(contract.Envelope, func(contract.CommandResultFrame)) error { return nil })
	handler := httpserver.NewServer(hub, "", resultHTTPService{store: store}).Handler
	request := func(method, path string, expected int, target any) {
		t.Helper()
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(method, path, nil))
		if response.Code != expected {
			t.Fatalf("%s %s = %d %s", method, path, response.Code, response.Body.String())
		}
		if target != nil {
			if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
				t.Fatal(err)
			}
		}
	}
	request(http.MethodGet, "/api/results/http-result", http.StatusConflict, nil)
	if err := store.FinalizeRun(ctx, id, finalResult()); err != nil {
		t.Fatal(err)
	}
	var list struct {
		Runs []storage.RunRow `json:"runs"`
	}
	request(http.MethodGet, "/api/results", http.StatusOK, &list)
	if len(list.Runs) != 1 || string(list.Runs[0].ScenarioConfig) != "null" ||
		string(list.Runs[0].MetricsConfig) != "null" || string(list.Runs[0].ExecutionContext) != "null" {
		t.Fatalf("list eagerly loaded full configuration: %+v", list.Runs)
	}
	var detail storage.RunRow
	request(http.MethodGet, "/api/results/http-result", http.StatusOK, &detail)
	if detail.ScenarioConfig == nil || detail.MetricsConfig == nil || detail.ExecutionStatus != "failed" || detail.PersistenceStatus != "success" {
		t.Fatalf("detail did not load failed-execution success: %+v", detail)
	}
	var progress recording.Progress
	request(http.MethodGet, "/api/results/http-result/progress", http.StatusOK, &progress)
	if progress.Status != "success" || progress.SavedSamples != 3 {
		t.Fatalf("database progress fallback = %+v", progress)
	}
	var history storage.MetricHistory
	request(http.MethodGet, "/api/results/http-result/metrics?endpointKind=backend&endpointId=backend&field=txBytes", http.StatusOK, &history)
	if len(history.Points) != 2 || history.Points[1].Value != "3" {
		t.Fatalf("HTTP metric query = %+v", history)
	}
	var percentiles storage.PercentileSummary
	request(http.MethodGet, "/api/results/http-result/percentiles?phase=handshake", http.StatusOK, &percentiles)
	if percentiles.Count != 1 || percentiles.P95 == nil || *percentiles.P95 != "0" {
		t.Fatalf("HTTP percentile query = %+v", percentiles)
	}
	request(http.MethodDelete, "/api/results/http-result", http.StatusNoContent, nil)
	request(http.MethodGet, "/api/results/http-result", http.StatusNotFound, nil)
	connection := storageTestConnection(t, databaseURL)
	var children int
	if err := connection.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM metric_samples WHERE run_db_id = $1) +
			(SELECT count(*) FROM transfer_measurements WHERE run_db_id = $1)`, id,
	).Scan(&children); err != nil || children != 0 {
		t.Fatalf("HTTP delete left %d history rows: %v", children, err)
	}
}
