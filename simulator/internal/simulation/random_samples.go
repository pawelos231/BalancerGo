package simulation

import "time"

// durationProfileSampler binds checked settings to one resource-owned random stream.
// Preparing or reading configuration does not draw; invoking the callback does.
func (s *World) durationProfileSampler(id, phenomenon, name string) func() time.Duration {
	if name == "" {
		return nil
	}
	sampler := s.timeline.plan.RandomSampler(name)
	if sampler == nil {
		panic("simulation: runtime profile was not prepared before Start")
	}
	rng := s.randomGenerators.Stream(id, phenomenon)
	return func() time.Duration { return time.Duration(sampler.Sample(rng)) }
}
