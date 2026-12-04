package balancer

import (
	"testing"

	"load-balancer/algorithms"
	packetmodel "load-balancer/internal/network/packet"
)

// Four unanswered SYNs reserve [A, B, B, B] with weights 0.25/0.75.
// Retrying A's SYN does not consume another slot or move it to B.
func TestWeightedLeastConnectionsReservesBeforeHandshakeAndPinsRetries(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	lb.SetAlgorithm(&algorithms.WeightedLeastConnections{})
	for index, value := range []float64{0.25, 0.75} {
		weight, _ := algorithms.NewWeight(value)
		if err := lb.SetBackendManualWeight(backends[index], weight); err != nil {
			t.Fatal(err)
		}
	}

	first := routingClient(t, lb, 40000)
	firstKey := first.Key()
	firstSYN := packetmodel.Packet{Key: &firstKey, Flag: packetmodel.FlagSYN}
	lb.HandleClientPacket(&firstSYN)
	lb.HandleClientPacket(&firstSYN)
	for index := range 3 {
		endpoint := routingClient(t, lb, uint16(40001+index))
		endpointKey := endpoint.Key()
		lb.HandleClientPacket(&packetmodel.Packet{Key: &endpointKey, Flag: packetmodel.FlagSYN})
	}
	for index, want := range []int{1, 3} {
		if got := lb.connections.Count(backends[index]); got != want {
			t.Fatalf("backend %d has %d mappings, want %d", index, got, want)
		}
		if backends[index].ActiveConnections != 0 {
			t.Fatal("the test must reserve mappings before a backend handshake completes")
		}
	}

	// Disabling A changes only future choices; its original SYN still follows A.
	zero, _ := algorithms.NewWeight(0)
	if err := lb.SetBackendManualWeight(backends[0], zero); err != nil {
		t.Fatal(err)
	}
	lb.HandleClientPacket(&firstSYN)
	if selected, err := lb.Route(first); err != nil || selected != backends[0] {
		t.Fatal("a weight update moved the existing mapping")
	}
}
