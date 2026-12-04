package engine_test

import (
	"reflect"
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/test-support/event-test"
)

// A packet registered first still sees the configuration and resource phase
// that begin at its timestamp, even when the resource event is registered later.
func TestResourceBoundariesFollowConfigurationAndPrecedePackets(t *testing.T) {
	e := engine.New(3 * time.Millisecond)
	var order []string
	eventtest.At(e, 2*time.Millisecond, func() { order = append(order, "packet") })
	eventtest.ResourceAfter(e, time.Millisecond, func() {
		eventtest.ResourceAfter(e, time.Millisecond, func() { order = append(order, "resource") })
	})
	eventtest.ConfigurationAt(e, 2*time.Millisecond, func() { order = append(order, "configuration") })
	if err := e.RunUntil(2 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(order, []string{"configuration", "resource", "packet"}) {
		t.Fatalf("boundary order=%v", order)
	}
}
