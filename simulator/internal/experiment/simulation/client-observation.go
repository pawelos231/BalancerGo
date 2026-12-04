package simulation

import (
	"strconv"
	"strings"

	packetmodel "load-balancer/internal/network/packet"
)

// ClientObservation finds a retained lifetime slot directly. For example,
// client/regular/20 refers to the 21st client born in group regular.
func (s *World) ClientObservation(id string) (ClientObservation, bool) {
	if !strings.HasPrefix(id, "client/") {
		return ClientObservation{}, false
	}
	separator := strings.LastIndex(id, "/")
	if separator <= len("client/") {
		return ClientObservation{}, false
	}
	group := s.clientGroups[id[len("client/"):separator]]
	index, err := strconv.Atoi(id[separator+1:])
	if err != nil || group == nil || index < 0 || index >= len(group.ClientIndices) {
		return ClientObservation{}, false
	}
	runtime := s.clients[group.ClientIndices[index]]
	if runtime.ID != id {
		return ClientObservation{}, false
	}
	return ClientObservation{
		ID: runtime.ID, GroupID: runtime.GroupID, Index: runtime.Index, Config: runtime.Config,
		State: runtime.Client.GetState(), Active: !runtime.Client.IsTerminated(),
		Completed: runtime.Client.StreamCompleted(),
	}, true
}

// ClientBackend reads the LB mapping without copying the whole connection table.
func (s *World) ClientBackend(key packetmodel.ClientKey) string {
	return s.lb.BackendForClient(key)
}
