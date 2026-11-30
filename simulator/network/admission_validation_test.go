package network

import (
	"math"
	"testing"
	"time"

	"load-balancer/engine"
)

func TestSerializationValidationBoundaries(t *testing.T) {
	const scale = 8_000_000_000
	const bound = math.MaxInt64 / scale
	// At this size and scale-1 bits/s the quotient is MaxInt64 with a remainder.
	const roundingOverflow = math.MaxInt64 - bound
	for _, test := range []struct {
		name string
		size int
		rate int64
		fits bool
	}{
		{"zero", 0, 1, true},
		{"below guard", bound - 1, 1, true},
		{"at guard", bound, 1, true},
		{"above guard overflows", bound + 1, 1, false},
		{"above guard fits", bound + 1, 2, true},
		{"exact maximum", math.MaxInt64, scale, true},
		{"rounded maximum", roundingOverflow - 1, scale - 1, true},
		{"rounding overflows", roundingOverflow, scale - 1, false},
		{"maximum size and rate", math.MaxInt64, math.MaxInt64, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			panicked := recoveredSerializationPanic(func() { validateSerializationDuration(test.size, test.rate) })
			if (panicked == nil) != test.fits {
				t.Fatalf("validation panic = %v, representable = %v", panicked, test.fits)
			}
			if !test.fits && panicked != "network: packet serialization duration overflows" {
				t.Fatalf("unexpected overflow panic: %v", panicked)
			}
		})
	}

	// Invalid helper inputs retain the original arithmetic's result and panic.
	for _, input := range []struct {
		size int
		rate int64
	}{{-1, 1}, {-1, math.MaxInt64}, {0, 0}, {1, 0}, {1, -1}} {
		oldPanic := recoveredSerializationPanic(func() { serializationDuration(input.size, input.rate) })
		newPanic := recoveredSerializationPanic(func() { validateSerializationDuration(input.size, input.rate) })
		if oldPanic != newPanic {
			t.Fatalf("size=%d rate=%d: panic changed from %v to %v", input.size, input.rate, oldPanic, newPanic)
		}
	}
}

func recoveredSerializationPanic(call func()) (value any) {
	defer func() { value = recover() }()
	call()
	return nil
}

func TestSerializationOverflowPrecedesFullQueueRejection(t *testing.T) {
	for _, kind := range []string{"link", "input", "output", "forwarding"} {
		t.Run(kind, func(t *testing.T) {
			e := engine.New(time.Second)
			rate := int64(1)
			if kind == "forwarding" {
				rate = math.MaxInt64
			}
			link := NewLink(e, Config{BandwidthBitsPerSecond: rate}, nil)
			var queue deliveryQueue = link
			var ingress *Ingress
			var egress *Egress
			switch kind {
			case "input":
				ingress = NewIngress(link)
				queue = ingress.AddInput()
			case "output", "forwarding":
				egress = NewEgress(e, 1)
				queue = egress.AddOutput(link)
			}
			if !queue.TransmitECN(1, NotCapable, func(bool) {}) {
				t.Fatal("the first packet should start with zero waiting capacity")
			}
			before, physicalBefore, pending := queue.Stats(), link.Stats(), e.Pending()
			var ingressBefore Stats
			var forwardingBefore ForwardingStats
			if ingress != nil {
				ingressBefore = ingress.Stats()
			}
			if egress != nil {
				forwardingBefore = egress.Stats()
			}
			const oversized = math.MaxInt64/8_000_000_000 + 1
			panicked := recoveredSerializationPanic(func() { queue.TransmitECN(oversized, NotCapable, func(bool) {}) })
			if panicked != "network: packet serialization duration overflows" {
				t.Fatalf("full queue hid serialization overflow: %v", panicked)
			}
			if queue.Stats() != before || link.Stats() != physicalBefore || e.Pending() != pending ||
				(ingress != nil && ingress.Stats() != ingressBefore) ||
				(egress != nil && egress.Stats() != forwardingBefore) {
				t.Fatal("invalid admission changed counters or scheduled work")
			}
		})
	}
}
