package models

import (
	"encoding/json"
)

// MarshalJSON keeps disabled activity out of existing scalar-only reports.
func (config StreamConfig) MarshalJSON() ([]byte, error) {
	type streamFields StreamConfig
	var activity *SourceActivityConfig
	if config.Activity != (SourceActivityConfig{}) {
		copy := config.Activity
		activity = &copy
	}
	return json.Marshal(struct {
		streamFields
		Activity *SourceActivityConfig `json:"activity,omitempty"`
	}{streamFields: streamFields(config), Activity: activity})
}
