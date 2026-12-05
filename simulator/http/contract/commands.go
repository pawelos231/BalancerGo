// Package contract defines the existing public HTTP, WebSocket and CLI formats.
// Its values are detached from the simulation's mutable domain objects.
package contract

import "encoding/json"

// CommandType identifies an action sent by the frontend.
type CommandType string

const (
	StartSimulation CommandType = "startSimulation"
	StopSimulation  CommandType = "stopSimulation"
	SetAlgorithm    CommandType = "setAlgorithm"
	SpawnClient     CommandType = "spawnClient"
	SetInspection   CommandType = "setInspection"
)

// Envelope carries a command; the simulation owner decodes its payload.
type Envelope struct {
	Type        CommandType     `json:"type"`
	Payload     json.RawMessage `json:"payload"`
	RunID       string          `json:"runId,omitempty"`
	CommandID   string          `json:"commandId,omitempty"`
	SaveResults bool            `json:"saveResults,omitempty"`
}

// CommandErrorFrame reports admission failure on the submitting WebSocket.
type CommandErrorFrame struct {
	Type        string      `json:"type"`
	CommandType CommandType `json:"commandType"`
	Error       string      `json:"error"`
}

type SetAlgorithmMsg struct {
	Name string `json:"name"`
}

// SpawnClientMsg adds clients using an existing group's network and stream settings.
// GroupID may be omitted when the scenario contains exactly one group.
type SpawnClientMsg struct {
	Count   int    `json:"count"`
	GroupID string `json:"groupId,omitempty"`
}

