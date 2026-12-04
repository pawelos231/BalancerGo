package models

import (
	"encoding/json"
	"time"
)

// CPUAvailabilityConfig alternates normal capacity and a period with fewer cores.
// For example, 10 ms available and 5 ms limited to zero cores models outside work.
type CPUAvailabilityConfig struct {
	AvailableFor        time.Duration `json:"availableForNanoseconds,omitempty"`
	AvailableForProfile string        `json:"availableForProfile,omitempty"`
	LimitedFor          time.Duration `json:"limitedForNanoseconds,omitempty"`
	LimitedForProfile   string        `json:"limitedForProfile,omitempty"`
	LimitedCores        int           `json:"limitedCores"`
}

// BackendAvailabilityConfig alternates reachable and failed periods on one host.
// A configured physical outage still wins over a randomly reachable period.
type BackendAvailabilityConfig struct {
	Group          string        `json:"group,omitempty"`
	UpFor          time.Duration `json:"upForNanoseconds,omitempty"`
	UpForProfile   string        `json:"upForProfile,omitempty"`
	DownFor        time.Duration `json:"downForNanoseconds,omitempty"`
	DownForProfile string        `json:"downForProfile,omitempty"`
}

func (config CPUAvailabilityConfig) Enabled() bool {
	return config != (CPUAvailabilityConfig{})
}

func (config BackendAvailabilityConfig) Enabled() bool {
	return config != (BackendAvailabilityConfig{})
}

// Omit disabled availability from ordinary JSON just as the exact document codec does.
func (config NormalizedHostConfig) MarshalJSON() ([]byte, error) {
	type fields NormalizedHostConfig
	var availability *CPUAvailabilityConfig
	if config.Availability.Enabled() {
		copy := config.Availability
		availability = &copy
	}
	return json.Marshal(struct {
		fields
		Availability *CPUAvailabilityConfig `json:"availability,omitempty"`
	}{fields(config), availability})
}

func (config NormalizedBackendState) MarshalJSON() ([]byte, error) {
	type fields NormalizedBackendState
	var availability *BackendAvailabilityConfig
	if config.Availability.Enabled() {
		copy := config.Availability
		availability = &copy
	}
	return json.Marshal(struct {
		fields
		Availability *BackendAvailabilityConfig `json:"availability,omitempty"`
	}{fields(config), availability})
}
