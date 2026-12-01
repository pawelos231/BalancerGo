package host

// WorkKind identifies an owner's operation without exposing it to the CPU host.
type WorkKind uint16

// WorkToken identifies saved owner state. Its zero value can represent stateless work.
type WorkToken struct {
	index      int
	generation uint64
}

// WorkReceiver owns the data and behavior of accepted CPU work.
type WorkReceiver interface {
	// HandleWork runs after service; release saved data before running owner logic.
	HandleWork(token WorkToken, kind WorkKind)
	// DiscardWork releases saved data without performing model actions.
	DiscardWork(token WorkToken, kind WorkKind)
}

type workSlot[T any] struct {
	value      T
	generation uint64
}

// WorkStore keeps typed values in reusable slots. Tokens expire when taken or cleared.
type WorkStore[T any] struct {
	slots          []workSlot[T]
	free           []int
	nextGeneration uint64
}

// Put saves a value and returns its token.
// A reused slot gets a new generation, so an old token cannot take its replacement.
func (s *WorkStore[T]) Put(value T) WorkToken {
	if s.nextGeneration == ^uint64(0) {
		panic("host: work generation overflow")
	}
	s.nextGeneration++
	index := len(s.slots)
	if last := len(s.free) - 1; last >= 0 {
		index = s.free[last]
		s.free = s.free[:last]
	} else {
		s.slots = append(s.slots, workSlot[T]{})
		if cap(s.free) < cap(s.slots) {
			free := make([]int, len(s.free), cap(s.slots))
			copy(free, s.free)
			s.free = free
		}
	}
	s.slots[index] = workSlot[T]{value: value, generation: s.nextGeneration}
	return WorkToken{index: index, generation: s.nextGeneration}
}

// Take removes and returns a saved value, then frees its slot for another job.
// Taking the same token twice returns false the second time.
func (s *WorkStore[T]) Take(token WorkToken) (T, bool) {
	value, ok := s.read(token)
	if !ok {
		return value, false
	}
	s.releaseSlot(token.index)
	return value, true
}

// releaseSlot clears an already-checked slot and makes it reusable.
// Call before any callback can clear or reuse that slot.
func (s *WorkStore[T]) releaseSlot(index int) {
	s.slots[index] = workSlot[T]{}
	s.free = append(s.free, index)
}

// Clear releases storage while keeping old tokens expired after the next Put.
func (s *WorkStore[T]) Clear() {
	s.slots = nil
	s.free = nil
}

func (s *WorkStore[T]) read(token WorkToken) (T, bool) {
	if token.generation == 0 || token.index < 0 || token.index >= len(s.slots) ||
		s.slots[token.index].generation != token.generation {
		var zero T
		return zero, false
	}
	return s.slots[token.index].value, true
}

// slot is valid only until the store changes or outside code runs.
func (s *WorkStore[T]) slot(token WorkToken) *T {
	if token.generation == 0 || token.index < 0 || token.index >= len(s.slots) ||
		s.slots[token.index].generation != token.generation {
		return nil
	}
	return &s.slots[token.index].value
}

func (s *WorkStore[T]) replace(token WorkToken, value T) bool {
	if _, ok := s.read(token); !ok {
		return false
	}
	s.slots[token.index].value = value
	return true
}
