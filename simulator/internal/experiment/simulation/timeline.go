package simulation

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"load-balancer/algorithms"
	"load-balancer/engine"
	"load-balancer/internal/experiment/scenario/compilation"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/host"
	network "load-balancer/internal/network/links"
	"load-balancer/internal/randomness"
	"load-balancer/nodes/balancer"
)

var ErrTimelineManualMutation = errors.New(
	"simulation: timeline configuration must be changed through scenario states",
)

// timelineRuntime tracks only committed settings, not future desired states.
type timelineRuntime struct {
	plan        *compilation.Compiled
	committedAt time.Duration
	revision    uint64
}

// configurationCommit contains checked edits, addressed by stable resource ID.
// Backend resources are bound only after their lifetime has started.
type configurationCommit struct {
	configuration     scenariomodels.NormalizedState
	groups            compilation.ClientGroupChanges
	timeouts          balancer.PreparedTimeoutConfig
	added             []preparedBackend
	removed           []string
	backendStates     []backendStateChange
	protections       []backendProtectionChange
	names             []backendNameChange
	weights           []backendWeightChange
	links             []linkConfigurationChange
	hosts             []hostConfigurationChange
	algorithm         balancer.PreparedAlgorithm
	forwarding        network.PreparedForwardingConfig
	world             *World
	commitEvent       engine.EventID
	resumeEvent       engine.EventID
	at                time.Duration
	forwardingChanged bool
	algorithmChanged  bool
	timeoutsChanged   bool
	interfacesChanged bool
}

type backendNameChange struct {
	id, name string
}

type backendProtectionChange struct {
	config scenariomodels.NormalizedProtectionConfig
	id     string
}

// A weight edit changes future selections without replacing existing mappings.
type backendWeightChange struct {
	id             string
	declared, base algorithms.Weight
	capacity       *scenariomodels.CapacityExplanation
}

type backendStateChange struct {
	id        string
	available bool
	draining  bool
}

type hostConfigurationChange struct {
	prepared  host.PreparedConfig
	config    host.Config
	backendID string // Empty selects the shared LB CPU.
}

// Link settings and random streams are checked before a future backend is created.
type linkConfigurationChange struct {
	endpointNetwork scenariomodels.DirectionalLinks
	config          network.Config
	id              string
	backendID       string // Empty selects the shared LB ingress.
	congestionRNG   *rand.Rand
	toBackend       bool
}

// NewTimeline prepares a world from a completely checked configuration timeline.
func NewTimeline(plan *compilation.Compiled) (*World, error) {
	if plan == nil {
		return nil, fmt.Errorf("simulation: compiled timeline is required")
	}
	initial, err := plan.StateAt(0)
	if err != nil {
		return nil, err
	}
	backends := make([]preparedBackend, 0, len(initial.Backends))
	for _, config := range initial.Backends {
		prepared, err := prepareBackend(config.NormalizedBackend)
		if err != nil {
			return nil, err
		}
		backends = append(backends, prepared)
	}
	commits, err := prepareConfigurationCommits(plan)
	if err != nil {
		return nil, err
	}

	timeline := &timelineRuntime{plan: plan, revision: 1}
	reservations := timelineClientReservations(initial.ClientGroups, commits)
	world := newWorld(plan.Fixed(), initial, timeline, reservations, backends)
	for _, backend := range initial.Backends {
		world.applyBackendState(backendStateChange{
			id: backend.ID, available: backend.PhysicalAvailable,
			draining: backend.AdministrativeState == scenariomodels.BackendAdminDrain,
		})
	}
	world.prepareResourceCommits(commits)
	world.syncAvailability(initial)
	world.startControlPlane()

	// Register all configuration events before any packet or arrival is executed.
	for index := range commits {
		commit := &commits[index]
		commit.world = world
		commit.commitEvent = world.engine.ScheduleConfigurationAt(commit.at, commit, configurationCommitEvent)
		if len(commit.hosts) > 0 {
			commit.resumeEvent = world.engine.ScheduleAt(commit.at, commit, configurationResumeEvent)
		}
	}
	return world, nil
}

