package metrics

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// The normal JSON decoder checks scalar types. This small shape check also
// requires exact property spelling and rejects null objects, duplicate keys and
// missing root objects, which encoding/json otherwise accepts for Go structs.
func validateDocumentShape(data []byte) error {
	root, err := objectProperties(data, "metrics", []string{"limits", "metricsConfigVersion", "history"}, nil)
	if err != nil {
		return err
	}
	if _, err := objectProperties(root["limits"], "metrics.limits",
		[]string{"maxHistorySamples", "maxHistoryPayloadMiB"}, nil); err != nil {
		return err
	}
	history, err := objectProperties(root["history"], "metrics.history", nil,
		[]string{"loadBalancer", "backends", "clients"})
	if err != nil {
		return err
	}
	for _, name := range []string{"loadBalancer", "backends", "clients"} {
		data, exists := history[name]
		if !exists {
			continue
		}
		path := "metrics.history." + name
		section, err := objectProperties(data, path, []string{"everyVirtualSeconds", "fields"}, []string{"select"})
		if err != nil {
			return err
		}
		if selection, exists := section["select"]; exists {
			if _, err := objectProperties(selection, path+".select", nil, []string{"all", "ids", "groups"}); err != nil {
				return err
			}
		}
	}
	return nil
}

func objectProperties(data []byte, path string, required, optional []string) (map[string]json.RawMessage, error) {
	allowed := make(map[string]bool, len(required)+len(optional))
	for _, names := range [][]string{required, optional} {
		for _, name := range names {
			allowed[name] = true
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	opening, err := decoder.Token()
	if err != nil || opening != json.Delim('{') {
		return nil, fmt.Errorf("%s: expected a JSON object", path)
	}
	properties := make(map[string]json.RawMessage)
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return nil, fmt.Errorf("%s: invalid JSON object: %w", path, err)
		}
		name, ok := key.(string)
		if !ok || !allowed[name] {
			return nil, fmt.Errorf("%s: unknown property %q", path, key)
		}
		if _, duplicate := properties[name]; duplicate {
			return nil, fmt.Errorf("%s.%s: duplicate property", path, name)
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, fmt.Errorf("%s.%s: invalid JSON value: %w", path, name, err)
		}
		properties[name] = value
	}
	if _, err := decoder.Token(); err != nil {
		return nil, fmt.Errorf("%s: invalid JSON object: %w", path, err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("%s: expected exactly one JSON object", path)
	}
	for _, name := range required {
		if _, exists := properties[name]; !exists {
			return nil, fmt.Errorf("%s.%s: required property is missing", path, name)
		}
	}
	return properties, nil
}
