package packet

// ClientKey identifies a flow using IPv4 addresses, ports and one transport identifier.
type ClientKey struct {
	SrcIP    IPv4     // Source IPv4 address.
	DstIP    IPv4     // Destination IPv4 address; the LB's virtual address in scenarios.
	SrcPort  uint16   // source port of the connection
	DstPort  uint16   // destination port (server)
	Protocol Protocol // One transport identifier, such as TCP; not a set of flags.
}
