package balancer

import (
	"math/rand"
	"testing"
	"time"

	"load-balancer/algorithms"
	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/balancer/internal/connections"
	"load-balancer/nodes/client"
	"load-balancer/nodes/server"
	"load-balancer/internal/test-support/event-test"
)

func TestMappingTimeoutsAreIndependent(t *testing.T) {
	custom := TimeoutConfig{
		HalfOpen: 7 * time.Second, Established: 11 * time.Second,
		Closing: 16 * time.Second, Reset: 21 * time.Second,
	}
	for _, phase := range []struct {
		name         string
		packet       packetmodel.Packet
		defaultSweep time.Duration
		customSweep  time.Duration
		disabled     TimeoutConfig
	}{
		{"half open", packetmodel.Packet{Flag: packetmodel.FlagSYN}, 5 * time.Second, 10 * time.Second,
			TimeoutConfig{Established: time.Second, Closing: time.Second, Reset: time.Second}},
		{"established", packetmodel.Packet{Flag: packetmodel.FlagACK}, 50 * time.Second, 15 * time.Second,
			TimeoutConfig{HalfOpen: time.Second, Closing: time.Second, Reset: time.Second}},
		{"closing", packetmodel.Packet{Flag: packetmodel.FlagFIN | packetmodel.FlagACK}, 120 * time.Second, 20 * time.Second,
			TimeoutConfig{HalfOpen: time.Second, Established: time.Second, Reset: time.Second}},
		{"reset", packetmodel.Packet{Flag: packetmodel.FlagRST}, 10 * time.Second, 25 * time.Second,
			TimeoutConfig{HalfOpen: time.Second, Established: time.Second, Closing: time.Second}},
	} {
		t.Run(phase.name, func(t *testing.T) {
			for _, policy := range []struct {
				name    string
				config  *TimeoutConfig
				sweep   time.Duration
				expires bool
			}{
				{"default", nil, phase.defaultSweep, true},
				{"custom", &custom, phase.customSweep, true},
				{"disabled", &phase.disabled, 180 * time.Second, false},
			} {
				t.Run(policy.name, func(t *testing.T) {
					fixture := newMappingFixture(t, policy.config)
					fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagSYN})
					fixture.sendClient(phase.packet)
					fixture.runUntil(t, policy.sweep-time.Nanosecond)
					if fixture.lb.connections.Backend(fixture.endpoint.Key()) != fixture.backend {
						t.Fatal("route expired before its cleanup sweep")
					}
					fixture.runUntil(t, policy.sweep)
					if got := fixture.lb.connections.Backend(fixture.endpoint.Key()) != nil; got == policy.expires {
						t.Fatalf("route present = %v, want expiry = %v", got, policy.expires)
					}
					if fixture.lb.GetClient(fixture.endpoint.Key()) != fixture.endpoint ||
						fixture.endpoint.IsTerminated() || fixture.backend.Killed {
						t.Fatal("mapping cleanup removed a registration or stopped an endpoint")
					}
				})
			}
		})
	}
}

