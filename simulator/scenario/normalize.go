package scenario

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	"load-balancer/algorithms"
	"load-balancer/randomness/source"
	"load-balancer/randomness/summary"
)

// Normalize checks the whole timeline before returning any usable configuration.
// Each state starts from fixed defaults; no world or per-client objects are created.
func Normalize(input Scenario) (Normalized, error) {
	resolved, _, err := normalize(input)
	return resolved, err
}

// normalize retains immutable CPU samplers for Compile without exposing them in settings.
func normalize(input Scenario) (Normalized, map[string]source.IntegerSampler, error) {
	if err := checkDocument(input); err != nil {
		return Normalized{}, nil, err
	}

	fixed, profiles, err := normalizeFixed(input.Fixed)
	if err != nil {
		return Normalized{}, nil, err
	}
	times, err := timelineTimes(input.States, fixed.Execution.Duration)
	if err != nil {
		return Normalized{}, nil, err
	}

	result := Normalized{
		ScenarioVersion: CurrentScenarioVersion,
		Fixed:           fixed,
		States:          make([]NormalizedState, 0, len(times)),
	}
	identities := timelineIdentities{entities: make(map[string]*timelineIdentity)}
	preparedSamplers := make(map[string]source.IntegerSampler)
	preparedMeans := make(map[string]summary.Result)

	if !onlySYNOnlyGroups(input.States) {
		if err := validateStreamRandomBindings(
			fixed.DefaultStream, input.Fixed.RandomProfiles, preparedSamplers, "fixed.workload.defaults",
		); err != nil {
			return Normalized{}, nil, err
		}
	}
	if err := validateFixedNetworkRandomBindings(input.Fixed, preparedSamplers); err != nil {
		return Normalized{}, nil, err
	}

	// Numeric order lets identity checks notice removals between two declarations.
	for index, at := range times {
		key := strconv.FormatInt(int64(at), 10)
		state, err := normalizeState(
			input.States[key],
			input.Fixed,
			profiles,
			preparedSamplers,
			&identities,
			at,
			index,
		)
		if err != nil {
			return Normalized{}, nil, err
		}
		if err := validateControlPlaneAlgorithm(
			fixed.ControlPlane, state.LoadBalancer.Algorithm, documentMapPath("states", key)+".resources.loadBalancer.algorithm",
		); err != nil {
			return Normalized{}, nil, err
		}
		if err := resolveCapacityWeights(&state, fixed, input.Fixed.RandomProfiles, preparedMeans); err != nil {
			return Normalized{}, nil, err
		}
		result.States = append(result.States, state)
	}

	result.TotalClients = identities.reservedClients
	return result, preparedSamplers, nil
}

// normalizeFixed resolves TCP and shared defaults once for the entire document.
func normalizeFixed(input FixedConfig) (NormalizedFixedConfig, map[string]LinkPatch, error) {
	baseWeights := BaseWeightConfig{Policy: "manual"}
	if input.BaseWeights != nil {
		baseWeights = *input.BaseWeights
		if baseWeights.Policy != "manual" && baseWeights.Policy != "auto" {
			return NormalizedFixedConfig{}, nil, fmt.Errorf("fixed.baseWeights.policy: must be manual or auto")
		}
	}

	if err := validateExecution(input.Execution); err != nil {
		return NormalizedFixedConfig{}, nil, fmt.Errorf("fixed.%w", err)
	}
	if input.Execution.Duration == 0 {
		return NormalizedFixedConfig{}, nil, fmt.Errorf("fixed.execution.durationNanoseconds: must be positive")
	}
	if err := validateID(input.LoadBalancer.ID, "fixed.loadBalancer.id"); err != nil {
		return NormalizedFixedConfig{}, nil, err
	}
	if err := validateRandomProfiles(input.RandomProfiles); err != nil {
		return NormalizedFixedConfig{}, nil, err
	}

	tcp, err := normalizeTCP(input.TCP)
	if err != nil {
		return NormalizedFixedConfig{}, nil, fmt.Errorf("fixed.%w", err)
	}
	healthChecks, err := normalizeHealthChecks(input.HealthChecks)
	if err != nil {
		return NormalizedFixedConfig{}, nil, err
	}
	controlPlane, err := normalizeControlPlane(input.ControlPlane)
	if err != nil {
		return NormalizedFixedConfig{}, nil, err
	}
	if err := validateLink(input.Network.Defaults, "fixed.network.defaults"); err != nil {
		return NormalizedFixedConfig{}, nil, err
	}
	profiles, err := normalizeProfiles(input.Network)
	if err != nil {
		return NormalizedFixedConfig{}, nil, fmt.Errorf("fixed.%w", err)
	}
	stream, err := normalizeStream(input.Workload.Defaults, "fixed.workload.defaults")
	if err != nil {
		return NormalizedFixedConfig{}, nil, err
	}

	return NormalizedFixedConfig{
		Execution:       input.Execution,
		TCP:             tcp,
		BaseWeights:     baseWeights,
		ControlPlane:    controlPlane,
		HealthChecks:    healthChecks,
		LoadBalancer:    input.LoadBalancer,
		NetworkDefaults: input.Network.Defaults,
		DefaultStream:   stream,
	}, profiles, nil
}

