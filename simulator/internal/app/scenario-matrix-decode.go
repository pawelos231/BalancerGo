package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"load-balancer/internal/results/storage"
)

type seriesPlan struct {
	SeriesPlanVersion     int      `json:"seriesPlanVersion"`
	Scenarios             []string `json:"scenarios"`
	Algorithms            []string `json:"algorithms,omitempty"`
	WeightPolicies        []string `json:"weightPolicies,omitempty"`
	PayloadBytesPerClient []int    `json:"payloadBytesPerClient,omitempty"`
	Seeds                 []string `json:"seeds,omitempty"`
	Repetitions           int      `json:"repetitions,omitempty"`
}

func decodeSeriesPlan(document []byte) (seriesPlan, error) {
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.UseNumber()
	if err := uniquePlanValue(decoder, "seriesPlan"); err != nil {
		return seriesPlan{}, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return seriesPlan{}, errors.New("seriesPlan: expected one JSON object")
	}
	decoder = json.NewDecoder(bytes.NewReader(document))
	decoder.DisallowUnknownFields()
	var plan seriesPlan
	if err := decoder.Decode(&plan); err != nil {
		return seriesPlan{}, fmt.Errorf("seriesPlan: %w", err)
	}
	if plan.SeriesPlanVersion != 1 {
		return seriesPlan{}, errors.New("seriesPlanVersion must be 1")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(document, &fields); err != nil {
		return seriesPlan{}, err
	}
	for name := range fields {
		switch name {
		case "seriesPlanVersion", "scenarios", "algorithms", "weightPolicies", "payloadBytesPerClient", "seeds", "repetitions":
		default:
			return seriesPlan{}, fmt.Errorf("seriesPlan: unknown field %q", name)
		}
	}
	if len(plan.Scenarios) == 0 {
		return seriesPlan{}, errors.New("seriesPlan.scenarios must contain at least one path")
	}
	for _, dimension := range []struct {
		name string
		size int
	}{
		{"algorithms", len(plan.Algorithms)},
		{"weightPolicies", len(plan.WeightPolicies)},
		{"payloadBytesPerClient", len(plan.PayloadBytesPerClient)},
		{"seeds", len(plan.Seeds)},
	} {
		if _, supplied := fields[dimension.name]; supplied && dimension.size == 0 {
			return seriesPlan{}, fmt.Errorf("seriesPlan.%s must be a nonempty array", dimension.name)
		}
	}
	if _, supplied := fields["repetitions"]; !supplied {
		plan.Repetitions = 1
	}
	if plan.Repetitions < 1 || plan.Repetitions > 100 {
		return seriesPlan{}, errors.New("seriesPlan.repetitions must be from 1 through 100")
	}
	for _, dimension := range []struct {
		values []string
		name   string
	}{
		{name: "scenarios", values: plan.Scenarios},
		{name: "algorithms", values: plan.Algorithms},
		{name: "weightPolicies", values: plan.WeightPolicies},
	} {
		for _, value := range dimension.values {
			if strings.TrimSpace(value) == "" || strings.TrimSpace(value) != value {
				return seriesPlan{}, fmt.Errorf("seriesPlan.%s contains an empty or padded value", dimension.name)
			}
		}
	}
	for _, policy := range plan.WeightPolicies {
		if policy != "manual" && policy != "auto" {
			return seriesPlan{}, fmt.Errorf("seriesPlan.weightPolicies: unknown policy %q", policy)
		}
	}
	for _, payload := range plan.PayloadBytesPerClient {
		if payload < 0 {
			return seriesPlan{}, errors.New("seriesPlan.payloadBytesPerClient must contain nonnegative integers")
		}
	}
	if raw, supplied := fields["payloadBytesPerClient"]; supplied {
		var items []json.RawMessage
		_ = json.Unmarshal(raw, &items)
		for _, item := range items {
			if bytes.Equal(bytes.TrimSpace(item), []byte("null")) {
				return seriesPlan{}, errors.New("seriesPlan.payloadBytesPerClient must contain integers, not null")
			}
		}
	}
	for _, text := range plan.Seeds {
		seed, err := strconv.ParseInt(text, 10, 64)
		if err != nil || strconv.FormatInt(seed, 10) != text {
			return seriesPlan{}, errors.New("seriesPlan.seeds must contain canonical signed int64 decimal strings")
		}
	}
	count := len(plan.Scenarios)
	for _, size := range []int{
		max(1, len(plan.Algorithms)),
		max(1, len(plan.WeightPolicies)),
		max(1, len(plan.PayloadBytesPerClient)),
		max(1, len(plan.Seeds)),
		plan.Repetitions,
	} {
		if count > storage.MaxSeriesAttempts/size {
			return seriesPlan{}, fmt.Errorf("seriesPlan exceeds the %d-attempt limit", storage.MaxSeriesAttempts)
		}
		count *= size
	}
	return plan, nil
}

func uniquePlanValue(decoder *json.Decoder, path string) error {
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
			if err := uniquePlanValue(decoder, path+"."+name); err != nil {
				return err
			}
		}
	} else {
		for decoder.More() {
			if err := uniquePlanValue(decoder, path+"[]"); err != nil {
				return err
			}
		}
	}
	_, err = decoder.Token()
	return err
}