func TestMappingTimeoutChangesUseExistingActivityAtNextSweep(t *testing.T) {
	for _, phase := range []struct {
		name   string
		packet packetmodel.Packet
		phase  connections.Phase
	}{
		{"half open", packetmodel.Packet{Flag: packetmodel.FlagSYN}, connections.HalfOpen},
		{"established", packetmodel.Packet{Flag: packetmodel.FlagACK}, connections.Established},
		{"closing", packetmodel.Packet{Flag: packetmodel.FlagFIN | packetmodel.FlagACK}, connections.Closing},
		{"reset", packetmodel.Packet{Flag: packetmodel.FlagRST}, connections.Reset},
	} {
		t.Run(phase.name, func(t *testing.T) {
			for _, change := range []struct {
				name      string
				initial   time.Duration
				timeout   time.Duration
				expiresAt time.Duration
			}{
				{"shorter", 20 * time.Second, 2 * time.Second, 5 * time.Second},
				{"longer", 2 * time.Second, 7 * time.Second, 10 * time.Second},
				{"disabled", 2 * time.Second, 0, 0},
			} {
				t.Run(change.name, func(t *testing.T) {
					config := TimeoutConfig{
						HalfOpen: change.initial, Established: change.initial,
						Closing: change.initial, Reset: change.initial,
					}
					fixture := newMappingFixture(t, &config)
					fixture.runUntil(t, time.Second)
					fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagSYN})
					fixture.sendClient(phase.packet)
					key := fixture.endpoint.Key()
					state := fixture.lb.connections.Connection(key)
					before := *state
					if before.Phase != phase.phase || before.LastActivity != time.Second {
						t.Fatalf("initial mapping = %+v, want phase %v and activity at 1 s", before, phase.phase)
					}
					assertMapping := func(present bool) {
						t.Helper()
						if got := fixture.lb.connections.Backend(key); (got != nil) != present || (present && got != fixture.backend) {
							t.Fatalf("route = %v, want present = %v and original backend", got, present)
						}
						if got := fixture.lb.connections.Connection(key); present {
							if got != state || *got != before {
								t.Fatalf("timeout update or cleanup changed retained mapping: %+v", got)
							}
						} else if got != nil {
							t.Fatalf("expired mapping state remains: %+v", got)
						}
						if fixture.lb.GetClient(key) != fixture.endpoint || fixture.endpoint.IsTerminated() || fixture.backend.Killed {
							t.Fatal("timeout update or cleanup removed a registration or stopped an endpoint")
						}
					}

					// Apply between sweeps, when a short timeout can already be overdue.
					fixture.runUntil(t, 4*time.Second)
					switch phase.phase {
					case connections.HalfOpen:
						config.HalfOpen = change.timeout
					case connections.Established:
						config.Established = change.timeout
					case connections.Closing:
						config.Closing = change.timeout
					case connections.Reset:
						config.Reset = change.timeout
					}
					fixture.lb.SetMappingTimeouts(config)
					if fixture.lb.timeouts != config {
						t.Fatalf("timeouts = %+v, want %+v", fixture.lb.timeouts, config)
					}
					assertMapping(true)
					fixture.runUntil(t, 5*time.Second-time.Nanosecond)
					assertMapping(true)
					for _, sweep := range []time.Duration{5 * time.Second, 10 * time.Second, 15 * time.Second} {
						fixture.runUntil(t, sweep)
						assertMapping(change.expiresAt == 0 || sweep < change.expiresAt)
					}
				})
			}
		})
	}
}

func TestPreparedMappingTimeoutsValidateBeforeApplying(t *testing.T) {
	initial := TimeoutConfig{
		HalfOpen: 20 * time.Second, Established: 20 * time.Second,
		Closing: 20 * time.Second, Reset: 20 * time.Second,
	}
	fixture := newMappingFixture(t, &initial)
	fixture.runUntil(t, time.Second)
	fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagSYN})
	fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagACK})
	key := fixture.endpoint.Key()
	state := fixture.lb.connections.Connection(key)
	before := *state
	for _, invalid := range []TimeoutConfig{
		{HalfOpen: -time.Nanosecond},
		{Established: -time.Nanosecond},
		{Closing: -time.Nanosecond},
		{Reset: -time.Nanosecond},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("preparing invalid timeouts %+v did not panic", invalid)
				}
			}()
			fixture.lb.PrepareMappingTimeouts(invalid)
		}()
	}
	config := TimeoutConfig{Established: 2 * time.Second}
	prepared := fixture.lb.PrepareMappingTimeouts(config)
	config.Established = 0
	fixture.runUntil(t, 5*time.Second)
	if fixture.lb.timeouts != initial || fixture.lb.connections.Backend(key) != fixture.backend ||
		fixture.lb.connections.Connection(key) != state || *state != before {
		t.Fatal("preparing timeout changes mutated the active configuration or mapping")
	}
	fixture.runUntil(t, 6*time.Second)
	prepared.Apply()
	if fixture.lb.timeouts.Established != 2*time.Second || fixture.lb.connections.Backend(key) != fixture.backend ||
		fixture.lb.connections.Connection(key) != state || *state != before {
		t.Fatal("applying prepared timeouts lost the prepared value or changed the mapping immediately")
	}
	fixture.runUntil(t, 10*time.Second)
	if fixture.lb.connections.Backend(key) != nil || fixture.lb.connections.Connection(key) != nil {
		t.Fatal("the next sweep did not apply the prepared timeout to existing activity")
	}
	if fixture.lb.GetClient(key) != fixture.endpoint || fixture.endpoint.IsTerminated() || fixture.backend.Killed {
		t.Fatal("applying prepared timeouts removed a registration or stopped an endpoint")
	}
}

