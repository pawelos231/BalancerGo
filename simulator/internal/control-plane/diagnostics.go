package controlplane

import "time"

// HistoryCapacity bounds retained control events independently from packet and client counts.
const HistoryCapacity = 256

// Reason identifies policy intent or an owner-observed restriction.
type Reason string

const (
	ReasonInitial              Reason = "initial"
	ReasonStaticBase           Reason = "static-base"
	ReasonBaseReset            Reason = "base-reset"
	ReasonBackendRetired       Reason = "backend-retired"
	ReasonHealthUnhealthy      Reason = "health-unhealthy"
	ReasonHealthRecovered      Reason = "health-recovered"
	ReasonDrainStarted         Reason = "drain-started"
	ReasonDrainEnded           Reason = "drain-ended"
	ReasonSourceRestored       Reason = "source-restored"
	ReasonMissingProbe         Reason = "missing-probe"
	ReasonStaleProbe           Reason = "stale-probe"
	ReasonMissingReport        Reason = "missing-report"
	ReasonStaleReport          Reason = "stale-report"
	ReasonUnknownPressure      Reason = "unknown-pressure"
	ReasonLatencyHigh          Reason = "latency-high"
	ReasonLatencyLow           Reason = "latency-low"
	ReasonLatencyBand          Reason = "latency-band"
	ReasonLoadHigh             Reason = "load-high"
	ReasonLoadLow              Reason = "load-low"
	ReasonLoadBand             Reason = "load-band"
	ReasonLatencyFeedback      Reason = "latency-feedback"
	ReasonLoadFeedback         Reason = "load-feedback"
	ReasonProposalRejected     Reason = "proposal-rejected"
	ReasonDecisionCPURejected  Reason = "decision-cpu-rejected"
	ReasonConfigurationChanged Reason = "configuration-changed"
	ReasonControllerReplaced   Reason = "controller-replaced"
	ReasonProposalChanged      Reason = "proposal-changed"
)

// ValidProposalReason limits policy intent to bounded codes owned by the built-in policies.
func ValidProposalReason(reason Reason) bool {
	switch reason {
	case "", ReasonStaticBase, ReasonLatencyHigh, ReasonLatencyLow, ReasonLatencyBand,
		ReasonLoadHigh, ReasonLoadLow, ReasonLoadBand, ReasonLatencyFeedback, ReasonLoadFeedback:
		return true
	default:
		return false
	}
}

// SourceKind names delivered evidence or known configuration, without querying remote resources.
type SourceKind string

const (
	SourceConfiguration  SourceKind = "configuration"
	SourceProbe          SourceKind = "probe"
	SourceLatencyProbe   SourceKind = "latency-probe"
	SourceResourceReport SourceKind = "resourceReport"
	SourceNone           SourceKind = "none"
)

// Source retains small detached evidence; flags distinguish unknown values from measured zero.
type Source struct {
	Kind           SourceKind
	ProbeToken     ProbeToken
	ReportSequence uint64
	MeasuredAt     time.Duration
	Age            time.Duration
	ResponseTime   time.Duration
	Pressure       float64
	HasMeasurement bool
	HasRTT         bool
	TimedOut       bool
	HasPressure    bool
}

// Summary contains scalar run counters; inspecting it does not copy the retained ring.
type Summary struct {
	Policy             string
	DecisionClock      string
	DecisionInterval   time.Duration
	ReportInterval     time.Duration
	FreshnessWindow    time.Duration
	CompletedDecisions uint64
	ChangedDecisions   uint64
	RejectedBatches    uint64
	CPUAdmissionDrops  uint64
	HealthTransitions  uint64
	DrainTransitions   uint64
	LastReadAt         time.Duration
	LastApplyAt        time.Duration
	HasRead            bool
	HasApply           bool
}

// Record is value-only, so retained history cannot expose mutable policy or measurement state.
type Record struct {
	Source                Source
	Policy                string
	Reason                Reason
	BackendID             string
	Sequence              uint64
	At                    time.Duration
	ConfigurationRevision uint64
	NodeLifetime          uint64
	BaseRevision          uint64
	BaseWeight            float64
	ProposedWeight        float64
	AppliedWeight         float64
	HasBackend            bool
}

// History reports chronological retained events and run-wide overwrite accounting.
type History struct {
	Records            []Record
	Capacity           int
	DroppedRecordCount uint64
}

// Diagnostics combines detached details only for an explicit inspection or final report.
type Diagnostics struct {
	Summary Summary
	History History
	Backend *Backend
}

// HistoryRing keeps a fixed-size run history; its zero value is ready for use.
type HistoryRing struct {
	records [HistoryCapacity]Record
	start   int
	count   int
	next    uint64
	dropped uint64
}

// Append assigns a run-wide sequence and overwrites only the oldest retained event.
func (ring *HistoryRing) Append(record Record) {
	ring.next++
	record.Sequence = ring.next
	if ring.count == HistoryCapacity {
		ring.records[ring.start] = record
		ring.start = (ring.start + 1) % HistoryCapacity
		ring.dropped++
		return
	}
	ring.records[(ring.start+ring.count)%HistoryCapacity] = record
	ring.count++
}

// Snapshot copies values in chronological order; callers may safely edit every returned record.
func (ring *HistoryRing) Snapshot() History {
	history := History{
		Capacity:           HistoryCapacity,
		DroppedRecordCount: ring.dropped,
		Records:            make([]Record, ring.count),
	}
	for index := range history.Records {
		history.Records[index] = ring.records[(ring.start+index)%HistoryCapacity]
	}
	return history
}
