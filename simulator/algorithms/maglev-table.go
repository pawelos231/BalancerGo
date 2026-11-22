package algorithms

// prepareTable reuses a table while sorted IDs and its prime size are unchanged.
// Each backend advances through its own permutation, taking one free slot per turn.
func (algorithm *Maglev) prepareTable(candidates []Candidate, indexes []int, size int) {
	unchanged := algorithm.cachedTableSize == size && len(algorithm.backendIDs) == len(indexes)
	if unchanged {
		for owner, index := range indexes {
			if algorithm.backendIDs[owner] != candidates[index].ID {
				unchanged = false
				break
			}
		}
	}
	if unchanged {
		return
	}

	algorithm.cachedTableSize = size
	algorithm.backendIDs = make([]string, len(indexes))
	algorithm.table = make([]int, size)
	for slot := range algorithm.table {
		algorithm.table[slot] = -1
	}
	positions := make([]int, len(indexes))
	skips := make([]int, len(indexes))
	for owner, index := range indexes {
		id := candidates[index].ID
		algorithm.backendIDs[owner] = id
		positions[owner] = int(mixedHashStrings("maglev-offset-v1", id) % uint64(size))
		skips[owner] = int(mixedHashStrings("maglev-skip-v1", id)%uint64(size-1)) + 1
	}

	filled := 0
	for {
		for owner := range indexes {
			// Store the next position directly, avoiding an N-by-M permutation matrix.
			slot := positions[owner]
			for algorithm.table[slot] != -1 {
				slot = (slot + skips[owner]) % size
			}
			algorithm.table[slot] = owner
			positions[owner] = (slot + skips[owner]) % size
			filled++
			if filled == size {
				return
			}
		}
	}
}
