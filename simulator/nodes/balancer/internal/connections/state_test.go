package connections

import (
	"testing"
	"time"

	packetmodel "load-balancer/internal/network/packet"
)

// Supported flags refresh activity while direction controls handshake observation.
func TestMappingObservesPacketShapesAndDirection(t *testing.T) {
	for _, test := range []struct {
		name       string
		start      Phase
		fromServer bool
		packet     packetmodel.Packet
		want       Phase
	}{
		{"client SYN", HalfOpen, false, packetmodel.Packet{Flag: packetmodel.FlagSYN}, HalfOpen},
		{
			name: "client ECN SYN", start: HalfOpen,
			packet: packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagECE | packetmodel.FlagCWR},
			want:   HalfOpen,
		},
		{
			name: "backend ECN SYN ACK", start: HalfOpen, fromServer: true,
			packet: packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagACK | packetmodel.FlagECE},
			want:   HalfOpen,
		},
		{
			name: "client CWR completes handshake", start: HalfOpen,
			packet: packetmodel.Packet{Flag: packetmodel.FlagACK | packetmodel.FlagCWR},
			want:   Established,
		},
		{"backend SYN ACK", HalfOpen, true, packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagACK}, HalfOpen},
		{"backend ACK cannot complete handshake", HalfOpen, true, packetmodel.Packet{Flag: packetmodel.FlagACK}, HalfOpen},
		{"client ACK completes handshake", HalfOpen, false, packetmodel.Packet{Flag: packetmodel.FlagACK}, Established},
		{"first client data ACK completes handshake", HalfOpen, false, packetmodel.Packet{Flag: packetmodel.FlagACK | packetmodel.FlagPSH, Size: 100}, Established},
		{"client data without PSH", Established, false, packetmodel.Packet{Flag: packetmodel.FlagACK, Size: 100}, Established},
		{"backend data", Established, true, packetmodel.Packet{Flag: packetmodel.FlagACK | packetmodel.FlagPSH, Size: 100}, Established},
		{"empty PSH ACK", Established, false, packetmodel.Packet{Flag: packetmodel.FlagACK | packetmodel.FlagPSH}, Established},
		{"client FIN before handshake ACK", HalfOpen, false, packetmodel.Packet{Flag: packetmodel.FlagFIN | packetmodel.FlagACK}, Closing},
		{"backend FIN", Established, true, packetmodel.Packet{Flag: packetmodel.FlagFIN | packetmodel.FlagACK}, Closing},
		{"client reset", Established, false, packetmodel.Packet{Flag: packetmodel.FlagRST}, Reset},
		{"backend reset ACK", Established, true, packetmodel.Packet{Flag: packetmodel.FlagRST | packetmodel.FlagACK}, Reset},
		{"closing ignores new SYN", Closing, false, packetmodel.Packet{Flag: packetmodel.FlagSYN}, Closing},
		{"closing ignores backend SYN ACK", Closing, true, packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagACK}, Closing},
		{"closing ignores ACK", Closing, false, packetmodel.Packet{Flag: packetmodel.FlagACK}, Closing},
		{"reset overrides closing", Closing, true, packetmodel.Packet{Flag: packetmodel.FlagRST}, Reset},
		{"reset ignores FIN", Reset, false, packetmodel.Packet{Flag: packetmodel.FlagFIN | packetmodel.FlagACK}, Reset},
		{"reset ignores new SYN", Reset, false, packetmodel.Packet{Flag: packetmodel.FlagSYN}, Reset},
		{"reset ignores ACK", Reset, true, packetmodel.Packet{Flag: packetmodel.FlagACK}, Reset},
		// The LB classifies shape, including controls whose sequence numbers an endpoint rejects.
		{"reset does not validate sequence", Established, false, packetmodel.Packet{Flag: packetmodel.FlagRST | packetmodel.FlagACK, Seq: ^uint64(0)}, Reset},
		{"ACK does not validate sequence range", HalfOpen, false, packetmodel.Packet{Flag: packetmodel.FlagACK, Seq: ^uint64(0), Size: 1}, Established},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := State{Phase: test.start, LastActivity: time.Second}
			test.packet.Key = &packetmodel.ClientKey{Protocol: packetmodel.TCP}
			state.Observe(&test.packet, test.fromServer, 2*time.Second)
			if state.Phase != test.want || state.LastActivity != 2*time.Second {
				t.Fatalf("observed state = %+v, want phase %v and refreshed activity", state, test.want)
			}
		})
	}
}

// Unsupported packet shapes leave both the phase and its idle clock untouched.
func TestMappingIgnoresUnsupportedPacketShapes(t *testing.T) {
	for _, test := range []struct {
		name       string
		fromServer bool
		packet     packetmodel.Packet
	}{
		{"backend pure SYN", true, packetmodel.Packet{Flag: packetmodel.FlagSYN}},
		{"client SYN ACK", false, packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagACK}},
		{"SYN with payload", false, packetmodel.Packet{Flag: packetmodel.FlagSYN, Size: 1}},
		{"SYN ACK with payload", true, packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Size: 1}},
		{"FIN with payload", false, packetmodel.Packet{Flag: packetmodel.FlagFIN | packetmodel.FlagACK, Size: 1}},
		{"RST with payload", true, packetmodel.Packet{Flag: packetmodel.FlagRST | packetmodel.FlagACK, Size: 1}},
		{"SYN FIN", false, packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagFIN}},
		{"FIN RST", true, packetmodel.Packet{Flag: packetmodel.FlagFIN | packetmodel.FlagRST | packetmodel.FlagACK}},
		{"SYN RST", false, packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagRST}},
		{"SYN PSH", false, packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagPSH}},
		{"FIN PSH", true, packetmodel.Packet{Flag: packetmodel.FlagFIN | packetmodel.FlagACK | packetmodel.FlagPSH}},
		{"RST PSH", false, packetmodel.Packet{Flag: packetmodel.FlagRST | packetmodel.FlagACK | packetmodel.FlagPSH}},
		{"bare FIN", true, packetmodel.Packet{Flag: packetmodel.FlagFIN}},
		{"bare payload", false, packetmodel.Packet{Size: 1}},
		{"bare PSH", true, packetmodel.Packet{Flag: packetmodel.FlagPSH, Size: 1}},
		{"negative payload", false, packetmodel.Packet{Flag: packetmodel.FlagACK, Size: -1}},
		{"unsupported urgent flag", true, packetmodel.Packet{Flag: packetmodel.FlagACK | packetmodel.FlagURG}},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.packet.Key = &packetmodel.ClientKey{Protocol: packetmodel.TCP}
			for _, phase := range []Phase{HalfOpen, Established, Closing, Reset} {
				state := State{Phase: phase, LastActivity: time.Second}
				before := state
				state.Observe(&test.packet, test.fromServer, 2*time.Second)
				if state != before {
					t.Fatalf("unsupported shape changed state from %+v to %+v", before, state)
				}
			}
		})
	}
}
