package contract

// InspectionTarget describes the one panel a WebSocket subscriber has open.
// Offset and search bound the client list shown for a backend or group.
type InspectionTarget struct {
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Search string `json:"search,omitempty"`
}

// InspectionRequest replaces the previous selection; a nil target closes it.
type InspectionRequest struct {
	RunID     string            `json:"runId"`
	RequestID string            `json:"requestId"`
	Target    *InspectionTarget `json:"target"`
}

// InspectionSnapshot is private to its requesting WebSocket. SampleSequence and
// virtual time identify the aggregate publication from which the details were read.
type InspectionSnapshot struct {
	Type               string            `json:"type"`
	RunID              string            `json:"runId"`
	RequestID          string            `json:"requestId"`
	SampleSequence     string            `json:"sampleSequence"`
	VirtualTimeSeconds float64           `json:"virtualTimeSeconds"`
	Target             *InspectionTarget `json:"target"`
	Status             string            `json:"status"`
	Error              string            `json:"error,omitempty"`
	Data               *InspectionData   `json:"data,omitempty"`
}

// InspectionData contains only the selected resource and one bounded client page.
type InspectionData struct {
	Interfaces   *Interfaces[TopologyInterfaceResource] `json:"interfaces,omitempty"`
	ControlPlane *ControlPlaneDiagnostics               `json:"controlPlane,omitempty"`
	Node         *TopologyNode                          `json:"node,omitempty"`
	Link         *TopologyLink                          `json:"link,omitempty"`
	Links        []TopologyLink                         `json:"links,omitempty"`
	Ingress      *TopologyIngress                       `json:"ingress,omitempty"`
	Clients      []InspectionClient                     `json:"clients,omitempty"`
	TotalClients int                                    `json:"totalClients"`
	Offset       int                                    `json:"offset"`
	Limit        int                                    `json:"limit"`
	HasMore      bool                                   `json:"hasMore"`
}

// InspectionClient identifies a list entry without attaching its TCP history.
type InspectionClient struct {
	SourceMode string    `json:"sourceMode,omitempty"`
	ID         string    `json:"id"`
	GroupID    string    `json:"groupId"`
	BackendID  string    `json:"backendId,omitempty"`
	Key        ClientKey `json:"key"`
	Active     bool      `json:"active"`
}
