package httpserver

import (
	"encoding/json"
	"net/http"
	"testing"

	"load-balancer/internal/results/metrics"
)

func TestSimulationStartEnvelopeRetainsScenarioCodecAndMetricsValidation(t *testing.T) {
	definition := scenarioHTTPDefinition()
	document := encodedHTTPScenario(t, definition)
	config := metrics.DefaultConfig()
	config.History.Clients = &metrics.Section{
		EveryVirtualSeconds: 0.01,
		Fields:              []string{"confirmedPayloadBytes"},
	}
	wrapped, err := json.Marshal(map[string]any{"scenario": json.RawMessage(document), "metricsConfig": config})
	if err != nil {
		t.Fatal(err)
	}
	decoded, recording, err := DecodeSimulationStartDocument(wrapped)
	if err != nil || decoded.Fixed.Execution.Seed != definition.Fixed.Execution.Seed || recording.History.Clients == nil {
		t.Fatalf("wrapped start = %+v, %+v, %v", decoded, recording, err)
	}
	_, defaults, err := DecodeSimulationStartDocument(document)
	if err != nil || defaults.Limits != metrics.DefaultConfig().Limits {
		t.Fatalf("native start lost default recording config: %+v, %v", defaults, err)
	}
	for _, invalid := range [][]byte{
		[]byte(`{"scenario":` + string(document) + `,"scenario":` + string(document) + `}`),
		[]byte(`{"scenario":` + string(document) + `,"metricsConfig":{"limits":{"maxHistorySamples":1,"maxHistorySamples":2}}}`),
		[]byte(`{"scenario":` + string(document) + `,"metricsConfig":{"bufferMiB":16}}`),
		[]byte(`{"scenario":` + string(document) + `,"unknown":true}`),
		[]byte(`{"scenario":` + string(document) + `,"Scenario":` + string(document) + `}`),
		[]byte(`{"scenario":` + string(document) + `,"MetricsConfig":{}}`),
		[]byte(`{"scenario":{"scenarioVersion":2,"fixed":{"execution":{"seed":17,"seed":18}}}}`),
	} {
		if _, _, err := DecodeSimulationStartDocument(invalid); err == nil {
			t.Fatalf("invalid wrapped start was accepted: %s", invalid)
		}
	}
	service := &scenarioServiceStub{definition: definition}
	response := requestScenarioAPI(scenarioHTTPHandler(service), http.MethodPost, "/api/simulations", "application/json", wrapped)
	if response.Code != http.StatusAccepted || service.startCalls != 1 {
		t.Fatalf("wrapped HTTP start = %d %s", response.Code, response.Body.String())
	}
}

func TestSimulationStartRejectsUnknownRecordingSelectorsBeforeAdmission(t *testing.T) {
	definition := scenarioHTTPDefinition()
	for _, test := range []struct {
		name string
		edit func(*metrics.Config)
	}{
		{
			name: "backend",
			edit: func(config *metrics.Config) {
				config.History.Backends.Select = &metrics.Selection{IDs: []string{"unknown"}}
			},
		},
		{
			name: "group",
			edit: func(config *metrics.Config) {
				config.History.Clients = &metrics.Section{
					EveryVirtualSeconds: 1,
					Fields:              []string{"confirmedPayloadBytes"},
					Select:              &metrics.Selection{Groups: []string{"unknown"}},
				}
			},
		},
		{
			name: "client",
			edit: func(config *metrics.Config) {
				config.History.Clients = &metrics.Section{
					EveryVirtualSeconds: 1,
					Fields:              []string{"confirmedPayloadBytes"},
					Select:              &metrics.Selection{IDs: []string{"client/first/3"}},
				}
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := metrics.DefaultConfig()
			test.edit(&config)
			body, err := json.Marshal(map[string]any{"scenario": json.RawMessage(encodedHTTPScenario(t, definition)), "metricsConfig": config})
			if err != nil {
				t.Fatal(err)
			}
			service := &scenarioServiceStub{definition: definition}
			response := requestScenarioAPI(scenarioHTTPHandler(service), http.MethodPost, "/api/simulations", "application/json", body)
			if response.Code != http.StatusUnprocessableEntity || service.startCalls != 0 {
				t.Fatalf("invalid recording selection reached admission: %d %s, calls=%d", response.Code, response.Body.String(), service.startCalls)
			}
		})
	}
}
