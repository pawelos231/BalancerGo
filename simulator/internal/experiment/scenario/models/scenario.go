package models

import (
	"time"

	"load-balancer/internal/randomness"
)

const CurrentScenarioVersion = 2

// Scenario separates run-wide settings from configurations selected by virtual time.
// State keys are decimal nanoseconds; decoding alone does not make the document runnable.
type Scenario struct {
	ScenarioVersion int                    `json:"scenarioVersion"`
	Fixed           FixedConfig            `json:"fixed"`
	States          map[string]StateConfig `json:"states"`
}

// FixedConfig stays unchanged for the whole run, including TCP and shared defaults.
// Each state resolves its own settings from here, without inheriting the previous state.
type FixedConfig struct {
	Execution    ExecutionConfig         `json:"execution"`
	TCP          TCPConfig               `json:"tcp"`
	BaseWeights  *BaseWeightConfig       `json:"baseWeights,omitempty"`
	ControlPlane *ControlPlaneConfig     `json:"controlPlane,omitempty"`
	HealthChecks *HealthCheckConfig      `json:"healthChecks,omitempty"`
	LoadBalancer FixedLoadBalancerConfig `json:"loadBalancer"`
	Network      NetworkConfig           `json:"network"`
	Workload     WorkloadDefaultsConfig  `json:"workload"`
	// RandomProfiles stores definitions used only by explicitly bound runtime fields.
	RandomProfiles map[string]randomness.Profile `json:"randomProfiles,omitempty"`
}

// BaseWeightConfig selects the run-wide source of nominal backend weights.
// Manual uses each backend's declaration, or 1 when its weight is omitted.
// Auto derives them from configured CPU and link capacity estimates.
type BaseWeightConfig struct {
	Policy string `json:"policy"`
}

// FixedLoadBalancerConfig selects forwarding and physical resource ownership for the run.
type FixedLoadBalancerConfig struct {
	ID               string `json:"id"`
	ForwardingMode   string `json:"forwardingMode,omitempty"`
	EgressPolicy     string `json:"egressPolicy,omitempty"`
	InterfaceProfile string `json:"interfaceProfile,omitempty"`
}

// WorkloadDefaultsConfig supplies stream defaults to every state's client groups.
type WorkloadDefaultsConfig struct {
	Defaults StreamConfig `json:"defaults"`
}

// StateConfig is the complete configuration from its timestamp until the next state.
// It describes resources and future client arrivals, not live connections or queue contents.
type StateConfig struct {
	Resources StateResourcesConfig `json:"resources"`
	Workload  StateWorkloadConfig  `json:"workload"`
}

// StateResourcesConfig declares the LB settings and all backends present in this state.
// Leaving a backend out means removing it when the state is applied.
type StateResourcesConfig struct {
	LoadBalancer LoadBalancerStateConfig `json:"loadBalancer"`
	Backends     []BackendStateConfig    `json:"backends"`
}

// LoadBalancerStateConfig contains settings that may change without replacing the LB.
// Algorithm changes affect new mappings; timeout changes also apply to existing mappings.
type LoadBalancerStateConfig struct {
	Algorithm               string                    `json:"algorithm"`
	HashVirtualNodes        *int                      `json:"hashVirtualNodes,omitempty"`
	MaglevTableSize         *int                      `json:"maglevTableSize,omitempty"`
	Host                    HostConfig                `json:"host,omitempty"`
	Ingress                 LinkConfig                `json:"ingress"`
	Interfaces              *InterfacesConfig         `json:"interfaces,omitempty"`
	ForwardingBitsPerSecond int64                     `json:"forwardingBitsPerSecond"`
	MappingTimeouts         LoadBalancerTimeoutConfig `json:"mappingTimeouts"`
}

// InterfacesConfig overrides the separate profile's two full-duplex NICs.
// RX inherits ingress settings; TX inherits network rate, buffering and AQM only.
type InterfacesConfig struct {
	Client  InterfaceConfig `json:"client"`
	Backend InterfaceConfig `json:"backend"`
}

type InterfaceConfig struct {
	RX InterfaceResourcePatch `json:"rx"`
	TX InterfaceResourcePatch `json:"tx"`
}

// InterfaceResourcePatch permits rate and waiting-capacity edits without adding
// another propagation, loss, duplication or CPU stage to the interface.
type InterfaceResourcePatch struct {
	BandwidthBitsPerSecond *int64 `json:"bandwidthBitsPerSecond,omitempty"`
	QueueCapacity          *int   `json:"queueCapacity,omitempty"`
}

// LoadBalancerTimeoutConfig groups idle limits for the LB's connection mappings.
// Nil selects a default; an explicit zero disables cleanup for that connection state.
type LoadBalancerTimeoutConfig struct {
	HalfOpenIdleTimeout    *time.Duration `json:"halfOpenIdleTimeoutNanoseconds,omitempty"`
	EstablishedIdleTimeout *time.Duration `json:"establishedIdleTimeoutNanoseconds,omitempty"`
	ClosingIdleTimeout     *time.Duration `json:"closingIdleTimeoutNanoseconds,omitempty"`
	ResetIdleTimeout       *time.Duration `json:"resetIdleTimeoutNanoseconds,omitempty"`
}

// BackendAdministrativeState is the operator's policy for admitting new connections.
// Drain keeps existing mappings while excluding this backend from new selections.
type BackendAdministrativeState string

const (
	BackendAdminActive BackendAdministrativeState = "active"
	BackendAdminDrain  BackendAdministrativeState = "drain"
)

// BackendStateConfig separates physical availability from health observed by the LB.
// Nil availability/admin resolve to true/active in each state, without carrying past values.
type BackendStateConfig struct {
	Protection          *ProtectionConfig           `json:"protection,omitempty"`
	Availability        *BackendAvailabilityConfig  `json:"availability,omitempty"`
	ID                  string                      `json:"id"`
	Name                string                      `json:"name,omitempty"`
	Address             string                      `json:"address"`
	Port                uint16                      `json:"port"`
	Network             EndpointNetworkConfig       `json:"network"`
	Host                HostConfig                  `json:"host,omitempty"`
	Weight              *float64                    `json:"weight,omitempty"` // Nil uses 1; zero excludes new mappings.
	PhysicalAvailable   *bool                       `json:"physicalAvailable,omitempty"`
	AdministrativeState *BackendAdministrativeState `json:"administrativeState,omitempty"`
}

// StateWorkloadConfig lists generators present in this state; existing clients keep running.
// Group count is a lifetime birth budget, not a target number of active connections.
type StateWorkloadConfig struct {
	ClientGroups []ClientGroup `json:"clientGroups"`
}
