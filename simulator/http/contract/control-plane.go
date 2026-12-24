package contract

// ControlPlaneSummary is the bounded diagnostic summary carried by each active snapshot.
// Decimal strings preserve all counters across JSON and JavaScript boundaries.
type ControlPlaneSummary struct {
	Policy                  string   `json:"policy"`
	DecisionClock           string   `json:"decisionClock"`
	DecisionIntervalSeconds float64  `json:"decisionIntervalSeconds"`
	ReportIntervalSeconds   float64  `json:"reportIntervalSeconds"`
	FreshnessWindowSeconds  float64  `json:"freshnessWindowSeconds"`
	CompletedDecisions      string   `json:"completedDecisions"`
	ChangedDecisions        string   `json:"changedDecisions"`
	RejectedBatches         string   `json:"rejectedBatches"`
	CPUAdmissionDrops       string   `json:"cpuAdmissionDrops"`
	HealthTransitions       string   `json:"healthTransitions"`
	DrainTransitions        string   `json:"drainTransitions"`
	LastReadAtSeconds       *float64 `json:"lastReadAtSeconds,omitempty"`
	LastApplyAtSeconds      *float64 `json:"lastApplyAtSeconds,omitempty"`
}

// ControlPlaneHistory contains at most capacity chronological records, with global loss accounting.
type ControlPlaneHistory struct {
	Capacity           int                  `json:"capacity"`
	DroppedRecordCount string               `json:"droppedRecordCount"`
	Records            []ControlPlaneRecord `json:"records"`
}

// ControlPlaneDiagnostics is used for terminal results and selected LB/backend details.
type ControlPlaneDiagnostics struct {
	Summary ControlPlaneSummary  `json:"summary"`
	History ControlPlaneHistory  `json:"history"`
	Backend *ControlPlaneBackend `json:"backend,omitempty"`
}

// ControlPlaneRecord groups backend identity and weight stages only for backend-specific records.
type ControlPlaneRecord struct {
	Sequence              string               `json:"sequence"`
	ConfigurationRevision string               `json:"configurationRevision"`
	VirtualTimeSeconds    float64              `json:"virtualTimeSeconds"`
	Policy                string               `json:"policy"`
	Reason                string               `json:"reason"`
	Source                ControlPlaneSource   `json:"source"`
	BackendID             string               `json:"backendId,omitempty"`
	NodeLifetime          *string              `json:"nodeLifetime,omitempty"`
	BaseRevision          *string              `json:"baseRevision,omitempty"`
	Weights               *RoutingWeightValues `json:"weights,omitempty"`
}

// ControlPlaneSource keeps missing observations distinct from valid measured zero.
type ControlPlaneSource struct {
	Kind                string   `json:"kind"`
	ProbeReplyCount     *string  `json:"probeReplyCount,omitempty"`
	ProbeTimeoutCount   *string  `json:"probeTimeoutCount,omitempty"`
	ReportSequence      *string  `json:"reportSequence,omitempty"`
	MeasuredAtSeconds   *float64 `json:"measuredAtSeconds,omitempty"`
	AgeSeconds          *float64 `json:"ageSeconds,omitempty"`
	ResponseTimeSeconds *float64 `json:"responseTimeSeconds,omitempty"`
	TimedOut            *bool    `json:"timedOut,omitempty"`
	LoadPressure        *float64 `json:"loadPressure,omitempty"`
}

// ControlPlaneBackend presents delivered policy inputs and current routing stages for one lifetime.
type ControlPlaneBackend struct {
	BackendID       string              `json:"backendId"`
	NodeLifetime    string              `json:"nodeLifetime"`
	BaseRevision    string              `json:"baseRevision"`
	Weights         RoutingWeightValues `json:"weights"`
	ObservedHealthy bool                `json:"observedHealthy"`
	Draining        bool                `json:"draining"`
	Probe           ControlPlaneProbe   `json:"probe"`
	LatencyProbe    *ControlPlaneProbe  `json:"latencyProbe,omitempty"`
	Report          ControlPlaneReport  `json:"report"`
}

// ControlPlaneProbe exposes one bounded probe summary, including zero-duration replies.
type ControlPlaneProbe struct {
	AttemptCount            string   `json:"attemptCount"`
	ReplyCount              string   `json:"replyCount"`
	TimeoutCount            string   `json:"timeoutCount"`
	HasResult               bool     `json:"hasResult"`
	HasResponse             bool     `json:"hasResponse"`
	Fresh                   bool     `json:"fresh"`
	LastAttemptAtSeconds    *float64 `json:"lastAttemptAtSeconds,omitempty"`
	LastResultAtSeconds     *float64 `json:"lastResultAtSeconds,omitempty"`
	AgeSeconds              *float64 `json:"ageSeconds,omitempty"`
	LastResultSucceeded     *bool    `json:"lastResultSucceeded,omitempty"`
	LastReplyAtSeconds      *float64 `json:"lastReplyAtSeconds,omitempty"`
	LastResponseTimeSeconds *float64 `json:"lastResponseTimeSeconds,omitempty"`
}

// ControlPlaneReport contains cached measurements; missing denominators omit their ratios.
type ControlPlaneReport struct {
	HasReport                    bool     `json:"hasReport"`
	Fresh                        bool     `json:"fresh"`
	Sequence                     *string  `json:"sequence,omitempty"`
	WindowStartSeconds           *float64 `json:"windowStartSeconds,omitempty"`
	MeasuredAtSeconds            *float64 `json:"measuredAtSeconds,omitempty"`
	DeliveredAtSeconds           *float64 `json:"deliveredAtSeconds,omitempty"`
	AgeSeconds                   *float64 `json:"ageSeconds,omitempty"`
	LoadPressure                 *float64 `json:"loadPressure,omitempty"`
	CPUUtilization               *float64 `json:"cpuUtilization,omitempty"`
	CPUQueueOccupancy            *float64 `json:"cpuQueueOccupancy,omitempty"`
	ReturnQueueOccupancy         *float64 `json:"returnQueueOccupancy,omitempty"`
	CPUQueueRejectionFraction    *float64 `json:"cpuQueueRejectionFraction,omitempty"`
	ReturnQueueRejectionFraction *float64 `json:"returnQueueRejectionFraction,omitempty"`
}
