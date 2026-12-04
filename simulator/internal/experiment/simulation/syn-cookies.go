package simulation

import (
	"encoding/binary"

	"load-balancer/internal/randomness"
)

// Each creation advances only this backend's dedicated key stream, including ID re-additions.
func (s *World) nextSYNCookieKey(id string) [32]byte {
	rng := s.randomGenerators.Stream(BackendNodeID(id), randomness.SYNCookieSecret)
	var key [32]byte
	for index := 0; index < len(key); index += 8 {
		binary.LittleEndian.PutUint64(key[index:index+8], rng.Uint64())
	}
	return key
}