// prepareConfigurationCommits describes all edits before creating runtime resources.
// Compiled plans have already checked the entire document, including late states.
func prepareConfigurationCommits(plan *compilation.Compiled) ([]configurationCommit, error) {
	transitions := plan.Transitions()
	commits := make([]configurationCommit, 0, len(transitions))
	for _, transition := range transitions {
		state, err := plan.StateAt(transition.At)
		if err != nil {
			return nil, err
		}
		commit := configurationCommit{
			at:            transition.At,
			configuration: state,
			removed:       transition.Backends.Removed,
			groups:        transition.ClientGroups,
			names:         make([]backendNameChange, 0, len(transition.Backends.Updated)),
		}
		for _, backend := range transition.Backends.Added {
			prepared, err := prepareBackend(backend.NormalizedBackend)
			if err != nil {
				return nil, err
			}
			commit.added = append(commit.added, prepared)
			commit.backendStates = append(commit.backendStates, backendStateChange{
				id: backend.ID, available: backend.PhysicalAvailable,
				draining: backend.AdministrativeState == scenariomodels.BackendAdminDrain,
			})
		}
		if update := transition.LoadBalancer; update != nil {
			if update.HostChanged {
				commit.hosts = append(commit.hosts, hostConfigurationChange{
					config: configuredHost(update.Config.Host),
				})
			}
			if update.IngressChanged && update.Config.Interfaces == nil {
				commit.links = append(commit.links, linkConfigurationChange{
					id: "link/infrastructure/ingress", config: configuredLink(update.Config.Ingress, plan),
				})
			}
			commit.forwardingChanged = update.ForwardingChanged
			commit.interfacesChanged = update.InterfacesChanged
			commit.algorithmChanged = update.AlgorithmChanged
			commit.timeoutsChanged = update.TimeoutsChanged
		}
		for _, update := range transition.Backends.Updated {
			if update.ProtectionChanged {
				commit.protections = append(commit.protections, backendProtectionChange{
					id: update.Config.ID, config: update.Config.Protection,
				})
			}
			if update.WeightChanged {
				prepared, err := prepareBackend(update.Config.NormalizedBackend)
				if err != nil {
					return nil, err
				}
				commit.weights = append(commit.weights, backendWeightChange{
					id: update.Config.ID, declared: prepared.declared, base: prepared.base,
					capacity: prepared.config.Capacity,
				})
			}
			if update.AvailabilityChanged || update.AdmissionChanged {
				commit.backendStates = append(commit.backendStates, backendStateChange{
					id: update.Config.ID, available: update.Config.PhysicalAvailable,
					draining: update.Config.AdministrativeState == scenariomodels.BackendAdminDrain,
				})
			}
			if update.HostChanged {
				commit.hosts = append(commit.hosts, hostConfigurationChange{
					backendID: update.Config.ID, config: configuredHost(update.Config.Host),
				})
			}
			if update.NameChanged {
				commit.names = append(commit.names, backendNameChange{
					id: update.Config.ID, name: update.Config.Name,
				})
			}
			if update.LinksChanged {
				endpoint := BackendNodeID(update.Config.ID)
				commit.links = append(commit.links,
					linkConfigurationChange{
						endpointNetwork: update.Config.Network,
						id:              "link/" + endpoint + "/to-lb",
						backendID:       update.Config.ID,
						config:          configuredLink(update.Config.Network.ToLoadBalancer, plan),
					},
					linkConfigurationChange{
						endpointNetwork: update.Config.Network,
						id:              "link/" + endpoint + "/from-lb",
						backendID:       update.Config.ID,
						toBackend:       true,
						config:          configuredLink(update.Config.Network.FromLoadBalancer, plan),
					},
				)
			}
		}
		commits = append(commits, commit)
	}
	return commits, nil
}

// Prepare shared policies and random streams without creating future backend resources.
// The compiled scenario already checked every resource limit and identity.
func (s *World) prepareResourceCommits(commits []configurationCommit) {
	for commitIndex := range commits {
		commit := &commits[commitIndex]
		lb := commit.configuration.LoadBalancer
		for index := range commit.hosts {
			change := &commit.hosts[index]
			resourceID := s.loadBalancerCPUID()
			if change.backendID != "" {
				resourceID = BackendNodeID(change.backendID)
			}
			change.config = s.cpuHostConfig(resourceID, change.config)
		}
		if commit.algorithmChanged {
			commit.algorithm = s.lb.PrepareAlgorithm(s.newRoutingAlgorithm(lb))
		}
		if commit.timeoutsChanged {
			commit.timeouts = s.lb.PrepareMappingTimeouts(configuredMappingTimeouts(lb))
		}
		if commit.forwardingChanged {
			commit.forwarding = s.egress.PrepareForwardingConfig(
				commit.configuration.LoadBalancer.ForwardingBitsPerSecond,
			)
		}
		for changeIndex := range commit.links {
			change := &commit.links[changeIndex]
			config := change.config
			if (config.QueuePolicy == network.QueueThreshold || config.QueuePolicy == network.QueueSojournThreshold) &&
				config.CongestionSignalProbability > 0 && config.CongestionSignalProbability < 1 {
				change.congestionRNG = s.randomGenerators.Stream(change.id, randomness.Congestion)
			}
		}
	}
}

