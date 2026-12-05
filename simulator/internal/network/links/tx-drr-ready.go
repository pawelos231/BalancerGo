package links

// Separate NIC dispatch checks readiness frequently while endpoint links remain
// busy. Cache only the number of eligible heads; credit, cursor and flow visits
// still belong to the unchanged DRR selection algorithm.
type drrReadiness struct {
	outputs  map[*Output]drrOutputReadiness
	eligible int
}

type drrOutputReadiness struct {
	heads int
	ready bool
}

func (cache *drrReadiness) refresh(output *Output) {
	state := cache.outputs[output]
	if state.heads == 0 {
		delete(cache.outputs, output)
		return
	}
	ready := output.ready()
	if ready != state.ready {
		if ready {
			cache.eligible += state.heads
		} else {
			cache.eligible -= state.heads
		}
		state.ready = ready
		cache.outputs[output] = state
	}
}

func (s *drrScheduler) addReadyHead(output *Output) {
	if s.readiness == nil {
		return
	}
	cache := s.readiness
	cache.refresh(output)
	state := cache.outputs[output]
	if state.heads == 0 {
		state.ready = output.ready()
	}
	state.heads++
	if state.ready {
		cache.eligible++
	}
	cache.outputs[output] = state
}

func (s *drrScheduler) removeReadyHead(output *Output) {
	if s.readiness == nil {
		return
	}
	cache := s.readiness
	cache.refresh(output)
	state := cache.outputs[output]
	state.heads--
	if state.ready {
		cache.eligible--
	}
	if state.heads == 0 {
		delete(cache.outputs, output)
	} else {
		cache.outputs[output] = state
	}
}
