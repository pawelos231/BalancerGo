package algorithms

import (
	"encoding/binary"
	"hash/fnv"
	"sort"
)

// hashStrings uses FNV-1a 64 with a little-endian length before each string.
// For example, ["ab", "c"] stays different from ["a", "bc"] before hashing.
func hashStrings(values ...string) uint64 {
	hash := fnv.New64a()
	var length [8]byte
	for _, value := range values {
		binary.LittleEndian.PutUint64(length[:], uint64(len(value)))
		_, _ = hash.Write(length[:])
		_, _ = hash.Write([]byte(value))
	}
	return hash.Sum64()
}

// sortedHashCandidates sorts positive-weight backends by ID, including temporarily full hosts.
// Capacity is checked after hashing so a full host falls back to its next neighbor.
func sortedHashCandidates(candidates []Candidate) []int {
	indexes := make([]int, 0, len(candidates))
	for index, candidate := range candidates {
		if candidate.Weight.Value() > 0 {
			indexes = append(indexes, index)
		}
	}
	sort.SliceStable(indexes, func(first, second int) bool {
		return candidates[indexes[first]].ID < candidates[indexes[second]].ID
	})
	return indexes
}