// Traffic may refresh a mapping after its nominal deadline and before the next sweep.
// The observation belongs to LB input, even when chaos drops or delays its output.
func TestMappingRefreshesBothDirectionsBeforeChaosAndCleanup(t *testing.T) {
	for _, direction := range []string{"client", "backend"} {
		t.Run(direction, func(t *testing.T) {
			for _, chaos := range []struct {
				name   string
				config ChaosConfig
			}{
				{"dropped", ChaosConfig{PacketDropRate: 1}},
				{"delayed", ChaosConfig{Latency: 2 * time.Second}},
			} {
				t.Run(chaos.name, func(t *testing.T) {
					fixture := newMappingFixture(t, &TimeoutConfig{Established: 3 * time.Second})
					fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagSYN})
					fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagACK})
					fixture.runUntil(t, 4*time.Second)
					fixture.lb.SetChaosConfig(&chaos.config)
					endpointKey := fixture.endpoint.Key()
					packet := packetmodel.Packet{Key: &endpointKey, Flag: packetmodel.FlagACK}
					before := len(fixture.toBackend) + len(fixture.toClient)
					if direction == "client" {
						fixture.lb.HandleClientPacket(&packet)
					} else {
						fixture.lb.HandleServerPacket(fixture.backend, &packet)
					}
					if state := fixture.lb.connections.Connection(*packet.Key); state == nil || state.LastActivity != 4*time.Second {
						t.Fatalf("input did not refresh activity: %+v", state)
					}
					fixture.runUntil(t, 5*time.Second)
					if fixture.lb.connections.Backend(*packet.Key) != fixture.backend {
						t.Fatal("sweep ignored the packet that arrived after the nominal deadline")
					}
					if len(fixture.toBackend)+len(fixture.toClient) != before {
						t.Fatal("chaos did not withhold the output")
					}
					fixture.runUntil(t, 10*time.Second)
					if fixture.lb.connections.Backend(*packet.Key) != nil {
						t.Fatal("an idle mapping survived its later cleanup sweep")
					}
				})
			}
		})
	}
}

func TestMappingCleanupAndEqualTimePacketFollowEventOrder(t *testing.T) {
	for _, packetFirst := range []bool{true, false} {
		name := "cleanup first"
		if packetFirst {
			name = "packet first"
		}
		t.Run(name, func(t *testing.T) {
			fixture := newMappingFixture(t, &TimeoutConfig{Established: 10 * time.Second})
			fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagSYN})
			fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagACK})
			schedulePacket := func() {
				eventtest.At(fixture.engine, 10*time.Second, func() { fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagACK}) })
			}
			// The sweep at 5 s schedules the sweep at 10 s with its next EventID.
			if packetFirst {
				schedulePacket()
			}
			fixture.runUntil(t, 5*time.Second)
			if !packetFirst {
				schedulePacket()
			}
			fixture.runUntil(t, 10*time.Second)
			if got := fixture.lb.connections.Backend(fixture.endpoint.Key()) != nil; got != packetFirst {
				t.Fatalf("route present = %v, packet first = %v", got, packetFirst)
			}
		})
	}
}

func TestMappingAllocationRequiresPureClientSYN(t *testing.T) {
	for _, packet := range []packetmodel.Packet{
		{Flag: packetmodel.FlagSYN, Size: 1},
		{Flag: packetmodel.FlagSYN | packetmodel.FlagPSH},
		{Flag: packetmodel.FlagSYN | packetmodel.FlagFIN},
		{Flag: packetmodel.FlagSYN | packetmodel.FlagRST},
		{Flag: packetmodel.FlagSYN | packetmodel.FlagACK},
		{Flag: packetmodel.FlagACK},
		{Flag: packetmodel.FlagACK | packetmodel.FlagPSH, Size: 10},
		{Flag: packetmodel.FlagFIN | packetmodel.FlagACK},
		{Flag: packetmodel.FlagRST},
	} {
		fixture := newMappingFixture(t, nil)
		fixture.sendClient(packet)
		if fixture.lb.connections.StateCount() != 0 || len(fixture.toBackend) != 0 {
			t.Fatalf("packet %+v allocated or forwarded without a route", packet)
		}
	}
}

