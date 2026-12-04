package balancer

import (
	"fmt"
	"math/rand"
	"testing"
	"time"

	"load-balancer/algorithms"
	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/client"
	"load-balancer/nodes/server"
)

// routingBackends registers real hosts without exchanging TCP packets.
// Each limit is the capacity initially advertised to this LB.
func routingBackends(t *testing.T, limits ...uint32) (*LoadBalancer, []*server.Server) {
	t.Helper()
	e := engine.New(time.Second)
	lb := NewLoadBalancer(e, LBModeNAT, &algorithms.RoundRobin{}, rand.New(rand.NewSource(1)))
	t.Cleanup(lb.Shutdown)
	backends := make([]*server.Server, 0, len(limits))
	for index, limit := range limits {
		id := fmt.Sprintf("backend-%d", index)
		address := fmt.Sprintf("10.0.0.%d", index+1)
		backend := server.NewServer(e, id, id, address, 80, 0, 1, 100)
		backend.MaxConnections = limit
		if err := lb.AddServer(backend, testBackendOutput(func(*packetmodel.Packet) {})); err != nil {
			t.Fatal(err)
		}
		wireDirectProbes(t, lb, backend)
		backends = append(backends, backend)
	}
	return lb, backends
}

func routingClient(t *testing.T, lb *LoadBalancer, port uint16) *client.Client {
	t.Helper()
	endpoint := client.NewClient(
		lb.engine,
		packetmodel.MustParseIPv4("192.0.0.1"),
		port,
		packetmodel.MustParseIPv4("198.18.0.1"),
		80,
		packetmodel.TCP,
	)
	if err := lb.AddClient(endpoint, testClientOutput(func(*packetmodel.Packet) {})); err != nil {
		t.Fatal(err)
	}
	return endpoint
}

func TestPreparedAlgorithmDoesNotSelectOrChangeRoutes(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	first := routingClient(t, lb, 40000)
	if _, err := lb.Route(first); err != nil {
		t.Fatal(err)
	}
	previous := lb.GetAlgorithm()
	rng := rand.New(rand.NewSource(23))
	reference := rand.New(rand.NewSource(23))
	selection := &algorithms.Random{RNG: rng}
	prepared := lb.PrepareAlgorithm(selection)
	if lb.GetAlgorithm() != previous {
		t.Fatal("preparing an algorithm installed it before the commit")
	}
	prepared.Apply()
	if lb.GetAlgorithm() != selection || lb.connections.Backend(first.Key()) != backends[0] {
		t.Fatal("applying a prepared algorithm changed an existing route or installed another selector")
	}
	if selected, err := lb.Route(routingClient(t, lb, 40001)); err != nil || selected != backends[reference.Intn(len(backends))] {
		t.Fatalf("the prepared selector did not use the original RNG sequence: %v, %v", selected, err)
	}
	if got, want := rng.Int63(), reference.Int63(); got != want {
		t.Fatal("algorithm preparation or application consumed a random draw")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("nil algorithm preparation did not fail before application")
			}
		}()
		lb.PrepareAlgorithm(nil)
	}()
	if lb.GetAlgorithm() != selection {
		t.Fatal("failed algorithm preparation changed the selector")
	}
}

// A one-slot backend has room for one LB mapping, regardless of the host's
// independent established-TCP counter. A half-open mapping occupies that slot too.
func TestRouteUsesLBMappingsInsteadOfBackendTCPCount(t *testing.T) {
	lb, backends := routingBackends(t, 1)
	backend := backends[0]
	backend.ActiveConnections = 100
	first := routingClient(t, lb, 40000)

	selected, err := lb.Route(first)
	if err != nil || selected != backend {
		t.Fatalf("first mapping selected %v, err=%v", selected, err)
	}

	// Clearing the host counter does not release a mapping owned by the LB.
	backend.ActiveConnections = 0
	second := routingClient(t, lb, 40001)
	if _, err := lb.Route(second); err == nil {
		t.Fatal("the second client bypassed the LB's one-mapping limit")
	}
}

// Changing a host field does not instantly update the LB's registered settings.
func TestRouteRetainsRegistrationTimeCapacity(t *testing.T) {
	lb, backends := routingBackends(t, 1)
	backends[0].MaxConnections = 0
	if _, err := lb.Route(routingClient(t, lb, 40000)); err != nil {
		t.Fatal(err)
	}
	if _, err := lb.Route(routingClient(t, lb, 40001)); err == nil {
		t.Fatal("routing read the host's new unlimited setting instead of the registered limit")
	}
}

// fixedCandidate exposes what the LB passes to an algorithm and returns one index.
type fixedCandidate struct {
	index      int
	context    algorithms.SelectionContext
	candidates []algorithms.Candidate
	selections int
}

