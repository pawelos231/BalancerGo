package simulation

import (
	"sort"
	"strconv"
	"time"

	"load-balancer/engine"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	network "load-balancer/internal/network/links"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/nodes/balancer"
	"load-balancer/nodes/client"
)

// LoadBalancerVirtualIP is the destination shared by generated client flows.
const LoadBalancerVirtualIP packetmodel.IPv4 = 198<<24 | 18<<16 | 0<<8 | 1

// runtimeClientGroup reserves identities without constructing all its clients.
// Objects stay at stable addresses, even when future groups become present.
type runtimeClientGroup struct {
	Config         scenariomodels.NormalizedClientGroup
	ClientIndices  []int // Positions in World.clients, in this group's birth order.
	world          *World
	AddressBase    int
	NextIndex      int // Advances only when this client is born.
	Born           int
	LastBornAt     time.Duration
	ArrivalEventID engine.EventID

	// Retained across timeline edits until this pending arrival is born.
	pendingArrivalGap    time.Duration
	Present              bool
	hasPendingArrivalGap bool
}

type clientGroupReservation struct {
	ID    string
	Count int
}

// runtimeClient ties a created source endpoint to its scenario and topology identity.
// Closed clients remain here so their links retain historical counters.
type runtimeClient struct {
	Config                 scenariomodels.ClientConfig
	SelectedNetworkProfile string
	ID                     string
	GroupID                string
	Index                  int
	Client                 *client.Client
	ToInput                *network.Link
	Output                 *network.Output
	CreatedAt              time.Duration
	EndedAt                time.Duration
}

// initializeClients reserves address ranges and schedules one arrival per group.
// The remaining arrivals form a chain, rather than one upfront event per client.
func (s *World) initializeClients(reservations []clientGroupReservation) {
	groups := s.configuration.ClientGroups
	sort.Slice(reservations, func(i, j int) bool {
		return reservations[i].ID < reservations[j].ID
	})

	s.clientGroups = make(map[string]*runtimeClientGroup, len(reservations))
	nextAddress := 1
	for _, reservation := range reservations {
		group := &runtimeClientGroup{
			world:       s,
			AddressBase: nextAddress,
		}
		s.clientGroups[reservation.ID] = group
		s.clientGroupOrder = append(s.clientGroupOrder, group)
		nextAddress += reservation.Count
	}

	for _, config := range groups {
		group := s.clientGroups[config.ID]
		group.Config = config
		group.Present = true
		s.scheduledClients += config.Count
		if config.SourceMode != scenariomodels.SourceSYNOnly {
			s.scheduledTransferClients += config.Count
		}
	}
	for _, group := range s.clientGroupOrder {
		s.planClientArrival(group, 0)
	}
}

// timelineClientReservations stays compact: one range per distinct group.
// Maximum budgets include future declarations and never release removed slots.
func timelineClientReservations(
	initial []scenariomodels.NormalizedClientGroup,
	commits []configurationCommit,
) []clientGroupReservation {
	maximum := make(map[string]int)
	include := func(config scenariomodels.NormalizedClientGroup) {
		maximum[config.ID] = max(maximum[config.ID], config.Count)
	}
	for _, group := range initial {
		include(group)
	}
	for _, commit := range commits {
		for _, group := range commit.groups.Added {
			include(group)
		}
		for _, update := range commit.groups.Updated {
			include(update.Config)
		}
	}
	reservations := make([]clientGroupReservation, 0, len(maximum))
	for id, count := range maximum {
		reservations = append(reservations, clientGroupReservation{id, count})
	}
	return reservations
}

// planClientArrival owns the sole pending birth for a timeline generator.
// Check the remaining horizon before adding durations, including MaxInt64 gaps.
func (s *World) planClientArrival(group *runtimeClientGroup, at time.Duration) {
	if !group.Present || group.NextIndex >= group.Config.Count {
		return
	}
	nextAt := max(at, group.Config.StartAt)
	if group.Born > 0 {
		gap := group.Config.ClientGap
		if group.Config.ClientGapProfile != "" || group.hasPendingArrivalGap {
			if !group.hasPendingArrivalGap {
				group.pendingArrivalGap = s.sampleArrivalGap(group)
				group.hasPendingArrivalGap = true
			}
			gap = group.pendingArrivalGap
		}
		if gap > s.EndTime()-group.LastBornAt {
			return
		}
		nextAt = max(at, group.LastBornAt+gap)
	}
	group.ArrivalEventID = s.engine.ScheduleAt(nextAt, group, clientArrivalEvent)
}

// birthClient freezes source mode and stream; later edits only update its network.
func (s *World) birthClient(group *runtimeClientGroup, index, address int) {
	config := clientSettings(group.Config, index)
	group.ClientIndices = append(group.ClientIndices, len(s.clients))
	group.Born++
	group.LastBornAt = s.Now()
	s.startClient(config, group.Config.ID, index, address)
}

// clientSettings resolves a reserved lifetime slot independently of the current
// birth budget; retained clients can outlive a later reduction in Count.
func clientSettings(group scenariomodels.NormalizedClientGroup, index int) scenariomodels.ClientConfig {
	config := scenariomodels.ClientConfig{
		ID:         "client/" + group.ID + "/" + strconv.Itoa(index),
		Network:    group.Network,
		Stream:     group.Stream,
		SourceMode: group.SourceMode,
	}
	if override, ok := group.Override(index); ok {
		config.Network, config.Stream = override.Network, override.Stream
	}
	return config
}