func TestUnmatchedPacketsDoNotRefreshMapping(t *testing.T) {
	fixture := newMappingFixture(t, nil)
	fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagSYN})
	fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagACK})
	key := fixture.endpoint.Key()
	before := *fixture.lb.connections.Connection(key)
	fixture.runUntil(t, 2*time.Second)
	other := server.NewServer(fixture.engine, "other", "Other", "10.0.0.2", 80, 0, 1, 100)
	fixture.lb.HandleServerPacket(other, &packetmodel.Packet{Key: &key, Flag: packetmodel.FlagRST})
	unknown := client.NewClient(
		fixture.engine,
		packetmodel.MustParseIPv4("192.0.0.2"),
		40001,
		packetmodel.MustParseIPv4("198.18.0.1"),
		80,
		packetmodel.TCP,
	).Key()
	fixture.lb.HandleClientPacket(&packetmodel.Packet{Key: &unknown, Flag: packetmodel.FlagSYN})
	fixture.lb.HandleServerPacket(fixture.backend, &packetmodel.Packet{Key: &unknown, Flag: packetmodel.FlagRST})
	if got := *fixture.lb.connections.Connection(key); got != before || fixture.lb.connections.StateCount() != 1 {
		t.Fatalf("unmatched traffic changed the mapping: %+v", got)
	}
	if len(fixture.toBackend) != 2 || len(fixture.toClient) != 0 {
		t.Fatal("unmatched traffic was forwarded")
	}

	// Unsupported traffic on an existing route still reaches the endpoint for validation.
	fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagRST | packetmodel.FlagACK, Size: 1})
	if got := *fixture.lb.connections.Connection(key); got != before || len(fixture.toBackend) != 3 {
		t.Fatal("an unsupported shape changed LB state or bypassed endpoint forwarding")
	}
}

func TestSameKeySYNKeepsTerminalMappingPinned(t *testing.T) {
	for _, terminal := range []packetmodel.Flag{packetmodel.FlagFIN | packetmodel.FlagACK, packetmodel.FlagRST} {
		fixture := newMappingFixture(t, nil)
		other := server.NewServer(fixture.engine, "other", "Other", "10.0.0.2", 80, 0, 1, 100)
		otherPackets := 0
		if err := fixture.lb.AddServer(other, testBackendOutput(func(*packetmodel.Packet) { otherPackets++ })); err != nil {
			t.Fatal(err)
		}
		fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagSYN})
		fixture.sendClient(packetmodel.Packet{Flag: terminal})
		state := fixture.lb.connections.Connection(fixture.endpoint.Key())
		phase := state.Phase
		fixture.runUntil(t, time.Second)
		fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagSYN})
		if fixture.lb.connections.Backend(fixture.endpoint.Key()) != fixture.backend ||
			fixture.lb.connections.Connection(fixture.endpoint.Key()) != state || state.Phase != phase ||
			state.LastActivity != time.Second || otherPackets != 0 || len(fixture.toBackend) != 3 {
			t.Fatal("same-key SYN replaced a terminal mapping or changed its pinned backend")
		}
	}
}

type mappingFixture struct {
	engine    *engine.Engine
	lb        *LoadBalancer
	endpoint  *client.Client
	backend   *server.Server
	toBackend []packetmodel.Packet
	toClient  []packetmodel.Packet
}

func newMappingFixture(t *testing.T, config *TimeoutConfig) *mappingFixture {
	t.Helper()
	fixture := &mappingFixture{engine: engine.New(200 * time.Second)}
	fixture.lb = NewLoadBalancer(fixture.engine, LBModeNAT, &algorithms.RoundRobin{},
		rand.New(rand.NewSource(1)))
	t.Cleanup(fixture.lb.Shutdown)
	if config != nil {
		fixture.lb.SetMappingTimeouts(*config)
	}
	fixture.backend = server.NewServer(fixture.engine, "one", "Backend", "10.0.0.1", 80, 0, 1, 100)
	if err := fixture.lb.AddServer(fixture.backend, testBackendOutput(func(packet *packetmodel.Packet) {
		fixture.toBackend = append(fixture.toBackend, *packet)
	})); err != nil {
		t.Fatal(err)
	}
	wireDirectProbes(t, fixture.lb, fixture.backend)
	fixture.endpoint = client.NewClient(
		fixture.engine,
		packetmodel.MustParseIPv4("192.0.0.1"),
		40000,
		packetmodel.MustParseIPv4("198.18.0.1"),
		80,
		packetmodel.TCP,
	)
	if err := fixture.lb.AddClient(fixture.endpoint, testClientOutput(func(packet *packetmodel.Packet) {
		fixture.toClient = append(fixture.toClient, *packet)
	})); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func (fixture *mappingFixture) sendClient(packet packetmodel.Packet) {
	endpointKey := fixture.endpoint.Key()
	packet.Key = &endpointKey
	fixture.lb.HandleClientPacket(&packet)
}

func (fixture *mappingFixture) runUntil(t *testing.T, until time.Duration) {
	t.Helper()
	if err := fixture.engine.RunUntil(until); err != nil {
		t.Fatal(err)
	}
}
