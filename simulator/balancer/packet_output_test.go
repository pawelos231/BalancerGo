package balancer

import (
	"testing"
	"time"

	"load-balancer/client"
	"load-balancer/host"
	"load-balancer/internal/testsupport/packettransport"
	"load-balancer/model"
	"load-balancer/network"
	"load-balancer/server"
)

func testClientOutput(send func(*model.Packet)) *PacketOutput {
	return NewPacketOutput(
		packettransport.ImmediatePacketLink{},
		packettransport.PacketReceiverFunc(send),
		OutputToClient,
	)
}

func testBackendOutput(send func(*model.Packet)) *PacketOutput {
	return NewPacketOutput(
		packettransport.ImmediatePacketLink{},
		packettransport.PacketReceiverFunc(send),
		OutputToBackend,
	)
}

// Swapping the two output directions must fail before either endpoint is registered.
func TestPacketOutputRegistrationRejectsWrongDirection(t *testing.T) {
	lb, _ := routingBackends(t)
	endpoint := client.NewClient(
		lb.engine,
		model.MustParseIPv4("192.0.0.1"),
		40000,
		model.MustParseIPv4("198.18.0.1"),
		80,
		model.TCP,
	)
	backend := server.NewServer(lb.engine, "backend", "Backend", "10.0.0.1", 80, 0, 1, 100)
	if err := lb.AddClient(endpoint, testBackendOutput(func(*model.Packet) {})); err == nil {
		t.Fatal("registered a client with an output directed to a backend")
	}
	if err := lb.AddServer(backend, testClientOutput(func(*model.Packet) {})); err == nil {
		t.Fatal("registered a backend with an output directed to a client")
	}
	if lb.HasClient(endpoint) || len(lb.connections.RegisteredClients()) != 0 || lb.connections.OutputCount() != 0 ||
		len(lb.GetServers()) != 0 || len(lb.backendOutputs) != 0 || lb.health.Size() != 0 {
		t.Fatal("rejected output registration changed membership or retained an output")
	}
}

type packetOutputReceipt struct {
	packet *model.Packet
	owner  network.PacketOwner
	marked bool
}

type packetOutputRecorder []packetOutputReceipt

func (recorder *packetOutputRecorder) DeliverPacket(
	packet *model.Packet,
	owner network.PacketOwner,
	marked bool,
) {
	*recorder = append(*recorder, packetOutputReceipt{packet: packet, owner: owner, marked: marked})
}

// A packet waiting in chaos keeps its output; the next packet uses a replacement.
func TestBalancerChaosRetainsOriginalPacketOutput(t *testing.T) {
	for _, test := range []struct {
		name      string
		direction OutputDirection
	}{
		{"to client", OutputToClient},
		{"to backend", OutputToBackend},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newMappingFixture(t, nil)
			lb := fixture.lb
			lb.SetHostConfig(host.Config{
				Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 1,
			})
			lb.SetChaosConfig(&model.ChaosConfig{Latency: 20 * time.Microsecond})
			if _, err := lb.Route(fixture.endpoint); err != nil {
				t.Fatal(err)
			}
			var original, replacement packetOutputRecorder
			install := func(receiver network.PacketReceiver) {
				output := NewPacketOutput(
					packettransport.ImmediatePacketLink{}, receiver, test.direction,
				)
				if test.direction == OutputToClient {
					lb.connections.SetClientOutput(fixture.endpoint.Key(), output)
				} else {
					lb.backendOutputs[fixture.backend] = output
				}
			}
			handle := func(packet *model.Packet) {
				if test.direction == OutputToClient {
					lb.HandleServerPacket(fixture.backend, packet)
				} else {
					lb.HandleClientPacket(packet)
				}
			}
			install(&original)
			endpointKey := fixture.endpoint.Key()
			packet := &model.Packet{
				Key: &endpointKey, Flag: model.FlagACK,
				ECN: model.ECN{Codepoint: model.CE},
			}

			// Replace the output after CPU service, while the packet waits in chaos.
			handle(packet)
			runBalancerCPU(t, lb, 10*time.Microsecond)
			install(&replacement)
			runBalancerCPU(t, lb, 30*time.Microsecond)
			var wantOwner network.PacketOwner
			if test.direction == OutputToBackend {
				wantOwner = fixture.endpoint
			}
			if len(original) != 1 || original[0].packet != packet || original[0].owner != wantOwner ||
				!original[0].marked || len(replacement) != 0 {
				t.Fatalf("delayed delivery changed: original=%+v replacement=%+v", original, replacement)
			}

			// The following packet must retain its own pointer, owner and ECN state.
			fresh := &model.Packet{Key: packet.Key, Flag: model.FlagACK}
			handle(fresh)
			runBalancerCPU(t, lb, 60*time.Microsecond)
			if len(original) != 1 || len(replacement) != 1 || replacement[0].packet != fresh ||
				replacement[0].owner != wantOwner || replacement[0].marked {
				t.Fatalf("fresh delivery changed: original=%+v replacement=%+v", original, replacement)
			}
		})
	}
}
