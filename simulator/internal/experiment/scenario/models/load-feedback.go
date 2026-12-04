package models

// LoadFeedbackConfig supplies optional pressure target, smoothing and minimum factor settings.
// Null fields use defaults; explicit zero remains a declared value to validate.
type LoadFeedbackConfig struct {
	TargetPressure *float64 `json:"targetPressure,omitempty"`
	Smoothing      *float64 `json:"smoothing,omitempty"`
	MinimumFactor  *float64 `json:"minimumFactor,omitempty"`
}
