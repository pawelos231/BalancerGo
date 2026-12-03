package connections

import (
	"testing"
	"time"

	"load-balancer/model"
)

// Supported flags refresh activity while direction controls handshake observation.
func TestMappingObservesPacketShapesAndDirection(t *testing.T) {
	for _, test := range []struct {
		name       string
		start      Phase
		fromServer bool
		packet     model.Packet
		want       Phase
	}{
		{"client SYN", HalfOpen, false, model.Packet{Flag: model.FlagSYN}, HalfOpen},
		{
			name: "client ECN SYN", start: HalfOpen,
			packet: model.Packet{Flag: model.FlagSYN | model.FlagECE | model.FlagCWR},
			want:   HalfOpen,
		},
		{
			name: "backend ECN SYN ACK", start: HalfOpen, fromServer: true,
			packet: model.Packet{Flag: model.FlagSYN | model.FlagACK | model.FlagECE},
			want:   HalfOpen,
		},
		{
			name: "client CWR completes handshake", start: HalfOpen,
			packet: model.Packet{Flag: model.FlagACK | model.FlagCWR},
			want:   Established,
		},
		{"backend SYN ACK", HalfOpen, true, model.Packet{Flag: model.FlagSYN | model.FlagACK}, HalfOpen},
		{"backend ACK cannot complete handshake", HalfOpen, true, model.Packet{Flag: model.FlagACK}, HalfOpen},
		{"client ACK completes handshake", HalfOpen, false, model.Packet{Flag: model.FlagACK}, Established},
		{"first client data ACK completes handshake", HalfOpen, false, model.Packet{Flag: model.FlagACK | model.FlagPSH, Size: 100}, Established},
		{"client data without PSH", Established, false, model.Packet{Flag: model.FlagACK, Size: 100}, Established},
		{"backend data", Established, true, model.Packet{Flag: model.FlagACK | model.FlagPSH, Size: 100}, Established},
		{"empty PSH ACK", Established, false, model.Packet{Flag: model.FlagACK | model.FlagPSH}, Established},
		{"client FIN before handshake ACK", HalfOpen, false, model.Packet{Flag: model.FlagFIN | model.FlagACK}, Closing},
		{"backend FIN", Established, true, model.Packet{Flag: model.FlagFIN | model.FlagACK}, Closing},
		{"client reset", Established, false, model.Packet{Flag: model.FlagRST}, Reset},
		{"backend reset ACK", Established, true, model.Packet{Flag: model.FlagRST | model.FlagACK}, Reset},
		{"closing ignores new SYN", Closing, false, model.Packet{Flag: model.FlagSYN}, Closing},
		{"closing ignores backend SYN ACK", Closing, true, model.Packet{Flag: model.FlagSYN | model.FlagACK}, Closing},
		{"closing ignores ACK", Closing, false, model.Packet{Flag: model.FlagACK}, Closing},
		{"reset overrides closing", Closing, true, model.Packet{Flag: model.FlagRST}, Reset},
		{"reset ignores FIN", Reset, false, model.Packet{Flag: model.FlagFIN | model.FlagACK}, Reset},
		{"reset ignores new SYN", Reset, false, model.Packet{Flag: model.FlagSYN}, Reset},
		{"reset ignores ACK", Reset, true, model.Packet{Flag: model.FlagACK}, Reset},
		// The LB classifies shape, including controls whose sequence numbers an endpoint rejects.
		{"reset does not validate sequence", Established, false, model.Packet{Flag: model.FlagRST | model.FlagACK, Seq: ^uint64(0)}, Reset},
		{"ACK does not validate sequence range", HalfOpen, false, model.Packet{Flag: model.FlagACK, Seq: ^uint64(0), Size: 1}, Established},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := State{Phase: test.start, LastActivity: time.Second}
			test.packet.Key = &model.ClientKey{Protocol: model.TCP}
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
		packet     model.Packet
	}{
		{"backend pure SYN", true, model.Packet{Flag: model.FlagSYN}},
		{"client SYN ACK", false, model.Packet{Flag: model.FlagSYN | model.FlagACK}},
		{"SYN with payload", false, model.Packet{Flag: model.FlagSYN, Size: 1}},
		{"SYN ACK with payload", true, model.Packet{Flag: model.FlagSYN | model.FlagACK, Size: 1}},
		{"FIN with payload", false, model.Packet{Flag: model.FlagFIN | model.FlagACK, Size: 1}},
		{"RST with payload", true, model.Packet{Flag: model.FlagRST | model.FlagACK, Size: 1}},
		{"SYN FIN", false, model.Packet{Flag: model.FlagSYN | model.FlagFIN}},
		{"FIN RST", true, model.Packet{Flag: model.FlagFIN | model.FlagRST | model.FlagACK}},
		{"SYN RST", false, model.Packet{Flag: model.FlagSYN | model.FlagRST}},
		{"SYN PSH", false, model.Packet{Flag: model.FlagSYN | model.FlagPSH}},
		{"FIN PSH", true, model.Packet{Flag: model.FlagFIN | model.FlagACK | model.FlagPSH}},
		{"RST PSH", false, model.Packet{Flag: model.FlagRST | model.FlagACK | model.FlagPSH}},
		{"bare FIN", true, model.Packet{Flag: model.FlagFIN}},
		{"bare payload", false, model.Packet{Size: 1}},
		{"bare PSH", true, model.Packet{Flag: model.FlagPSH, Size: 1}},
		{"negative payload", false, model.Packet{Flag: model.FlagACK, Size: -1}},
		{"unsupported urgent flag", true, model.Packet{Flag: model.FlagACK | model.FlagURG}},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.packet.Key = &model.ClientKey{Protocol: model.TCP}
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
