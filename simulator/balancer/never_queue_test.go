package balancer

import (
	"testing"

	"load-balancer/algorithms"
	"load-balancer/model"
)

// Unanswered SYNs reserve A then B before either TCP handshake completes.
// With both occupied, the third mapping uses SED and prefers the stronger B.
func TestNeverQueueReservesIdleBackendsBeforeHandshake(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	lb.SetAlgorithm(&algorithms.NeverQueue{})
	small, _ := algorithms.NewWeight(0.25)
	if err := lb.SetBackendManualWeight(backends[0], small); err != nil {
		t.Fatal(err)
	}
	first := routingClient(t, lb, 40000)
	firstKey := first.Key()
	firstSYN := model.Packet{Key: &firstKey, Flag: model.FlagSYN}
	lb.HandleClientPacket(&firstSYN)
	lb.HandleClientPacket(&firstSYN)
	for index := range 2 {
		endpoint := routingClient(t, lb, uint16(40001+index))
		endpointKey := endpoint.Key()
		lb.HandleClientPacket(&model.Packet{Key: &endpointKey, Flag: model.FlagSYN})
	}
	if lb.connections.Count(backends[0]) != 1 || lb.connections.Count(backends[1]) != 2 {
		t.Fatal("idle reservations or the later SED fallback selected the wrong counts")
	}
	if backends[0].ActiveConnections != 0 || backends[1].ActiveConnections != 0 {
		t.Fatal("the test unexpectedly completed a backend handshake")
	}

	// An explicit-zero update affects new mappings, leaving the first route pinned.
	zero, _ := algorithms.NewWeight(0)
	if err := lb.SetBackendManualWeight(backends[0], zero); err != nil {
		t.Fatal(err)
	}
	lb.HandleClientPacket(&firstSYN)
	if selected, err := lb.Route(first); err != nil || selected != backends[0] {
		t.Fatal("a weight update or retry moved the existing mapping")
	}
}
