package controlplane

// StaticPolicy restores nominal base weights without requiring delivered measurements.
// Health and drain remain separate gates applied by the routing owner.
type StaticPolicy struct{}

// Decide keeps nominal values; a drained backend with base 0.25 still proposes 0.25.
func (StaticPolicy) Decide(observation Observation) []Proposal {
	proposals := make([]Proposal, len(observation.Backends))
	for index, backend := range observation.Backends {
		proposals[index] = Proposal{BackendID: backend.ID, Weight: backend.BaseWeight, Reason: ReasonStaticBase}
	}
	return proposals
}
