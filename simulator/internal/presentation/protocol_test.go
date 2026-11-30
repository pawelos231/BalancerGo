package presentation

import (
	"testing"

	"load-balancer/internal/contract"
	"load-balancer/model"
)

// Public results keep transport names even though packet keys store one byte.
func TestClientKeyProjectsProtocolNames(t *testing.T) {
	for _, example := range []struct {
		native model.Protocol
		public contract.Protocol
	}{
		{model.ProtocolUnknown, ""},
		{model.TCP, contract.TCP},
		{model.UDP, contract.UDP},
	} {
		got := clientKey(model.ClientKey{Protocol: example.native})
		if got.Protocol != example.public {
			t.Fatalf("protocol %d became %q; want %q", example.native, got.Protocol, example.public)
		}
	}
}

// Addresses are formatted only at the public boundary, including unspecified IPv4.
func TestClientKeyProjectsIPv4Addresses(t *testing.T) {
	for _, example := range []struct {
		native model.ClientKey
		public contract.ClientKey
	}{
		{
			native: model.ClientKey{
				SrcIP: model.IPv4FromOctets(192, 0, 2, 1), SrcPort: 40000,
				DstIP: model.IPv4FromOctets(198, 18, 0, 1), DstPort: 80, Protocol: model.TCP,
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
