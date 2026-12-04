package simulation

import (
	"math/rand"
	"reflect"
	"testing"
	"time"

	"load-balancer/algorithms"
	"load-balancer/engine"
	network "load-balancer/internal/network/links"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/balancer"
	"load-balancer/nodes/client"
	"load-balancer/nodes/server"
)

// An unchanged packet keeps its address across ingress and routing.
// Adding CE creates one copy; another marked hop reuses that already-marked copy.
func TestDeliveryCopiesOnlyForANewCongestionMark(t *testing.T) {
	for _, test := range []struct {
		name     string
		original packetmodel.ECNCodepoint
		marked   bool
		wantCopy bool
	}{
		{name: "unmarked", original: packetmodel.ECT0},
		{name: "new CE mark", original: packetmodel.ECT0, marked: true, wantCopy: true},
		{name: "already CE", original: packetmodel.CE, marked: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			e := engine.New(time.Millisecond)
			lb := balancer.NewLoadBalancer(
				e, balancer.LBModeNAT, &algorithms.RoundRobin{}, rand.New(rand.NewSource(1)),
			)
			t.Cleanup(lb.Shutdown)

			endpoint := client.NewClient(e, packetmodel.IPv4FromOctets(192, 0, 2, 1), 40000, LoadBalancerVirtualIP, 80, packetmodel.TCP)
			if err := lb.AddClient(endpoint, testClientOutput(func(*packetmodel.Packet) {})); err != nil {
				t.Fatal(err)
			}

			// Observe the pointer after the shared input and LB processing.
			var received *packetmodel.Packet
			backend := server.NewServer(e, "backend", "backend", "10.0.0.1", 80, 0, 1, 100)
			if err := lb.AddServer(backend, testBackendOutput(func(packet *packetmodel.Packet) { received = packet })); err != nil {
				t.Fatal(err)
			}
			if _, err := lb.Route(endpoint); err != nil {
				t.Fatal(err)
			}

			ingress := network.NewIngress(network.NewLink(e, network.Config{
				BandwidthBitsPerSecond: 1_000_000_000,
				PacketTravelTime:       time.Nanosecond,
				QueueCapacity:          2,
			}, nil))
			world := &World{engine: e, lb: lb, clientIngress: ingress.AddInput()}
			target := &deliveryTarget{
				world: world, kind: deliveryClientAccess,
				next: &deliveryTarget{world: world, client: endpoint, kind: deliveryClientIngress},
			}
			endpointKey := endpoint.Key()
			original := &packetmodel.Packet{
				Key: &endpointKey, Flag: packetmodel.FlagACK,
				ECN:            packetmodel.ECN{Codepoint: test.original},
				SACKBlocks:     &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{{Start: 10, End: 20}},
				SACKBlockCount: 1,
			}
			before := *original
			blocks := *original.SACKBlocks
			before.SACKBlocks = &blocks

			// Simulate access-link arrival, including that physical copy's CE decision.
			target.DeliverPacket(original, nil, test.marked)
			if err := e.RunUntil(time.Microsecond); err != nil {
				t.Fatal(err)
			}
			if received == nil {
				t.Fatal("packet did not reach the backend output")
			}
			if copied := received != original; copied != test.wantCopy {
				t.Fatalf("copied=%v, want %v", copied, test.wantCopy)
			}
			if !reflect.DeepEqual(*original, before) {
				t.Fatal("delivery changed the original packet")
			}

			want := before
			if test.marked {
				want.ECN.Codepoint = packetmodel.CE
			}
			if !reflect.DeepEqual(*received, want) {
				t.Fatalf("received=%+v, want %+v", *received, want)
			}
		})
	}
}
