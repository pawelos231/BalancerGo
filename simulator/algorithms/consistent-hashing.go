package algorithms

import (
	"errors"
	"sort"
	"strconv"
)

const (
	DefaultHashVirtualNodes = 128
	MaxHashVirtualNodes     = 1024
	MaxHashRingPoints       = 2_000_000
)

// ConsistentHashing gives each stable backend ID several positions on a shared ring.
// A flow uses the first clockwise position; full backends fall back to another owner.
type ConsistentHashing struct {
	VirtualNodes int // Zero uses 128 positions per backend.

	cachedVirtualNodes int
	backendIDs         []string
	points             []ringPoint
}

type ringPoint struct {
	position uint64
	owner    int // Position in backendIDs, independent of the caller's candidate order.
	replica  int
}

func (algorithm *ConsistentHashing) Pick(context SelectionContext, candidates []Candidate) (int, error) {
	key, err := flowHash(context.FlowKey)
	if err != nil {
		return -1, err
	}
	virtualNodes := algorithm.VirtualNodes
	if virtualNodes == 0 {
		virtualNodes = DefaultHashVirtualNodes
	}
	if virtualNodes < 1 || virtualNodes > MaxHashVirtualNodes {
		return -1, errors.New("consistent hashing virtual nodes must be between 1 and 1024")
	}
	indexes := sortedHashCandidates(candidates)
	if len(indexes) > MaxHashRingPoints/virtualNodes {
		return -1, errors.New("consistent hashing ring exceeds 2000000 points")
	}
	for position, index := range indexes {
		id := candidates[index].ID
		duplicate := position > 0 && candidates[indexes[position-1]].ID == id
		if id == "" || duplicate {
			return -1, errors.New("consistent hashing requires unique nonempty backend IDs")
		}
	}
	algorithm.prepareRing(candidates, indexes, virtualNodes)
	if len(algorithm.points) == 0 {
		return -1, errors.New("no available backends")
	}

	start := sort.Search(len(algorithm.points), func(index int) bool {
		return algorithm.points[index].position >= key
	})
	if start == len(algorithm.points) {
		start = 0
	}
	firstOwner := algorithm.points[start].owner
	first := indexes[firstOwner]
	if candidate := candidates[first]; candidate.MaxConnections == 0 || candidate.MappedConnections < candidate.MaxConnections {
		return first, nil
	}

	// Each owner needs checking once, even if many of its virtual points follow.
	checked := make([]bool, len(indexes))
	checked[firstOwner] = true
	remaining := len(indexes) - 1
	for offset := 1; offset < len(algorithm.points) && remaining > 0; offset++ {
		owner := algorithm.points[(start+offset)%len(algorithm.points)].owner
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

// prepareRing reuses positions while IDs and virtual-node count stay the same.
// Counts affect the current lookup; input order and positive weight sizes do not change positions.
func (algorithm *ConsistentHashing) prepareRing(candidates []Candidate, indexes []int, virtualNodes int) {
	unchanged := algorithm.cachedVirtualNodes == virtualNodes && len(algorithm.backendIDs) == len(indexes)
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

	algorithm.cachedVirtualNodes = virtualNodes
	algorithm.backendIDs = make([]string, len(indexes))
	algorithm.points = make([]ringPoint, 0, len(indexes)*virtualNodes)
	for owner, index := range indexes {
		id := candidates[index].ID
		algorithm.backendIDs[owner] = id
		for replica := range virtualNodes {
			algorithm.points = append(algorithm.points, ringPoint{
				position: mixedHashStrings("ring-v1", id, strconv.Itoa(replica)),
				owner:    owner,
				replica:  replica,
			})
		}
	}
	sort.Slice(algorithm.points, func(first, second int) bool {
		left, right := algorithm.points[first], algorithm.points[second]
		if left.position != right.position {
			return left.position < right.position
		}
		if left.owner != right.owner {
			return left.owner < right.owner
		}
		return left.replica < right.replica
	})
}