func (selection *fixedCandidate) Pick(
	context algorithms.SelectionContext,
	candidates []algorithms.Candidate,
) (int, error) {
	selection.context = context
	selection.candidates = append([]algorithms.Candidate(nil), candidates...)
	selection.selections++
	return selection.index, nil
}

// With the middle backend unhealthy, candidate 1 must identify backend 2.
func TestRouteResolvesIndexWithinHealthyCandidates(t *testing.T) {
	lb, backends := routingBackends(t, 1, 2, 3)
	lb.health.Get(backends[1]).Healthy = false
	selection := &fixedCandidate{index: 1}
	lb.algo = selection

	endpoint := routingClient(t, lb, 40000)
	selected, err := lb.Route(endpoint)
	if err != nil || selected != backends[2] {
		t.Fatalf("filtered index 1 selected %v, err=%v", selected, err)
	}
	if len(selection.candidates) != 2 || selection.candidates[0].MaxConnections != 1 ||
		selection.candidates[1].MaxConnections != 3 {
		t.Fatalf("candidates do not follow healthy backend order: %+v", selection.candidates)
	}
	if selection.context.FlowKey != endpoint.Key() {
		t.Fatalf("selection received another flow: %+v", selection.context.FlowKey)
	}
	if selection.candidates[0].ID != backends[0].ID || selection.candidates[1].ID != backends[2].ID {
		t.Fatalf("filtered candidates lost their backend identities: %+v", selection.candidates)
	}
}

// Selecting the same connection twice keeps one reservation. The next new
// connection sees that reservation even though no handshake packets were exchanged.
func TestRouteSelectsOnceAndReservesBeforeNextConnection(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	selection := &fixedCandidate{index: 1}
	lb.algo = selection
	first := routingClient(t, lb, 40000)

	if _, err := lb.Route(first); err != nil {
		t.Fatal(err)
	}
	if selected, err := lb.Route(first); err != nil || selected != backends[1] {
		t.Fatalf("repeated routing changed the backend: %v, %v", selected, err)
	}
	if selection.selections != 1 || lb.connections.Count(backends[1]) != 1 {
		t.Fatal("the existing mapping triggered another selection or reservation")
	}

	// No SYN-ACK arrived, but the selected backend already owns one LB mapping.
	second := routingClient(t, lb, 40001)
	if _, err := lb.Route(second); err != nil {
		t.Fatal(err)
	}
	if selection.context.FlowKey != second.Key() || selection.selections != 2 {
		t.Fatal("the next selection did not receive the new connection's context")
	}
	if selection.candidates[0].MappedConnections != 0 || selection.candidates[1].MappedConnections != 1 {
		t.Fatalf("selection missed the earlier reservation: %+v", selection.candidates)
	}
	if backends[1].ActiveConnections != 0 {
		t.Fatal("the test unexpectedly completed a backend handshake")
	}
}

// IDs deliberately sort in the opposite order; RR must retain registration order.
func TestRouteKeepsRegistrationOrderWithStableIDs(t *testing.T) {
	lb, _ := routingBackends(t)
	for index, id := range []string{"backend-z", "backend-a"} {
		address := fmt.Sprintf("10.0.0.%d", index+1)
		backend := server.NewServer(lb.engine, id, id, address, 80, 0, 1, 100)
		if err := lb.AddServer(backend, testBackendOutput(func(*packetmodel.Packet) {})); err != nil {
			t.Fatal(err)
		}
	}

	for index, wantID := range []string{"backend-z", "backend-a", "backend-z"} {
		endpoint := routingClient(t, lb, uint16(40000+index))
		selected, err := lb.Route(endpoint)
		if err != nil || selected.ID != wantID {
			t.Fatalf("selection %d = %v, %v; want %s", index, selected, err, wantID)
		}
	}
}

// A bad algorithm result must fail before any mapping is stored.
func TestRouteRejectsUnknownCandidateIndex(t *testing.T) {
	for _, index := range []int{-1, 2, 100} {
		t.Run(fmt.Sprintf("index_%d", index), func(t *testing.T) {
			lb, backends := routingBackends(t, 1, 1)
			lb.algo = &fixedCandidate{index: index}
			if _, err := lb.Route(routingClient(t, lb, 40000)); err == nil {
				t.Fatal("invalid algorithm result was accepted")
			}
			if lb.connections.RouteCount() != 0 || lb.connections.StateCount() != 0 ||
				lb.connections.Count(backends[0]) != 0 || lb.connections.Count(backends[1]) != 0 {
				t.Fatal("invalid selection left a partial mapping")
			}
		})
	}
}