// SimulationConfig is a read-only summary in telemetry. Native scenario documents
// are the only accepted configuration for starting a run.
type SimulationConfig struct {
	ForwardingMode                  string  `json:"forwardingMode,omitempty"`
	Clients                         int     `json:"clients"`
	Servers                         int     `json:"servers"`
	Packets                         int     `json:"packets"`
	Bytes                           int     `json:"bytes"`
	MSSBytes                        int     `json:"mssBytes"`
	ReceiveBufferBytes              int     `json:"receiveBufferBytes"`
	WindowScaling                   bool    `json:"windowScaling,omitempty"`
	Recovery                        string  `json:"recovery,omitempty"`
	SACKEnabled                     bool    `json:"sackEnabled"`
	ECNEnabled                      bool    `json:"ECNenabled"`
	DelayedACKEnabled               bool    `json:"delayedAckEnabled"`
	DelayedACKSegments              int     `json:"delayedAckSegments"`
	DelayedACKMaxDelayMs            float64 `json:"delayedAckMaxDelayMs"`
	CongestionControl               string  `json:"congestionControl"`
	FastRetransmit                  bool    `json:"fastRetransmit"`
	CubicFastConvergence            bool    `json:"cubicFastConvergence"`
	InitialCongestionWindowSegments int     `json:"initialCongestionWindowSegments"`
	MaximumCongestionWindowSegments int     `json:"maximumCongestionWindowSegments"`
	InitialSlowStartThresholdBytes  uint64  `json:"initialSlowStartThresholdBytes"`
	RTOMode                         string  `json:"rtoMode"`
	RTOBackoff                      bool    `json:"rtoBackoff"`
	RTOInitialMs                    float64 `json:"rtoInitialMs"`
	RTOMinimumMs                    float64 `json:"rtoMinimumMs"`
	RTOMaximumMs                    float64 `json:"rtoMaximumMs"`
	TCPMSLMs                        float64 `json:"tcpMSLMs"`
	TCPFinWaitTimeoutMs             float64 `json:"tcpFinWaitTimeoutMs"`
	TCPMaxFINRetries                int     `json:"tcpMaxFINRetries"`
	ClientIdleTimeoutMs             float64 `json:"clientIdleTimeoutMs"`
	BackendHalfOpenIdleTimeoutMs    float64 `json:"backendHalfOpenIdleTimeoutMs"`
	BackendEstablishedIdleTimeoutMs float64 `json:"backendEstablishedIdleTimeoutMs"`
	LBHalfOpenIdleTimeoutMs         float64 `json:"lbHalfOpenIdleTimeoutMs"`
	LBEstablishedIdleTimeoutMs      float64 `json:"lbEstablishedIdleTimeoutMs"`
	LBClosingIdleTimeoutMs          float64 `json:"lbClosingIdleTimeoutMs"`
	LBResetIdleTimeoutMs            float64 `json:"lbResetIdleTimeoutMs"`
	LBHostCores                     int     `json:"lbHostCores"`
	LBPacketProcessingTimeUs        float64 `json:"lbPacketProcessingTimeUs"`
	LBCPUQueueCapacity              int     `json:"lbCPUQueueCapacity"`
	BackendHostCores                int     `json:"backendHostCores"`
	BackendPacketProcessingTimeUs   float64 `json:"backendPacketProcessingTimeUs"`
	BackendCPUQueueCapacity         int     `json:"backendCPUQueueCapacity"`
	DurationSeconds                 float64 `json:"durationSeconds"`
	ClientGapMs                     float64 `json:"clientGapMs"`
	PacketGapMs                     float64 `json:"packetGapMs"`
	SnapshotIntervalMs              float64 `json:"snapshotIntervalMs"` // Real milliseconds between UI snapshots.
	BandwidthBitsPerSecond          int64   `json:"bandwidthBitsPerSecond"`
	ForwardingBitsPerSecond         int64   `json:"forwardingBitsPerSecond"`
	PacketTravelTimeMs              float64 `json:"packetTravelTimeMs"`
	LinkQueue                       int     `json:"linkQueue"`
	Loss                            float64 `json:"loss"`
	QueuePolicy                     string  `json:"queuePolicy"`
	CongestionSojournThreshold      int64   `json:"congestionSojournThresholdNanoseconds,omitempty"`
	CongestionThresholdPercent      float64 `json:"congestionThresholdPercent"`
	CongestionSignalProbability     float64 `json:"congestionSignalProbability"`

	IngressBandwidthBitsPerSecond      int64   `json:"ingressBandwidthBitsPerSecond"`
	IngressPacketTravelTimeMs          float64 `json:"ingressPacketTravelTimeMs"`
	IngressQueueCapacity               int     `json:"ingressQueueCapacity"`
	IngressLoss                        float64 `json:"ingressLoss"`
	IngressQueuePolicy                 string  `json:"ingressQueuePolicy"`
	IngressCongestionSojournThreshold  int64   `json:"ingressCongestionSojournThreshold,omitempty"`
	IngressCongestionThresholdPercent  float64 `json:"ingressCongestionThresholdPercent"`
	IngressCongestionSignalProbability float64 `json:"ingressCongestionSignalProbability"`

	Seed      int64   `json:"seed"`
	Algorithm string  `json:"algorithm"`
	Speed     float64 `json:"speed"`
	MaxEvents uint64  `json:"maxEvents"`

	LBPacketProcessingTimeProfile      string `json:"lbPacketProcessingTimeProfile,omitempty"`
	BackendPacketProcessingTimeProfile string `json:"backendPacketProcessingTimeProfile,omitempty"`
}

// RunReceipt identifies an accepted request before its model starts running.
type RunReceipt struct {
	RunID  string `json:"runId"`
	Status string `json:"status"`
}

// RunRecord keeps the canonical request alongside its latest lifecycle status.
// Scenario must contain an encoded scenario document with exact integer values.
type RunRecord struct {
	RunID      string            `json:"runId"`
	Status     string            `json:"status"`
	Scenario   json.RawMessage   `json:"scenario"`
	Experiment ExperimentContext `json:"experiment"`
}

// ScenarioSummary describes a validated workload without expanding its clients.
type ScenarioSummary struct {
	TotalClients     int `json:"totalClients"`
	BackendCount     int `json:"backendCount"`
	ClientGroupCount int `json:"clientGroupCount"`
}

type ScenarioValidationResponse struct {
	Scenario json.RawMessage   `json:"scenario"`
	Summary  ScenarioSummary   `json:"summary"`
	Resolved json.RawMessage   `json:"resolved"`
	Warnings []ScenarioWarning `json:"warnings,omitempty"`
}

type ScenarioWarning struct {
	Code               string  `json:"code"`
	BackendID          string  `json:"backendId"`
	StateAtNanoseconds string  `json:"stateAtNanoseconds"`
	Path               string  `json:"path"`
	DeclaredWeight     float64 `json:"declaredWeight"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
