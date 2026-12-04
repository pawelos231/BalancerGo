package models

// LoadThresholdConfig supplies optional pressure boundaries and consecutive sample counts.
// Null fields use defaults; an explicit zero remains a declared value to validate.
type LoadThresholdConfig struct {
	High          *float64 `json:"high,omitempty"`
	Low           *float64 `json:"low,omitempty"`
	HighSamples   *int     `json:"highSamples,omitempty"`
	LowSamples    *int     `json:"lowSamples,omitempty"`
	ReducedFactor *float64 `json:"reducedFactor,omitempty"`
}
