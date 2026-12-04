package httpserver

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
)

type resultServiceStub struct {
	scenarioServiceStub
	progress recording.Progress
}

func (service *resultServiceStub) ResultStore() *storage.Store { return nil }
func (service *resultServiceStub) RecordingProgress(runID string) (recording.Progress, bool) {
	return service.progress, service.progress.RunID == runID
}

func TestResultsProgressStaysAvailableWithoutDatabase(t *testing.T) {
	service := &resultServiceStub{progress: recording.Progress{RunID: "run-1", Status: "saving", SavedSamples: 9_007_199_254_740_993}}
	handler := scenarioHTTPHandler(service)
	progress := requestScenarioAPI(handler, http.MethodGet, "/api/results/run-1/progress", "", nil)
	if progress.Code != http.StatusOK || progress.Body.String() == "" {
		t.Fatalf("progress unavailable during database outage: %d %s", progress.Code, progress.Body.String())
	}
	if got := progress.Body.String(); !strings.Contains(got, `"savedSamples":"9007199254740993"`) {
		t.Fatalf("progress counter lost precision: %s", got)
	}
	list := requestScenarioAPI(handler, http.MethodGet, "/api/results", "", nil)
	if list.Code != http.StatusServiceUnavailable {
		t.Fatalf("missing database list status = %d", list.Code)
	}
	preflight := httptest.NewRecorder()
	handler.ServeHTTP(preflight, httptest.NewRequest(http.MethodOptions, "/api/results/run-1", nil))
	if preflight.Code != http.StatusNoContent || preflight.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("Results API preflight failed")
	}
}

func TestResultQueryParametersKeepExactTimesAndRejectAmbiguity(t *testing.T) {
	query, err := readMetricQuery(url.Values{
		"endpointKind": {"client"}, "field": {"confirmedPayloadBytes"},
		"fromNanoseconds": {"9007199254740993"}, "maxPoints": {"20000"},
	})
	if err != nil || query.FromNanoseconds != 9_007_199_254_740_993 || query.MaxPoints != 20_000 {
		t.Fatalf("exact query parsing = %+v, %v", query, err)
	}
	for _, values := range []url.Values{
		{"fromNanoseconds": {"1.5"}}, {"toNanoseconds": {"9223372036854775808"}},
		{"field": {"txBytes", "rxBytes"}}, {"rawHistory": {"true"}}, {"maxPoints": {"-1"}},
	} {
		if _, err := readMetricQuery(values); !errors.Is(err, storage.ErrInvalid) {
			t.Fatalf("invalid query accepted: %+v, %v", values, err)
		}
	}
}
