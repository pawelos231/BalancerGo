package metrics_test

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"

	"load-balancer/internal/results/metrics"
)

func TestDefaultConfigIsValidModerateAndDetached(t *testing.T) {
	config := metrics.DefaultConfig()
	if err := metrics.Validate(config); err != nil {
		t.Fatal(err)
	}
	if config.History.Clients != nil || config.History.LoadBalancer.EveryVirtualSeconds != 1 ||
		config.History.Backends.EveryVirtualSeconds != 5 {
		t.Fatalf("unexpected default history: %+v", config.History)
	}
	if config.Limits.MaxHistorySamples != 100_000 || config.Limits.MaxHistoryPayloadMiB != 64 {
		t.Fatalf("unexpected default limits: %+v", config.Limits)
	}
	if !slices.Contains(config.History.LoadBalancer.Fields, "activeClients") {
		t.Fatal("default load balancer history must include active clients")
	}
	if slices.Contains(config.History.Backends.Fields, "activeClients") {
		t.Fatal("default backend history must not include active clients")
	}
	config.History.LoadBalancer.Fields[0] = "changed"
	config.History.Backends.Fields[0] = "changed"
	config.History.Backends.EveryVirtualSeconds = 100
	fresh := metrics.DefaultConfig()
	if fresh.History.LoadBalancer.Fields[0] != "txBytes" || fresh.History.Backends.Fields[0] != "txBytes" ||
		fresh.History.Backends.EveryVirtualSeconds != 5 {
		t.Fatal("mutating a returned default changed subsequent defaults")
	}
}

func TestDecodeRejectsUnknownPropertiesTypesAndTrailingDocuments(t *testing.T) {
	valid, err := json.Marshal(metrics.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := metrics.Decode(valid); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{
		`null`,
		`[]`,
		`{}`,
		string(valid) + `{}`,
		string(valid) + `garbage`,
		strings.Replace(string(valid), `"metricsConfigVersion":1`, `"metricsConfigVersion":2`, 1),
		strings.Replace(string(valid), `"limits":{`, `"limits":{"bufferMiB":16,`, 1),
		strings.Replace(string(valid), `"history":{`, `"history":{"unknown":{},`, 1),
		strings.Replace(string(valid), `"everyVirtualSeconds":1`, `"everyVirtualSeconds":"1"`, 1),
		strings.Replace(string(valid), `"fields":[`, `"unknown":0,"fields":[`, 1),
		strings.Replace(string(valid), `"limits":`, `"Limits":`, 1),
		strings.Replace(string(valid), `"metricsConfigVersion":1`, `"metricsConfigVersion":1,"metricsConfigVersion":1`, 1),
		strings.Replace(string(valid), `"maxHistorySamples":100000`, `"maxHistorySamples":1.5`, 1),
		strings.Replace(string(valid), `"maxHistorySamples":100000`, `"maxHistorySamples":-1`, 1),
	} {
		if _, err := metrics.Decode([]byte(input)); err == nil {
			t.Errorf("accepted invalid document: %s", input)
		}
	}
}

func TestDecodeRequiresObjectsAndRejectsNullSections(t *testing.T) {
	for _, history := range []string{
		`null`,
		`{"clients":null}`,
		`{"backends":{"select":null,"everyVirtualSeconds":1,"fields":["txBytes"]}}`,
	} {
		input := `{"limits":{"maxHistorySamples":1000,"maxHistoryPayloadMiB":1},"metricsConfigVersion":1,"history":` + history + `}`
		if _, err := metrics.Decode([]byte(input)); err == nil {
			t.Errorf("accepted null history object: %s", input)
		}
	}
	if _, err := metrics.Decode([]byte(`{"limits":{"maxHistorySamples":1000,"maxHistoryPayloadMiB":1},"metricsConfigVersion":1}`)); err == nil {
		t.Fatal("accepted missing history object")
	}
}

func TestValidationChecksLimitsFieldsAndIntervals(t *testing.T) {
	tests := []struct {
		name   string
		change func(*metrics.Config)
		path   string
	}{
		{"version", func(c *metrics.Config) { c.MetricsConfigVersion = 0 }, "metricsConfigVersion"},
		{"zero records", func(c *metrics.Config) { c.Limits.MaxHistorySamples = 0 }, "maxHistorySamples"},
		{"unsafe records", func(c *metrics.Config) { c.Limits.MaxHistorySamples = metrics.MaxHistorySamples + 1 }, "maxHistorySamples"},
		{"zero bytes", func(c *metrics.Config) { c.Limits.MaxHistoryPayloadMiB = 0 }, "maxHistoryPayloadMiB"},
		{"overflow bytes", func(c *metrics.Config) { c.Limits.MaxHistoryPayloadMiB = metrics.MaxHistoryPayloadMiB + 1 }, "maxHistoryPayloadMiB"},
		{"no fields", func(c *metrics.Config) { c.History.Backends.Fields = nil }, "backends.fields"},
		{"unknown field", func(c *metrics.Config) { c.History.Backends.Fields = []string{"uniquePayloadBytesReceived"} }, "backends.fields"},
		{"unavailable field", func(c *metrics.Config) { c.History.LoadBalancer.Fields = []string{"cwndBytes"} }, "loadBalancer.fields"},
		{
			name: "active clients on backend",
			change: func(c *metrics.Config) {
				c.History.Backends.Fields = []string{"activeClients"}
			},
			path: "backends.fields",
		},
		{"duplicate field", func(c *metrics.Config) { c.History.Backends.Fields = []string{"txBytes", "txBytes"} }, "duplicate field"},
	}
	for _, interval := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1), 0.5e-9, 1e100} {
		config := metrics.DefaultConfig()
		config.History.Backends.EveryVirtualSeconds = interval
		if err := metrics.Validate(config); err == nil || !strings.Contains(err.Error(), "everyVirtualSeconds") {
			t.Errorf("interval %v: expected interval error, got %v", interval, err)
		}
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := metrics.DefaultConfig()
			test.change(&config)
			if err := metrics.Validate(config); err == nil || !strings.Contains(err.Error(), test.path) {
				t.Fatalf("expected error containing %q, got %v", test.path, err)
			}
		})
	}
	config := metrics.DefaultConfig()
	config.Limits.MaxHistorySamples = metrics.MaxHistorySamples
	config.Limits.MaxHistoryPayloadMiB = metrics.MaxHistoryPayloadMiB
	config.History.LoadBalancer.EveryVirtualSeconds = 1e-9
	if err := metrics.Validate(config); err != nil {
		t.Fatalf("representable boundary rejected: %v", err)
	}
	config.History = metrics.History{}
	if err := metrics.Validate(config); err != nil {
		t.Fatalf("disabled endpoint history rejected: %v", err)
	}
}

