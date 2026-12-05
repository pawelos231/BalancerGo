package contract

// Interfaces keeps client-side and backend-side full-duplex resources distinct.
// T is a static definition, live sample, expanded graph resource or CLI result.
type Interfaces[T any] struct {
	Client  InterfaceDirections[T] `json:"client"`
	Backend InterfaceDirections[T] `json:"backend"`
}

type InterfaceDirections[T any] struct {
	RX T `json:"rx"`
	TX T `json:"tx"`
}

type TopologyInterfaceResource struct {
	Config TopologyLinkConfig `json:"config"`
	Stats  TopologyLinkStats  `json:"stats"`
}

type InterfaceDefinition struct {
	Config TopologyLinkConfig `json:"config"`
}

type InterfaceTelemetry struct {
	Stats TopologyLinkStats `json:"stats"`
}
