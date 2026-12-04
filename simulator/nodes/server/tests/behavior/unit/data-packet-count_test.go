package server_test

import (
	"testing"

	packetmodel "load-balancer/internal/network/packet"
)

func TestReceivedDataPacketsCountsRetransmissionsAndExcludesControls(t *testing.T) {
	h := newByteServerHarness(t)
	h.receive(packetmodel.FlagSYN, 0, 0, 0)
	h.receive(packetmodel.FlagACK, 1, 1, 0)
	h.receive(packetmodel.FlagACK, 1, 1, 4)
	h.receive(packetmodel.FlagACK, 1, 1, 4)
	state := h.server.GetState()
	if state.ReceivedDataPackets != 2 || state.ReceivedPayloadBytes != 4 || state.NumberOfHandledPackets != 4 {
		t.Fatalf("DATA arrivals confused unique bytes or control packets: %+v", state)
	}
}
