// Package metrics defines the recording contract independently of the simulator
// model, the live WebSocket protocol and the database implementation.
package metrics

const (
	KindLoadBalancer = "loadBalancer"
	KindBackend      = "backend"
	KindClient       = "client"

	SamplePeriodic    = "periodic"
	SampleClientStart = "clientStart"
	SampleClientEnd   = "clientEnd"
)

// Config selects the history that may be recorded for a run. Omitting an
// endpoint section disables that endpoint's history, not transfer measurements.
type Config struct {
	Limits               Limits  `json:"limits"`
	MetricsConfigVersion int     `json:"metricsConfigVersion"`
	History              History `json:"history"`
}

// Limits apply jointly to endpoint samples and final transfer measurements.
// The application-owned in-memory buffer has a separate, internal limit.
type Limits struct {
	MaxHistorySamples    uint64 `json:"maxHistorySamples"`
	MaxHistoryPayloadMiB uint64 `json:"maxHistoryPayloadMiB"`
}

type History struct {
	LoadBalancer *Section `json:"loadBalancer,omitempty"`
	Backends     *Section `json:"backends,omitempty"`
	Clients      *Section `json:"clients,omitempty"`
}

// Section uses a virtual-time interval. A nil Select means all endpoints of
// that kind; the singleton load balancer does not accept Select.
type Section struct {
	Select              *Selection `json:"select,omitempty"`
	EveryVirtualSeconds float64    `json:"everyVirtualSeconds"`
	Fields              []string   `json:"fields"`
}

// Selection chooses one mode: all, explicit IDs, or client group IDs.
// A group selection is resolved against the scenario before recording.
type Selection struct {
	All    bool     `json:"all,omitempty"`
	IDs    []string `json:"ids,omitempty"`
	Groups []string `json:"groups,omitempty"`
}

// Sample contains one detached endpoint observation. Values are decimal strings,
// including uint64 counters and floating-point weights, so JSON consumers can
// preserve their precision. Missing values are absent, rather than zero.
type Sample struct {
	Sequence               uint64            `json:"sequence,string"`
	EndpointKind           string            `json:"endpointKind"`
	EndpointID             string            `json:"endpointId"`
	EndpointLifetime       uint64            `json:"endpointLifetime,string,omitempty"` // Separates a replacement backend's restarted counters.
	ClientGroupID          string            `json:"clientGroupId,omitempty"`
	SampleKind             string            `json:"sampleKind"`
	VirtualTimeNanoseconds int64             `json:"virtualTimeNanoseconds,string"`
	Values                 map[string]string `json:"values"`
}

// TransferMeasurement is emitted once when a client ends or the run ends.
// Completed phase measurements remain frozen during FIN/TIME_WAIT. A nil phase
// means it did not complete or was unavailable; a measured zero remains non-nil.
// All timestamps and durations use exact virtual nanoseconds.
type TransferMeasurement struct {
	TransferID                      string `json:"transferId"`
	ClientID                        string `json:"clientId"`
	ClientGroupID                   string `json:"clientGroupId,omitempty"`
	BackendID                       string `json:"backendId,omitempty"`
	Outcome                         string `json:"outcome"`
	FailureReason                   string `json:"failureReason,omitempty"`
	ObservedAtNanoseconds           int64  `json:"observedAtNanoseconds,string"`
	ClientCreatedAtNanoseconds      int64  `json:"clientCreatedAtNanoseconds,string"`
	TransferStartedAtNanoseconds    *int64 `json:"transferStartedAtNanoseconds,string,omitempty"`
	HandshakeCompletedAtNanoseconds *int64 `json:"handshakeCompletedAtNanoseconds,string,omitempty"`
	FinalDataACKAtNanoseconds       *int64 `json:"finalDataACKAtNanoseconds,string,omitempty"`
	ClientEndedAtNanoseconds        *int64 `json:"clientEndedAtNanoseconds,string,omitempty"`
	HandshakeDurationNanoseconds    *int64 `json:"handshakeDurationNanoseconds,string,omitempty"`
	PayloadDurationNanoseconds      *int64 `json:"payloadDurationNanoseconds,string,omitempty"`
	TransferDurationNanoseconds     *int64 `json:"transferDurationNanoseconds,string,omitempty"`
	ConnectionLifetimeNanoseconds   *int64 `json:"connectionLifetimeNanoseconds,string,omitempty"`
}

// Record carries exactly one endpoint sample or transfer measurement through
// the shared history budget. Its encoded JSON length is record_payload_bytes.
type Record struct {
	Sample   *Sample              `json:"sample,omitempty"`
	Transfer *TransferMeasurement `json:"transfer,omitempty"`
}