// timelineTimes requires a state at zero and sorts timestamps as exact nanoseconds.
// Canonical spelling has already been checked by checkDocument.
func timelineTimes(states map[string]StateConfig, duration time.Duration) ([]time.Duration, error) {
	if _, exists := states["0"]; !exists {
		return nil, fmt.Errorf("states: a state at timestamp 0 is required")
	}

	times := make([]time.Duration, 0, len(states))
	for key := range states {
		nanoseconds, _ := strconv.ParseInt(key, 10, 64)
		at := time.Duration(nanoseconds)
		if at >= duration {
			return nil, fmt.Errorf(
				"%s: timestamp must be below the simulation duration",
				documentMapPath("states", key),
			)
		}
		times = append(times, at)
	}
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	return times, nil
}

// normalizeState resolves a complete state and checks its identities against earlier states.
func normalizeState(
	input StateConfig,
	fixed FixedConfig,
	profiles map[string]LinkPatch,
	preparedSamplers map[string]source.IntegerSampler,
	identities *timelineIdentities,
	at time.Duration,
	stateIndex int,
) (NormalizedState, error) {
	path := documentMapPath("states", strconv.FormatInt(int64(at), 10))
	lbPath := path + ".resources.loadBalancer"
	loadBalancer, err := normalizeLoadBalancer(input.Resources.LoadBalancer, fixed.LoadBalancer.ID, fixed.Execution.Duration, lbPath)
	if err != nil {
		return NormalizedState{}, err
	}
	if err := validateHostProfile(
		loadBalancer.Host, fixed.RandomProfiles, preparedSamplers, lbPath+".host",
	); err != nil {
		return NormalizedState{}, err
	}
	if len(input.Resources.Backends) > MaxBackends {
		return NormalizedState{}, fmt.Errorf("%s.resources.backends: count must not exceed %d", path, MaxBackends)
	}
	if loadBalancer.Algorithm == "consistentHashing" &&
		len(input.Resources.Backends) > algorithms.MaxHashRingPoints/loadBalancer.HashVirtualNodes {
		return NormalizedState{}, fmt.Errorf("%s.hashVirtualNodes: backend count times virtual nodes must not exceed 2000000", lbPath)
	}
	if loadBalancer.Algorithm == "maglev" && len(input.Resources.Backends) > loadBalancer.MaglevTableSize {
		return NormalizedState{}, fmt.Errorf("%s.maglevTableSize: must be at least the declared backend count", lbPath)
	}

	result := NormalizedState{
		At:           at,
		LoadBalancer: loadBalancer,
		Backends:     make([]NormalizedBackendState, 0, len(input.Resources.Backends)),
		ClientGroups: make([]NormalizedClientGroup, 0, len(input.Workload.ClientGroups)),
	}
	usedIDs := map[string]string{fixed.LoadBalancer.ID: "fixed.loadBalancer.id"}
	usedAddresses := make(map[string]string)
	defaultLinks := DirectionalLinks{
		ToLoadBalancer:   fixed.Network.Defaults,
		FromLoadBalancer: fixed.Network.Defaults,
	}

	// Empty backend lists are legal, for example during a complete outage.
	for index, backend := range input.Resources.Backends {
		backendPath := fmt.Sprintf("%s.resources.backends[%d]", path, index)
		if fixed.BaseWeights != nil && fixed.BaseWeights.Policy == "auto" && backend.Network.InitialProfileSelection != nil {
			return NormalizedState{}, fmt.Errorf("%s.network.initialProfileSelection: is not supported with capacity weights", backendPath)
		}
		if err := registerID(usedIDs, backend.ID, backendPath+".id"); err != nil {
			return NormalizedState{}, err
		}
		key := endpointKey(backend.Address, backend.Port)
		if err := validateAddress(backend.Address, backend.Port, usedAddresses, backendPath, key); err != nil {
			return NormalizedState{}, err
		}
		if err := identities.backend(backend, backendPath, stateIndex); err != nil {
			return NormalizedState{}, err
		}

		resolved, err := normalizeBackendState(
			backend,
			fixed.Execution.Duration,
			defaultLinks,
			profiles,
			backendPath,
		)
		if err != nil {
			return NormalizedState{}, err
		}
		if err := validateHostProfile(
			resolved.Host, fixed.RandomProfiles, preparedSamplers, backendPath+".host",
		); err != nil {
			return NormalizedState{}, err
		}
		result.Backends = append(result.Backends, resolved)
	}

	// Preserve generator order and reserve historical slots without expanding clients.
	for index, group := range input.Workload.ClientGroups {
		groupPath := fmt.Sprintf("%s.workload.clientGroups[%d]", path, index)
		if err := registerID(usedIDs, group.ID, groupPath+".id"); err != nil {
			return NormalizedState{}, err
		}
		clientSlots, err := identities.group(group, at, groupPath, stateIndex)
		if err != nil {
			return NormalizedState{}, err
		}
		resolved, err := normalizeGroup(
			group,
			clientSlots,
			fixed.Workload.Defaults,
			defaultLinks,
			profiles,
			groupPath,
		)
		if err != nil {
			return NormalizedState{}, err
		}
		result.TotalClients += group.Count
		result.ClientGroups = append(result.ClientGroups, resolved)
	}
	if err := validateWorkloadRandomBindings(result, fixed.RandomProfiles, preparedSamplers, path); err != nil {
		return NormalizedState{}, err
	}
	if err := validateNetworkRandomBindings(result, fixed.RandomProfiles, preparedSamplers, path); err != nil {
		return NormalizedState{}, err
	}
	if err := validateAvailabilityBindings(result, fixed.RandomProfiles, preparedSamplers, path); err != nil {
		return NormalizedState{}, err
	}
	return result, nil
}