// commitConfiguration runs to completion as one configuration-priority event.
// Publish the new configuration and its generation only after every edit is applied.
func (s *World) commitConfiguration(commit *configurationCommit) {
	if commit.interfacesChanged {
		s.applyInterfaces(*commit.configuration.LoadBalancer.Interfaces)
	}
	retiring := s.retiringControlBackends(commit.removed)
	for _, id := range commit.removed {
		s.removeBackend(id)
	}
	for _, backend := range commit.added {
		s.addBackend(backend)
	}
	for _, change := range commit.protections {
		s.backends[change.id].server.SetRateLimits(configuredRateLimits(change.config))
		s.backends[change.id].server.SetHandshakeLimit(change.config.HandshakeLimit)
		s.backends[change.id].server.SetSYNCookies(change.config.SYNCookies)
	}
	for index := range commit.hosts {
		change := &commit.hosts[index]
		if change.backendID == "" {
			change.prepared = s.lb.PrepareHostConfig(change.config)
		} else {
			change.prepared = s.backends[change.backendID].server.PrepareHostConfig(change.config)
		}
		change.prepared.Apply()
	}
	for _, change := range commit.links {
		if change.backendID == "" {
			s.ingress.PrepareConfig(change.config, change.congestionRNG).Apply()
			s.configureRandomIngress(change.config)
			continue
		}
		backend := s.backends[change.backendID]
		resolved := retainedNetwork(change.endpointNetwork, backend.network, backend.selectedNetworkProfile)
		linkConfig := resolved.ToLoadBalancer
		if change.toBackend {
			linkConfig = resolved.FromLoadBalancer
		}
		config, congestionRNG := s.clientLinkSettings(change.id, linkConfig)
		if change.toBackend {
			backend.output.PrepareConfig(config, congestionRNG).Apply()
			s.configureRandomOutput(backend.output, change.id, config)
		} else {
			backend.returnLink.PrepareConfig(config, congestionRNG).Apply()
			s.configureRandomNetworkLink(backend.returnLink, change.id, config)
		}
		backend.network = resolved
	}
	if commit.forwardingChanged {
		commit.forwarding.Apply()
	}
	if commit.algorithmChanged {
		commit.algorithm.Apply()
		s.algorithm = commit.configuration.LoadBalancer.Algorithm
	}
	if commit.timeoutsChanged {
		commit.timeouts.Apply()
	}
	for _, change := range commit.names {
		s.backends[change.id].server.Name = change.name
	}
	for _, change := range commit.weights {
		backend := s.backends[change.id]
		if err := s.lb.SetBackendBaseWeights(backend.server, change.declared, change.base); err != nil {
			panic(err) // Compiled transitions only update registered backends.
		}
		backend.capacity = scenariomodels.CloneCapacity(change.capacity)
	}
	for _, change := range commit.backendStates {
		s.applyBackendState(change)
	}
	s.commitClientGroups(commit.groups, commit.at)
	s.syncAvailability(commit.configuration)
	s.configuration = commit.configuration
	s.timeline.committedAt = commit.at
	s.timeline.revision++
	s.recordControlConfiguration(retiring)
	s.requestControlDecision()
}

func (s *World) applyBackendState(change backendStateChange) {
	backend := s.backends[change.id]
	backend.configuredAvailable = change.available
	s.applyPhysicalAvailability(backend)
	s.lb.SetBackendDraining(backend.server, change.draining)
}

// CurrentConfiguration returns the last committed scenario state, never a future declaration.
// Like other world observations, it belongs to the engine's owner goroutine.
func (s *World) CurrentConfiguration() (scenariomodels.NormalizedState, bool) {
	state, err := s.timeline.plan.StateAt(s.timeline.committedAt)
	return state, err == nil
}

func (s *World) configurationRevision() uint64 {
	return s.timeline.revision
}
