package simulation

import (
	"load-balancer/algorithms"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	network "load-balancer/internal/network/links"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/balancer"
	"load-balancer/nodes/server"
)

// preparedBackend pairs checked settings with the routing weight prepared before Start.
type preparedBackend struct {
	config         scenariomodels.NormalizedBackend
	declared, base algorithms.Weight
}

// prepareBackend preserves omitted weights: default 1 differs from an explicit 1.
func prepareBackend(config scenariomodels.NormalizedBackend) (preparedBackend, error) {
	prepared := preparedBackend{config: config}
	prepared.config.Capacity = scenariomodels.CloneCapacity(config.Capacity)
	if config.WeightDeclared {
		weight, err := algorithms.NewWeight(config.Weight)
		if err != nil {
			return preparedBackend{}, err
		}
		prepared.declared = weight
	}
	prepared.base = prepared.declared
	if config.Capacity != nil {
		weight, err := algorithms.NewWeight(config.BaseWeight)
		if err != nil {
			return preparedBackend{}, err
		}
		prepared.base = weight
	}
	return prepared, nil
}

// A backend owns its physical paths for one lifetime. Retired paths keep their history.
type runtimeBackend struct {
	network                scenariomodels.DirectionalLinks
	selectedNetworkProfile string
	server                 *server.Server
	output                 *network.Output
	returnLink             *network.Link
	capacity               *scenariomodels.CapacityExplanation
	resourceReports        *backendResourceReports
	latencyProbes          *backendLatencyProbes
	present                bool
	configuredAvailable    bool
	randomlyUnavailable    bool
	forcedUnavailable      bool // Explicit failure remains until the resource is removed.
}

// addBackend creates resources now, so CPU observations start at insertion time.
func (s *World) addBackend(prepared preparedBackend) {
	config := prepared.config
	selectedNetwork, selectedNetworkProfile := s.selectInitialNetwork(BackendNodeID(config.ID), config.Network)
	config.Network = selectedNetwork
	srv := server.NewServer(
		s.engine, config.ID, config.Name, config.Address, config.Port,
		0, 1, config.Protection.HandshakeLimit, // Distance, initial weight and pending-handshake budget.
	)
	srv.SetHostConfig(s.cpuHostConfig(BackendNodeID(config.ID), configuredHost(config.Host)))
	srv.SetRateLimits(configuredRateLimits(config.Protection))
	srv.SetSYNCookieKey(s.nextSYNCookieKey(config.ID))
	srv.SetSYNCookies(config.Protection.SYNCookies)
	srv.SetWindowScalingEnabled(s.fixed.TCP.WindowScaling)
	srv.SetReceiveBufferBytes(s.fixed.TCP.ReceiveBufferBytes)
	srv.SetSACKEnabled(s.fixed.TCP.SACKEnabled)
	srv.SetECNEnabled(s.fixed.TCP.ECNEnabled)
	srv.SetDelayedACKConfig(configuredDelayedACK(s.fixed.TCP.DelayedACK))
	srv.SetRTOConfig(configuredRTO(s.fixed.TCP.RTO))
	srv.SetCloseConfig(configuredClose(s.fixed.TCP.Close))
	srv.SetIdleTimeouts(
		s.fixed.TCP.BackendHalfOpenIdleTimeout,
		s.fixed.TCP.BackendEstablishedIdleTimeout,
	)
	srv.OnPayloadReceived = func(bytes int) {
		s.payload.ReceivedBytes += uint64(bytes)
	}

	endpointID := BackendNodeID(config.ID)
	// A re-added ID starts a new host; retain the old host's final counters.
	if previous := s.backends[config.ID]; previous != nil {
		stats := previous.server.HostStats()
		s.retiredCPUOffered += stats.PacketJobsOffered
		s.retiredCPUDropped += stats.PacketJobsDropped
	}
	backend := &runtimeBackend{
		network:                config.Network,
		selectedNetworkProfile: selectedNetworkProfile,
		server:                 srv,
		output: s.addOutput(
			"link/"+endpointID+"/from-lb", LoadBalancerNodeID, endpointID,
			config.Network.FromLoadBalancer, network.TXToBackend,
		),
		returnLink: s.addLink(
			"link/"+endpointID+"/to-lb", endpointID, LoadBalancerNodeID,
			config.Network.ToLoadBalancer,
		),
		present:  true,
		capacity: config.Capacity,
	}
	s.backends[config.ID] = backend
	backendIngressDelivery := &deliveryTarget{
		world:   s,
		backend: backend,
		kind:    deliveryBackendIngress,
	}
	backendReturnDelivery := &deliveryTarget{
		world:   s,
		backend: backend,
		next:    backendIngressDelivery,
		kind:    deliveryBackendReturn,
	}
	backendOutputDelivery := &deliveryTarget{
		world:   s,
		backend: backend,
		kind:    deliveryBackendOutput,
	}
	srv.SetDeliveryValidator(backendOutputDelivery)

	// Shared ingress may still hold replies after this backend has been removed.
	srv.SetSender(func(pkt packetmodel.Packet) {
		if !backend.present {
			return
		}
		if s.directReturn() {
			network.TransmitPacket(backend.returnLink, &pkt, backendReturnDelivery, nil)
			return
		}
		originalClient := s.lb.GetClientByKeyRef(pkt.Key)
		// ACKs and retries each own their snapshot for the complete return path.
		network.TransmitPacket(backend.returnLink, &pkt, backendReturnDelivery, originalClient)
	})

	// Old mappings keep this physical output; retirement rejects later admissions.
	var backendTransmitter network.PacketTransmitter = backend.output
	if s.lb.Mode == balancer.LBModeTunnel {
		backendTransmitter = &tunnelOutput{
			output: backend.output, receiver: backendOutputDelivery,
		}
	}
	output := balancer.NewPacketOutput(
		backendTransmitter,
		backendOutputDelivery,
		balancer.OutputToBackend,
	)
	err := s.lb.AddServer(srv, output)
	if err != nil {
		panic(err) // Timeline identities were checked before any world was created.
	}
	s.connectProbes(backend)
	if err := s.lb.SetBackendBaseWeights(srv, prepared.declared, prepared.base); err != nil {
		panic(err) // This backend was just registered with this LB.
	}
	srv.Start()
	if s.resourceReports != nil {
		s.startResourceReports(backend)
	}
	if s.controlPlane != nil && s.controlPlane.requirements.LatencyProbes {
		s.startLatencyProbes(backend)
	}
}

// removeBackend discards local work while independent clients and mappings age normally.
func (s *World) removeBackend(id string) {
	backend := s.backends[id]
	s.stopResourceReports(backend)
	s.stopLatencyProbes(backend)
	if cycle := s.cpuAvailability[BackendNodeID(id)]; cycle != nil {
		s.engine.Cancel(cycle.event)
		delete(s.cpuAvailability, BackendNodeID(id))
	}
	backend.present = false
	backend.output.Retire()
	backend.returnLink.Retire()
	s.lb.RetireServer(backend.server)
}
