package client

import (
	"slices"
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
)

// A new flood started while emitting SYN keeps the emitting flood's next step.
func TestReentrantSYNFloodKeepsEachInvocation(t *testing.T) {
	e := engine.New(time.Second)
	c := NewClient(
		e,
		packetmodel.MustParseIPv4("10.0.0.1"),
		1000,
		packetmodel.MustParseIPv4("10.0.0.2"),
		80,
		packetmodel.TCP,
	)
	t.Cleanup(c.Shutdown)
	var sentAt []time.Duration
	c.SetSender(func(packet packetmodel.Packet) {
		if packet.Flag&packetmodel.FlagSYN == 0 {
			t.Fatal("SYN flood emitted another packet type")
		}
		sentAt = append(sentAt, e.Now())
		if len(sentAt) == 1 {
			c.FloodSyn(1, time.Millisecond)
		}
	})
	c.FloodSyn(2, time.Millisecond)
	if err := e.RunUntil(time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(sentAt, []time.Duration{0, 0, time.Millisecond}) {
		t.Fatalf("reentrant floods emitted SYNs at %v", sentAt)
	}
	if e.Pending() != 0 || len(c.floodSteps) != 0 {
		t.Fatal("completed floods retained scheduled steps")
	}
}