// startClient creates two private links, then starts a stream or emits one SYN.
func (s *World) startClient(
	config scenariomodels.ClientConfig,
	groupID string,
	index, address int,
) {
	if config.SourceMode != scenariomodels.SourceSYNOnly {
		s.sampleClientWorkload(&config)
	}
	selectedNetwork, selectedNetworkProfile := s.selectInitialNetwork(config.ID, config.Network)
	config.Network = selectedNetwork
	sourceIP := packetmodel.IPv4FromOctets(
		192,               // 1st octet: always 192.
		byte(address>>16), // 2nd octet.
		byte(address>>8),  // 3rd octet.
		byte(address),     // 4th octet.
	)
	cl := client.NewClient(
		s.engine,
		sourceIP,
		uint16(40000+address%20000),
		LoadBalancerVirtualIP,
		80,
		packetmodel.TCP,
	)
	runtimeIndex := len(s.clients)
	cl.SetWindowScalingEnabled(s.fixed.TCP.WindowScaling)
	if s.fixed.TCP.Recovery != "" {
		cl.SetRecoveryMode(tcp.RecoveryMode(s.fixed.TCP.Recovery))
	}
	cl.SetReceiveBufferBytes(s.fixed.TCP.ReceiveBufferBytes)
	congestion := s.fixed.TCP.CongestionControl
	cl.SetCongestionConfigWithMSS(tcp.CongestionConfig{
		Mode:                           tcp.CongestionMode(congestion.Mode),
		FastRetransmit:                 congestion.FastRetransmit,
		CubicFastConvergence:           congestion.CubicFastConvergence,
		InitialWindowSegments:          congestion.InitialWindowSegments,
		MaximumWindowSegments:          congestion.MaximumWindowSegments,
		InitialSlowStartThresholdBytes: congestion.InitialSlowStartThresholdBytes,
	}, s.fixed.TCP.MSSBytes)
	cl.SetSACKEnabled(s.fixed.TCP.SACKEnabled)
	cl.SetECNEnabled(s.fixed.TCP.ECNEnabled)

	// Each connection estimates its own RTT using the scenario's timer policy.
	cl.SetRTOConfig(configuredRTO(s.fixed.TCP.RTO))
	cl.SetCloseConfig(configuredClose(s.fixed.TCP.Close))
	cl.SetIdleTimeout(s.fixed.TCP.ClientIdleTimeout)

	toInput := s.addLink(
		"link/"+config.ID+"/to-lb",
		config.ID,
		LoadBalancerNodeID,
		config.Network.ToLoadBalancer,
	)
	toClient := s.addOutput(
		"link/"+config.ID+"/from-lb",
		LoadBalancerNodeID,
		config.ID,
		config.Network.FromLoadBalancer, network.TXToClient,
	)

	clientIngressDelivery := &deliveryTarget{
		world:  s,
		client: cl,
		kind:   deliveryClientIngress,
	}
	clientAccessDelivery := &deliveryTarget{
		world: s,
		next:  clientIngressDelivery,
		kind:  deliveryClientAccess,
	}
	clientOutputDelivery := &deliveryTarget{
		world:  s,
		client: cl,
		kind:   deliveryClientOutput,
	}

	if s.directReturn() {
		clientOutputDelivery.kind = deliveryDirectClientOutput
		s.directClients[cl.KeyRef()] = &directReturnPath{client: cl, output: toClient, target: clientOutputDelivery}
	}

	// Every SYN, data packet and retry crosses both access and shared ingress.
	cl.SetSender(func(pkt packetmodel.Packet) {
		// Each emission owns a stable snapshot, separate from TCP's retry buffer.
		network.TransmitPacket(toInput, &pkt, clientAccessDelivery, nil)
	})
	if config.SourceMode != scenariomodels.SourceSYNOnly {
		cl.OnPayloadAcknowledged = func(bytes int) {
			s.payload.AcknowledgedBytes += uint64(bytes)
		}
		cl.OnStreamComplete = func() {
			s.completedStreams++
			s.completedPayloadBytes += uint64(config.Stream.Bytes)
		}
	}
	cl.OnClose = func() {
		s.closedSources++
		if config.SourceMode != scenariomodels.SourceSYNOnly {
			s.closedClients++
		}
		s.clients[runtimeIndex].EndedAt = s.Now()
		if observe := s.observations.ClientEnded; observe != nil {
			observation, _ := s.ClientAt(runtimeIndex)
			observe(observation)
		}
	}

	output := balancer.NewPacketOutput(
		toClient,
		clientOutputDelivery,
		balancer.OutputToClient,
	)
	err := s.lb.AddClient(cl, output)
	if err != nil {
		panic(err)
	}

	s.clients = append(s.clients, runtimeClient{
		SelectedNetworkProfile: selectedNetworkProfile,
		ID:                     config.ID,
		GroupID:                groupID,
		Index:                  index,
		Config:                 config,
		Client:                 cl,
		ToInput:                toInput,
		Output:                 toClient,
		CreatedAt:              s.Now(),
	})
	s.createdClients++
	if observe := s.observations.ClientCreated; observe != nil {
		observation, _ := s.ClientAt(runtimeIndex)
		observe(observation)
	}
	if config.SourceMode == scenariomodels.SourceSYNOnly {
		cl.SendSYNProbe()
		return
	}
	s.createdTransferClients++
	cl.SetHoldOpen(config.Stream.HoldOpen)
	cl.SendCompleteStreamWithTiming(config.Stream.Bytes, config.Stream.PacketGap,
		s.clientStreamTiming(config.ID, config.Stream))
	cl.DisconnectAfter(config.Stream.DisconnectAfter)
	cl.EstablishConnection()
}

// SpawnClients rejects changes outside the admitted scenario timeline.
func (*World) SpawnClients(int, string) error { return ErrTimelineManualMutation }