func TestSelectionModesAreExclusiveAndGroupsBelongToClients(t *testing.T) {
	for _, selection := range []*metrics.Selection{
		nil,
		{All: true},
		{IDs: []string{"client-1", "client-2"}},
		{Groups: []string{"regular", "burst"}},
	} {
		config := metrics.DefaultConfig()
		config.History.Clients = &metrics.Section{
			Select: selection, EveryVirtualSeconds: 0.1, Fields: []string{"confirmedPayloadBytes"},
		}
		if err := metrics.Validate(config); err != nil {
			t.Errorf("valid selection %+v: %v", selection, err)
		}
	}
	for _, selection := range []*metrics.Selection{
		{},
		{All: true, IDs: []string{"client-1"}},
		{IDs: []string{"client-1"}, Groups: []string{"regular"}},
		{IDs: []string{"client-1", "client-1"}},
		{Groups: []string{"regular", "regular"}},
		{IDs: []string{" "}},
		{IDs: []string{" client-1"}},
	} {
		config := metrics.DefaultConfig()
		config.History.Clients = &metrics.Section{
			Select: selection, EveryVirtualSeconds: 1, Fields: []string{"txBytes"},
		}
		if err := metrics.Validate(config); err == nil {
			t.Errorf("accepted invalid selection %+v", selection)
		}
	}
	config := metrics.DefaultConfig()
	config.History.Backends.Select = &metrics.Selection{Groups: []string{"regular"}}
	if err := metrics.Validate(config); err == nil {
		t.Fatal("accepted a client group selection for backends")
	}
	config = metrics.DefaultConfig()
	config.History.LoadBalancer.Select = &metrics.Selection{All: true}
	if err := metrics.Validate(config); err == nil {
		t.Fatal("accepted select for the singleton load balancer")
	}
}

func TestDecodeRejectsDeclaredInactiveSelectionModes(t *testing.T) {
	config := metrics.DefaultConfig()
	config.History.Backends.Select = &metrics.Selection{IDs: []string{"backend-1"}}
	encoded, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	for _, selection := range []string{
		`{"all":false,"ids":["backend-1"]}`,
		`{"ids":["backend-1"],"groups":[]}`,
		`{"ids":["backend-1"],"unknown":true}`,
		`{"IDs":["backend-1"]}`,
	} {
		input := strings.Replace(string(encoded), `{"ids":["backend-1"]}`, selection, 1)
		if _, err := metrics.Decode([]byte(input)); err == nil {
			t.Errorf("accepted ambiguous selection %s", selection)
		}
	}
}
