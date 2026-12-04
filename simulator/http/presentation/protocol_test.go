package presentation

import (
	"testing"

	"load-balancer/http/contract"
	packetmodel "load-balancer/internal/network/packet"
)

// Public results keep transport names even though packet keys store one byte.
func TestClientKeyProjectsProtocolNames(t *testing.T) {
	for _, example := range []struct {
		native packetmodel.Protocol
		public contract.Protocol
	}{
		{packetmodel.ProtocolUnknown, ""},
		{packetmodel.TCP, contract.TCP},
		{packetmodel.UDP, contract.UDP},
	} {
		got := clientKey(packetmodel.ClientKey{Protocol: example.native})
		if got.Protocol != example.public {
			t.Fatalf("protocol %d became %q; want %q", example.native, got.Protocol, example.public)
		}
	}
}

// Addresses are formatted only at the public boundary, including unspecified IPv4.
func TestClientKeyProjectsIPv4Addresses(t *testing.T) {
	for _, example := range []struct {
		native packetmodel.ClientKey
		public contract.ClientKey
	}{
		{
			native: packetmodel.ClientKey{
				SrcIP: packetmodel.IPv4FromOctets(192, 0, 2, 1), SrcPort: 40000,
				DstIP: packetmodel.IPv4FromOctets(198, 18, 0, 1), DstPort: 80, Protocol: packetmodel.TCP,
			},
			public: contract.ClientKey{
				SrcIP: "192.0.2.1", SrcPort: 40000, DstIP: "198.18.0.1", DstPort: 80, Protocol: contract.TCP,
			},
		},
		{public: contract.ClientKey{SrcIP: "0.0.0.0", DstIP: "0.0.0.0"}},
	} {
		if got := clientKey(example.native); got != example.public {
			t.Fatalf("client key = %+v; want %+v", got, example.public)
		}
	}
}
