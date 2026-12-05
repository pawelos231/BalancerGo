package contract

// WireTuple describes directional headers without replacing canonical ClientKey.
type WireTuple struct {
	SourceAddress      string `json:"sourceAddress"`
	DestinationAddress string `json:"destinationAddress"`
	SourcePort         uint16 `json:"sourcePort"`
	DestinationPort    uint16 `json:"destinationPort"`
}

// ForwardingPath records one selected route's frontend and backend wire headers.
// Tunnel endpoints describe an outer IPv4 protocol-4 header with no options.
type ForwardingPath struct {
	ClientRequest     WireTuple `json:"clientRequest"`
	BackendRequest    WireTuple `json:"backendRequest"`
	BackendReply      WireTuple `json:"backendReply"`
	ClientReply       WireTuple `json:"clientReply"`
	TunnelSource      string    `json:"tunnelSource,omitempty"`
	TunnelDestination string    `json:"tunnelDestination,omitempty"`
	TunnelHeaderBytes int       `json:"tunnelHeaderBytes,omitempty"`
}
