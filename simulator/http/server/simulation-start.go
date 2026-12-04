package httpserver

import (
	"bytes"
	"encoding/json"
	"fmt"

	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/results/metrics"
)

// DecodeSimulationStartDocument accepts a native scenario or the recording
// envelope {scenario,metricsConfig}. Native scenario bytes reach their strict
// codec unchanged, preserving exact integers and duplicate-key diagnostics.
func DecodeSimulationStartDocument(document []byte) (scenariomodels.Scenario, metrics.Config, error) {
	config := metrics.DefaultConfig()
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(document, &probe); err != nil {
		return scenariomodels.Scenario{}, config, err
	}
	if _, wrapped := probe["scenario"]; !wrapped {
		definition, err := scenario.DecodeDocument(document)
		return definition, config, err
	}
	for name := range probe {
		if name != "scenario" && name != "metricsConfig" {
			return scenariomodels.Scenario{}, config, fmt.Errorf("simulation: unknown field %q", name)
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.UseNumber()
	if err := uniqueJSONValue(decoder, "simulation"); err != nil {
		return scenariomodels.Scenario{}, config, err
	}
	// The checked raw map preserves exact key spelling and scenario bytes.
	if rawConfig, supplied := probe["metricsConfig"]; supplied {
		var err error
		config, err = metrics.Decode(rawConfig)
		if err != nil {
			return scenariomodels.Scenario{}, config, err
		}
	}
	definition, err := scenario.DecodeDocument(probe["scenario"])
	return definition, config, err
}

func uniqueJSONValue(decoder *json.Decoder, path string) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	opening, container := token.(json.Delim)
	if !container {
		return nil
	}
	if opening == '{' {
		seen := make(map[string]bool)
		for decoder.More() {
			key, err := decoder.Token()
			if err != nil {
				return err
			}
			name := key.(string)
			if seen[name] {
				return fmt.Errorf("%s.%s: duplicate field", path, name)
			}
			seen[name] = true
			if err := uniqueJSONValue(decoder, path+"."+name); err != nil {
				return err
			}
		}
	} else {
		for decoder.More() {
			if err := uniqueJSONValue(decoder, path+"[]"); err != nil {
				return err
			}
		}
	}
	_, err = decoder.Token()
	return err
}
