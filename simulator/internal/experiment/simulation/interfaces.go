package simulation

import (
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	network "load-balancer/internal/network/links"
	"load-balancer/internal/randomness"
)

func (s *World) connectSeparateIngress(config scenariomodels.NormalizedInterfacesConfig) {
	s.clientReceiver = s.newInterfaceReceiver("interface/client/rx", config.Client.RX)
	s.backendReceiver = s.newInterfaceReceiver("interface/backend/rx", config.Backend.RX)
	s.clientIngress = s.clientReceiver.AddInput()
	s.backendIngress = s.backendReceiver.AddInput()
}

func (s *World) newInterfaceReceiver(id string, config scenariomodels.LinkConfig) *network.Ingress {
	link := network.NewLink(s.engine, configuredLink(config, s.timeline.plan),
		s.randomGenerators.Stream(id, randomness.PacketLoss))
	s.configureCongestionRNG(link, id, config)
	s.configureRandomNetworkLink(link, id, link.Config())
	return network.NewIngress(link)
}

// InterfaceProfile is run-wide. The omitted native value selects the historical
// shared receiver and the single global TX scheduling domain.
func (s *World) InterfaceProfile() string {
	if s.clientReceiver != nil {
		return "separate"
	}
	return "shared"
}

type InterfaceResourceObservation struct {
	Config scenariomodels.LinkConfig
	Stats  network.Stats
}

type InterfaceObservation struct {
	RX InterfaceResourceObservation
	TX InterfaceResourceObservation
}

type InterfacesObservation struct {
	Client  InterfaceObservation
	Backend InterfaceObservation
}

// Interfaces returns physical resources only for the selected separate profile.
func (s *World) Interfaces() *InterfacesObservation {
	if s.clientReceiver == nil {
		return nil
	}
	resource := func(config network.Config, stats network.Stats) InterfaceResourceObservation {
		return InterfaceResourceObservation{Config: s.observedLinkConfig(config), Stats: stats}
	}
	clientTX := s.egress.TXInterface(network.TXToClient)
	backendTX := s.egress.TXInterface(network.TXToBackend)
	return &InterfacesObservation{
		Client: InterfaceObservation{
			RX: resource(s.clientReceiver.Config(), s.clientReceiver.Stats()),
			TX: resource(clientTX.Config(), clientTX.Stats()),
		},
		Backend: InterfaceObservation{
			RX: resource(s.backendReceiver.Config(), s.backendReceiver.Stats()),
			TX: resource(backendTX.Config(), backendTX.Stats()),
		},
	}
}

func (s *World) receivedBytes() uint64 {
	if s.ingress != nil {
		return s.ingress.Stats().DeliveredBytes
	}
	return s.clientReceiver.Stats().DeliveredBytes + s.backendReceiver.Stats().DeliveredBytes
}

func (s *World) applyInterfaces(config scenariomodels.NormalizedInterfacesConfig) {
	for _, resource := range []struct {
		id     string
		config scenariomodels.LinkConfig
		rx     *network.Ingress
		tx     *network.TXInterface
	}{
		{"interface/client/rx", config.Client.RX, s.clientReceiver, nil},
		{"interface/backend/rx", config.Backend.RX, s.backendReceiver, nil},
		{"interface/client/tx", config.Client.TX, nil, s.egress.TXInterface(network.TXToClient)},
		{"interface/backend/tx", config.Backend.TX, nil, s.egress.TXInterface(network.TXToBackend)},
	} {
		settings := configuredLink(resource.config, s.timeline.plan)
		rng := s.randomGenerators.Stream(resource.id, randomness.Congestion)
		if resource.rx != nil {
			resource.rx.PrepareConfig(settings, rng).Apply()
			resource.rx.ConfigureRandomness(s.networkRandomBindings(resource.id, settings))
		} else {
			resource.tx.PrepareConfig(settings, rng).Apply()
		}
	}
}
