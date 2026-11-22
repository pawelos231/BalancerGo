package algorithms

import "errors"

const (
	DefaultMaglevTableSize = 65537
	MinMaglevTableSize     = 17
	MaxMaglevTableSize     = 65537
)

// Maglev keeps a deterministic lookup table built from stable backend IDs.
// Table construction follows https://research.google.com/pubs/archive/44824.pdf, section 3.4.
type Maglev struct {
	TableSize int // Zero uses the default prime size, 65537.

	cachedTableSize int
	backendIDs      []string
	table           []int // Each slot owns an index in the sorted backendIDs slice.
}

// ValidMaglevTableSize bounds allocation and ensures permutations can visit every slot.
func ValidMaglevTableSize(size int) bool {
	if size < MinMaglevTableSize || size > MaxMaglevTableSize || size%2 == 0 {
		return false
	}
	for divisor := 3; divisor*divisor <= size; divisor += 2 {
		if size%divisor == 0 {
			return false
		}
	}
	return true
}

func (algorithm *Maglev) Pick(context SelectionContext, candidates []Candidate) (int, error) {
	key, err := flowHash(context.FlowKey)
	if err != nil {
		return -1, err
	}
	size := algorithm.TableSize
	if size == 0 {
		size = DefaultMaglevTableSize
	}
	if size != algorithm.cachedTableSize && !ValidMaglevTableSize(size) {
		return -1, errors.New("maglev table size must be prime and between 17 and 65537")
	}
	indexes := sortedHashCandidates(candidates)
	if len(indexes) > size {
		return -1, errors.New("maglev backend count must not exceed table size")
	}
	for position, index := range indexes {
		id := candidates[index].ID
		duplicate := position > 0 && candidates[indexes[position-1]].ID == id
		if id == "" || duplicate {
			return -1, errors.New("maglev requires unique nonempty backend IDs")
		}
	}
	if len(indexes) == 0 {
		algorithm.backendIDs, algorithm.table = nil, nil
		return -1, errors.New("no available backends")
	}
	algorithm.prepareTable(candidates, indexes, size)
	start := int(key % uint64(size))
	firstOwner := algorithm.table[start]
	first := indexes[firstOwner]
	firstCandidate := candidates[first]
	if firstCandidate.MaxConnections == 0 || firstCandidate.MappedConnections < firstCandidate.MaxConnections {
		return first, nil
	}

	// Simulator capacity policy: scan later table slots, without rebuilding for full hosts.
	// The paper's table algorithm does not define this connection-limit fallback.
	checked := make([]bool, len(indexes))
	checked[firstOwner] = true
	remaining := len(indexes) - 1
	for offset := 1; offset < size && remaining > 0; offset++ {
		owner := algorithm.table[(start+offset)%size]
		if checked[owner] {
			continue
		}
		checked[owner] = true
		remaining--
		index := indexes[owner]
		candidate := candidates[index]
		if candidate.MaxConnections == 0 || candidate.MappedConnections < candidate.MaxConnections {
			return index, nil
		}
	}
	return -1, errors.New("no available backends")
}
