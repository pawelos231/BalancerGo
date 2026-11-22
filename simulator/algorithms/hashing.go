package algorithms

import (
	"encoding/binary"
	"errors"
	"hash/fnv"
	"net/netip"
	"sort"
	"strconv"

	"load-balancer/model"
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

// mixedHashStrings spreads FNV's high bits into its low bits before modulo selection.
// This avoids collapsing related source addresses and ports onto one small-pool bucket.
func mixedHashStrings(values ...string) uint64 {
	hash := hashStrings(values...)
	hash = (hash ^ (hash >> 30)) * 0xbf58476d1ce4e5b9
	hash = (hash ^ (hash >> 27)) * 0x94d049bb133111eb
	return hash ^ (hash >> 31)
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

// pickHashedBackend probes from the hashed home through sorted IDs until one has room.
// Full backends stay in the hash pool; they do not resize it for unrelated keys.
func pickHashedBackend(hash uint64, candidates []Candidate) (int, error) {
	indexes := sortedHashCandidates(candidates)
	if len(indexes) == 0 {
		return -1, errors.New("no available backends")
	}
	start := int(hash % uint64(len(indexes)))
	for offset := range indexes {
		index := indexes[(start+offset)%len(indexes)]
		candidate := candidates[index]
		if candidate.MaxConnections == 0 || candidate.MappedConnections < candidate.MaxConnections {
			return index, nil
		}
	}
	return -1, errors.New("no available backends")
}

// flowHash hashes flow-v1 and all five fields with length-prefixed FNV plus a 64-bit mix.
// IPs are canonical; ports are decimal and logical destinations such as lb.local stay literal.
func flowHash(key model.ClientKey) (uint64, error) {
	source, err := netip.ParseAddr(key.SrcIP)
	if err != nil || source.Zone() != "" {
		return 0, errors.New("flow hashing requires a valid unzoned source IP")
	}
	if key.DstIP == "" || key.Protocol == "" {
		return 0, errors.New("flow hashing requires a destination and protocol")
	}
	destination := key.DstIP
	if address, err := netip.ParseAddr(destination); err == nil {
		if address.Zone() != "" {
			return 0, errors.New("flow hashing requires an unzoned destination IP")
		}
		destination = address.Unmap().String()
	}
	return mixedHashStrings(
		"flow-v1",
		source.Unmap().String(),
		strconv.Itoa(int(key.SrcPort)),
		destination,
		strconv.Itoa(int(key.DstPort)),
		string(key.Protocol),
	), nil
}
