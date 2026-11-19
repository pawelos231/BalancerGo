package simulation

import (
	"time"

	"load-balancer/engine"
	"load-balancer/scenario"
)

// A CPU cycle only changes available slots; work in service keeps its deadline.
type cpuAvailabilityRuntime struct {
	config       scenario.CPUAvailabilityConfig
	cores        int
	limited      bool
	event        engine.EventID
	setCores     func(int, bool)
	availableFor func() time.Duration
	limitedFor   func() time.Duration
}

// A shared cycle can fail several backends at exactly the same virtual timestamp.
type backendAvailabilityRuntime struct {
	config  scenario.BackendAvailabilityConfig
	members []string
	down    bool
	event   engine.EventID
	upFor   func() time.Duration
	downFor func() time.Duration
}

// availabilityDuration prepares a duration source without drawing a future phase.
func (s *World) availabilityDuration(id, phenomenon string, fixed time.Duration, name string) func() time.Duration {
	if name == "" {
		return func() time.Duration { return fixed }
	}
	return s.durationProfileSampler(id, phenomenon, name)
}

// syncAvailability runs inside the atomic configuration event, before packet work resumes.
func (s *World) syncAvailability(state scenario.NormalizedState) {
	s.syncCPUAvailability(s.loadBalancerCPUID(), state.LoadBalancer.Host, s.lb.SetAvailableCores)
	for _, config := range state.Backends {
		backend := s.backends[config.ID]
		s.syncCPUAvailability(BackendNodeID(config.ID), config.Host, backend.server.SetAvailableCores)
	}
}

func (s *World) syncCPUAvailability(id string, host scenario.NormalizedHostConfig, setCores func(int, bool)) {
	current := s.cpuAvailability[id]
	if !host.Availability.Enabled() {
		if current != nil {
			s.engine.Cancel(current.event)
			delete(s.cpuAvailability, id)
			setCores(host.Cores, false)
		}
		return
	}
	if s.cpuAvailability == nil {
		s.cpuAvailability = make(map[string]*cpuAvailabilityRuntime)
	}
	if current != nil && current.config == host.Availability {
		current.cores = host.Cores
		current.setCores = setCores
		s.applyCPUCapacity(current)
		return
	}
	if current != nil {
		s.engine.Cancel(current.event)
	}
	config := host.Availability
	current = &cpuAvailabilityRuntime{
		config: config, cores: host.Cores, setCores: setCores,
		availableFor: s.availabilityDuration(id, "cpu-available-period", config.AvailableFor, config.AvailableForProfile),
		limitedFor:   s.availabilityDuration(id, "cpu-limited-period", config.LimitedFor, config.LimitedForProfile),
	}
	s.cpuAvailability[id] = current
	s.applyCPUCapacity(current)
	s.planCPUPhase(id, current)
}

func (s *World) applyCPUCapacity(current *cpuAvailabilityRuntime) {
	cores := current.cores
	if current.limited {
		cores = current.config.LimitedCores
	}
	current.setCores(cores, true)
}

// Each phase samples once. The callback checks ownership so a replaced cycle stays dead.
func (s *World) planCPUPhase(id string, current *cpuAvailabilityRuntime) {
	var delay time.Duration
	if current.limited {
		delay = current.limitedFor()
	} else {
		delay = current.availableFor()
	}
	current.event = s.engine.ScheduleResourceAfter(delay, func() {
		if s.stopped || s.cpuAvailability[id] != current {
			return
		}
		current.event = 0
		current.limited = !current.limited
		s.applyCPUCapacity(current)
		s.planCPUPhase(id, current)
	})
}

// Group membership is refreshed atomically; new members join the current shared phase.

func (s *World) applyPhysicalAvailability(backend *runtimeBackend) {
	backend.server.SetPhysicalAvailable(
		backend.configuredAvailable && !backend.randomlyUnavailable && !backend.forcedUnavailable,
	)
}
