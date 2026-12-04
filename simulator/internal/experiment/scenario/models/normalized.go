package models

import (
	"time"
)

// Normalized is a checked timeline with independent, fully resolved states.
// It owns its slices and keeps client groups compact, without creating runtime objects.
type Normalized struct {
	ScenarioVersion int                   `json:"scenarioVersion"`
	Fixed           NormalizedFixedConfig `json:"fixed"`
	States          []NormalizedState     `json:"states"`

	// Reserve each group's largest declared count, including groups later removed.
	TotalClients int `json:"totalClients"`
}

// NormalizedFixedConfig holds settings shared by the entire checked timeline.
// Profiles have been applied to each state's links and are no longer needed here.
type NormalizedFixedConfig struct {
	Execution       ExecutionConfig              `json:"execution"`
	TCP             NormalizedTCPConfig          `json:"tcp"`
	BaseWeights     BaseWeightConfig             `json:"baseWeights"`
	ControlPlane    NormalizedControlPlaneConfig `json:"controlPlane"`
	HealthChecks    NormalizedHealthCheckConfig  `json:"healthChecks"`
	LoadBalancer    LoadBalancerIdentity         `json:"loadBalancer"`
	NetworkDefaults LinkConfig                   `json:"networkDefaults"`
	DefaultStream   StreamConfig                 `json:"defaultStream"`
}

// NormalizedControlPlaneConfig holds concrete policy, sampling and decision timing.
type NormalizedControlPlaneConfig struct {
	Policy           string                            `json:"policy"`
	ReportInterval   time.Duration                     `json:"reportIntervalNanoseconds"`
	DecisionClock    string                            `json:"decisionClock"`
	DecisionInterval time.Duration                     `json:"decisionIntervalNanoseconds"`
	FreshnessWindow  time.Duration                     `json:"freshnessWindowNanoseconds"`
	LatencyThreshold *NormalizedLatencyThresholdConfig `json:"latencyThreshold,omitempty"`
	LoadThreshold    *NormalizedLoadThresholdConfig    `json:"loadThreshold,omitempty"`
	LatencyFeedback  *NormalizedLatencyFeedbackConfig  `json:"latencyFeedback,omitempty"`
	LoadFeedback     *NormalizedLoadFeedbackConfig     `json:"loadFeedback,omitempty"`
}

// NormalizedLatencyThresholdConfig contains the selected policy's concrete RTT boundaries.
type NormalizedLatencyThresholdConfig struct {
	High          time.Duration `json:"highNanoseconds"`
	Low           time.Duration `json:"lowNanoseconds"`
	HighSamples   int           `json:"highSamples"`
	LowSamples    int           `json:"lowSamples"`
	ReducedFactor float64       `json:"reducedFactor"`
}

// NormalizedLoadThresholdConfig contains the selected policy's concrete pressure boundaries.
type NormalizedLoadThresholdConfig struct {
	High          float64 `json:"high"`
	Low           float64 `json:"low"`
	HighSamples   int     `json:"highSamples"`
	LowSamples    int     `json:"lowSamples"`
	ReducedFactor float64 `json:"reducedFactor"`
}

// NormalizedLatencyFeedbackConfig contains the selected policy's concrete RTT reference and smoothing.
type NormalizedLatencyFeedbackConfig struct {
	Reference     time.Duration `json:"referenceNanoseconds"`
	Smoothing     float64       `json:"smoothing"`
	MinimumFactor float64       `json:"minimumFactor"`
}

// NormalizedLoadFeedbackConfig contains the selected policy's pressure target and smoothing.
type NormalizedLoadFeedbackConfig struct {
	TargetPressure float64 `json:"targetPressure"`
	Smoothing      float64 `json:"smoothing"`
	MinimumFactor  float64 `json:"minimumFactor"`
}

// NormalizedHealthCheckConfig records the concrete virtual probe timings and streaks.
type NormalizedHealthCheckConfig struct {
	Interval         time.Duration `json:"intervalNanoseconds"`
	Timeout          time.Duration `json:"timeoutNanoseconds"`
	FailureThreshold int           `json:"failureThreshold"`
	SuccessThreshold int           `json:"successThreshold"`
}

// NormalizedState is a full configuration at At, sorted by virtual time.
// It contains settings, not queued packets, TCP state or compiled transition actions.
type NormalizedState struct {
	At           time.Duration                `json:"atNanoseconds"`
	LoadBalancer NormalizedLoadBalancerConfig `json:"loadBalancer"`
	Backends     []NormalizedBackendState     `json:"backends"`
	ClientGroups []NormalizedClientGroup      `json:"clientGroups"`

	// Sum of this state's birth budgets, not a count of active connections.
	TotalClients int `json:"totalClients"`
}

// NormalizedBackendState adds concrete availability and admission policy to a backend.
// These describe the desired state; they do not report health observed by the LB.
type NormalizedBackendState struct {
	NormalizedBackend
	Availability        BackendAvailabilityConfig  `json:"availability,omitempty"`
	PhysicalAvailable   bool                       `json:"physicalAvailable"`
	AdministrativeState BackendAdministrativeState `json:"administrativeState"`
}
