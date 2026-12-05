package compilation

import (
	"time"

	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness/source"
)

// Compiled holds checked states and the changes to apply after the initial state.
// Configuration accessors return copies; prepared random samplers are immutable.
type Compiled struct {
	scenario    models.Normalized
	transitions []Transition

	// One sampler per used profile, reusable by resources and later timeline states.
	preparedSamplers map[string]source.IntegerSampler

	// Links keep byte-sized IDs; this one table retains their original profile names.
	networkProfileIDs   map[string]uint8
	networkProfileNames []string
}

// Transition groups all changes at one virtual timestamp into one atomic update.
// Initial resources come from StateAt(0); this list starts after zero.
type Transition struct {
	Backends     BackendChanges
	ClientGroups ClientGroupChanges
	At           time.Duration
	LoadBalancer *LoadBalancerUpdate // Nil means no LB settings changed.
}

// LoadBalancerUpdate identifies which parts of the LB need new settings.
// For example, a timeout edit does not require reconfiguring its links or CPU.
type LoadBalancerUpdate struct {
	Config            models.NormalizedLoadBalancerConfig
	IngressChanged    bool
	InterfacesChanged bool
	ForwardingChanged bool
	HostChanged       bool
	AlgorithmChanged  bool
	TimeoutsChanged   bool
}

// BackendChanges compares membership by ID, regardless of list order in the document.
// Removal concerns that backend; it does not instantly terminate remote clients.
type BackendChanges struct {
	Added   []models.NormalizedBackendState
	Updated []BackendUpdate
	Removed []string
}

// BackendUpdate keeps unchanged links and CPU out of unrelated edits such as a new name.
type BackendUpdate struct {
	Config              models.NormalizedBackendState
	LinksChanged        bool
	HostChanged         bool
	NameChanged         bool
	AvailabilityChanged bool
	AdmissionChanged    bool
	WeightChanged       bool
	ProtectionChanged   bool
}

// ClientGroupChanges starts, updates or stops generators without deleting born clients.
// Stopped IDs keep their existing clients and their last link settings.
type ClientGroupChanges struct {
	Added   []models.NormalizedClientGroup
	Updated []ClientGroupUpdate
	Stopped []string
}

// ClientGroupUpdate separates birth timing, existing links and future stream settings.
// A stream edit never replaces the stream of a client that has already been born.
type ClientGroupUpdate struct {
	Config         models.NormalizedClientGroup
	ReplanArrivals bool // Only a count or client-gap change replans future births.
	LinksChanged   bool // Group links and resolved individual network overrides.
	StreamChanged  bool // Stream or source mode settings for future clients, including individual overrides.
}
