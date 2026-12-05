package compilation

import (
	"fmt"
	"slices"
	"sort"
	"time"

	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/resolution"
	"load-balancer/internal/randomness/source"
)

// Compile validates the whole document, then prepares changes between full states.
// It does not create clients, schedule events or modify a running simulation.
func Compile(input models.Scenario) (*Compiled, error) {
	resolved, preparedSamplers, err := resolution.Prepare(input)
	if err != nil {
		return nil, err
	}
	profileIDs, profileNames, err := compileNetworkProfiles(resolved.States)
	if err != nil {
		return nil, err
	}

	plan := &Compiled{
		scenario:            resolved,
		transitions:         make([]Transition, 0, len(resolved.States)-1),
		preparedSamplers:    preparedSamplers,
		networkProfileIDs:   profileIDs,
		networkProfileNames: profileNames,
	}
	for index := 1; index < len(resolved.States); index++ {
		previous := resolved.States[index-1]
		next := resolved.States[index]
		transition := compileTransition(previous, next)
		if hasChanges(transition) {
			plan.transitions = append(plan.transitions, transition)
		}
	}
	return plan, nil
}

// CPUProcessingSampler returns an immutable sampler, or nil for an unbound name.
// Worlds share prepared settings while each supplies its own random stream.
func (plan *Compiled) CPUProcessingSampler(name string) source.IntegerSampler {
	return plan.preparedSamplers[name]
}

// RandomSampler returns a checked, immutable sampler for a bound runtime setting.
// Each resource supplies its own RNG, so sharing the sampler does not share draws.
func (plan *Compiled) RandomSampler(name string) source.IntegerSampler {
	return plan.preparedSamplers[name]
}

// Fixed returns independent run-wide settings, such as TCP and policy parameters.
func (plan *Compiled) Fixed() models.NormalizedFixedConfig {
	return cloneFixed(plan.scenario.Fixed)
}

// Normalized returns an independent view of every checked full state.
func (plan *Compiled) Normalized() models.Normalized {
	result := plan.scenario
	result.Fixed = cloneFixed(result.Fixed)
	result.States = make([]models.NormalizedState, len(plan.scenario.States))
	for index, state := range plan.scenario.States {
		result.States[index] = cloneState(state)
	}
	return result
}

// cloneFixed detaches selected policy parameters from compiled and inspection values.
func cloneFixed(fixed models.NormalizedFixedConfig) models.NormalizedFixedConfig {
	if fixed.ControlPlane.LatencyThreshold != nil {
		parameters := *fixed.ControlPlane.LatencyThreshold
		fixed.ControlPlane.LatencyThreshold = &parameters
	}
	if fixed.ControlPlane.LoadThreshold != nil {
		parameters := *fixed.ControlPlane.LoadThreshold
		fixed.ControlPlane.LoadThreshold = &parameters
	}
	if fixed.ControlPlane.LatencyFeedback != nil {
		parameters := *fixed.ControlPlane.LatencyFeedback
		fixed.ControlPlane.LatencyFeedback = &parameters
	}
	if fixed.ControlPlane.LoadFeedback != nil {
		parameters := *fixed.ControlPlane.LoadFeedback
		fixed.ControlPlane.LoadFeedback = &parameters
	}
	return fixed
}

// TotalClients returns reserved client slots across the entire run, not active clients.
func (plan *Compiled) TotalClients() int {
	return plan.scenario.TotalClients
}

// StateAt returns the desired configuration, including declarations with no changes.
// At 15 s, states at 0, 10 and 20 s select 10 s. The terminal time is also allowed.
func (plan *Compiled) StateAt(at time.Duration) (models.NormalizedState, error) {
	if plan == nil || len(plan.scenario.States) == 0 {
		return models.NormalizedState{}, fmt.Errorf("scenario: timeline has not been compiled")
	}
	endTime := plan.scenario.Fixed.Execution.Duration
	if at < 0 || at > endTime {
		return models.NormalizedState{}, fmt.Errorf("scenario: query time must be in 0..%s", endTime)
	}

	// Find the first later state; the preceding one is active at the requested time.
	states := plan.scenario.States
	nextIndex := sort.Search(len(states), func(index int) bool {
		return states[index].At > at
	})
	return cloneState(states[nextIndex-1]), nil
}

// Transitions returns independent instructions for all nonempty changes after time zero.
// Empty declarations remain available through StateAt without scheduling needless work.
func (plan *Compiled) Transitions() []Transition {
	result := make([]Transition, len(plan.transitions))
	for index, transition := range plan.transitions {
		result[index] = cloneTransition(transition)
	}
	return result
}

// cloneState copies collection storage, including the individual client overrides.
func cloneState(state models.NormalizedState) models.NormalizedState {
	state.LoadBalancer = cloneLoadBalancer(state.LoadBalancer)
	state.Backends = cloneBackends(state.Backends)
	state.ClientGroups = cloneGroups(state.ClientGroups)
	return state
}

func cloneLoadBalancer(config models.NormalizedLoadBalancerConfig) models.NormalizedLoadBalancerConfig {
	if config.Interfaces != nil {
		interfaces := *config.Interfaces
		config.Interfaces = &interfaces
	}
	return config
}

func cloneBackends(backends []models.NormalizedBackendState) []models.NormalizedBackendState {
	result := slices.Clone(backends)
	for index := range result {
		result[index].Capacity = models.CloneCapacity(result[index].Capacity)
	}
	return result
}

// cloneGroups keeps the compact group representation while detaching nested overrides.
func cloneGroups(groups []models.NormalizedClientGroup) []models.NormalizedClientGroup {
	result := slices.Clone(groups)
	for index := range result {
		result[index].Overrides = slices.Clone(result[index].Overrides)
	}
	return result
}

// cloneTransition prevents edits to returned instructions from changing the stored plan.
func cloneTransition(transition Transition) Transition {
	if transition.LoadBalancer != nil {
		update := *transition.LoadBalancer
		update.Config = cloneLoadBalancer(update.Config)
		transition.LoadBalancer = &update
	}

	transition.Backends.Added = cloneBackends(transition.Backends.Added)
	transition.Backends.Updated = slices.Clone(transition.Backends.Updated)
	for index := range transition.Backends.Updated {
		config := &transition.Backends.Updated[index].Config
		config.Capacity = models.CloneCapacity(config.Capacity)
	}
	transition.Backends.Removed = slices.Clone(transition.Backends.Removed)

	transition.ClientGroups.Added = cloneGroups(transition.ClientGroups.Added)
	transition.ClientGroups.Updated = slices.Clone(transition.ClientGroups.Updated)
	for index := range transition.ClientGroups.Updated {
		config := &transition.ClientGroups.Updated[index].Config
		config.Overrides = slices.Clone(config.Overrides)
	}
	transition.ClientGroups.Stopped = slices.Clone(transition.ClientGroups.Stopped)
	return transition
}