// normalizeBackendState resolves links, CPU and availability afresh for this state.
func normalizeBackendState(
	input BackendStateConfig,
	duration time.Duration,
	links DirectionalLinks,
	profiles map[string]LinkPatch,
	path string,
) (NormalizedBackendState, error) {
	// Missing weights resolve anew in every full state, including after a zero weight.
	weight := algorithms.Weight{}
	if input.Weight != nil {
		var err error
		weight, err = algorithms.NewWeight(*input.Weight)
		if err != nil {
			return NormalizedBackendState{}, fmt.Errorf("%s.weight: %w", path, err)
		}
	}

	network, err := resolveNetwork(links, input.Network, profiles, path+".network")
	if err != nil {
		return NormalizedBackendState{}, err
	}
	host, err := normalizeHost(input.Host, duration, path+".host")
	if err != nil {
		return NormalizedBackendState{}, err
	}
	protection, err := normalizeProtection(input.Protection, path+".protection")
	if err != nil {
		return NormalizedBackendState{}, err
	}

	result := NormalizedBackendState{
		NormalizedBackend: NormalizedBackend{
			Protection:     protection,
			ID:             input.ID,
			Name:           input.Name,
			Address:        input.Address,
			Port:           input.Port,
			Network:        network,
			Host:           host,
			Weight:         weight.Value(),
			WeightDeclared: weight.IsExplicit(),
			BaseWeight:     weight.Value(),
		},
		PhysicalAvailable:   true,
		AdministrativeState: BackendAdminActive,
	}
	if input.PhysicalAvailable != nil {
		result.PhysicalAvailable = *input.PhysicalAvailable
	}
	if input.Availability != nil {
		if err := validateBackendAvailability(*input.Availability, path+".availability"); err != nil {
			return NormalizedBackendState{}, err
		}
		result.Availability = *input.Availability
	}
	if input.AdministrativeState != nil {
		result.AdministrativeState = *input.AdministrativeState
	}
	if result.AdministrativeState != BackendAdminActive && result.AdministrativeState != BackendAdminDrain {
		return NormalizedBackendState{}, fmt.Errorf("%s.administrativeState: must be active or drain", path)
	}
	return result, nil
}
