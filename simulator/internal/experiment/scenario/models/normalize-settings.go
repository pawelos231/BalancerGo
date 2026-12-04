package models

import (
	"fmt"
	"sort"
	"strconv"
)

// Client returns one client's resolved settings without creating a runtime client.
// It uses group settings unless this index has an individual override.
func (group NormalizedClientGroup) Client(index int) (ClientConfig, error) {
	if index < 0 || index >= group.Count {
		return ClientConfig{}, fmt.Errorf("client index %d outside group %q", index, group.ID)
	}

	result := ClientConfig{
		ID:         "client/" + group.ID + "/" + strconv.Itoa(index),
		SourceMode: group.SourceMode,
		Network:    group.Network,
		Stream:     group.Stream,
	}

	if override, ok := group.Override(index); ok {
		result.Network = override.Network
		result.Stream = override.Stream
	}

	return result, nil
}

// Override looks up a sparse exception independently of the current birth budget.
// A retained client can outlive a reduction in Count.
func (group NormalizedClientGroup) Override(index int) (NormalizedClientOverride, bool) {
	position := sort.Search(len(group.Overrides), func(position int) bool {
		return group.Overrides[position].Index >= index
	})
	if position < len(group.Overrides) && group.Overrides[position].Index == index {
		return group.Overrides[position], true
	}
	return NormalizedClientOverride{}, false
}
