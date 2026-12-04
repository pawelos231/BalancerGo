package models

import (
	"encoding/json"
	"slices"
)

// WithInitialProfiles attaches checked choices without exposing their mutable storage.
// Resolution supplies matching names and choices after validating each profile.
func WithInitialProfiles(links DirectionalLinks, distribution string, names []string, choices []DirectionalLinks) DirectionalLinks {
	links.initialProfiles = &initialNetworkProfiles{
		distribution: distribution,
		names:        slices.Clone(names),
		choices:      slices.Clone(choices),
	}
	return links
}

// MarshalJSON keeps old scalar scenarios unchanged when no process is enabled.
func (config LinkConfig) MarshalJSON() ([]byte, error) {
	type plain LinkConfig
	var bandwidth *BandwidthProcessConfig
	var loss *LossProcessConfig
	var duplication *DuplicationConfig
	if config.BandwidthProcess != (BandwidthProcessConfig{}) {
		bandwidth = &config.BandwidthProcess
	}
	if config.LossProcess != (LossProcessConfig{}) {
		loss = &config.LossProcess
	}
	if config.Duplication != (DuplicationConfig{}) {
		duplication = &config.Duplication
	}
	return json.Marshal(struct {
		plain
		BandwidthProcess *BandwidthProcessConfig `json:"bandwidthProcess,omitempty"`
		LossProcess      *LossProcessConfig      `json:"lossProcess,omitempty"`
		Duplication      *DuplicationConfig      `json:"duplication,omitempty"`
	}{plain(config), bandwidth, loss, duplication})
}

// InitialProfileDistribution names the sampler used once when this endpoint is born.
func (links DirectionalLinks) InitialProfileDistribution() string {
	if links.initialProfiles == nil {
		return ""
	}
	return links.initialProfiles.distribution
}

func (links DirectionalLinks) InitialProfileCount() int {
	if links.initialProfiles == nil {
		return 0
	}
	return len(links.initialProfiles.names)
}

// SelectInitialProfile converts a checked sampled index into its prepared class.
func (links DirectionalLinks) SelectInitialProfile(index int) (DirectionalLinks, string) {
	if links.initialProfiles == nil || index < 0 || index >= len(links.initialProfiles.choices) {
		panic("scenario: initial network profile index is outside its checked choices")
	}
	return links.initialProfiles.choices[index], links.initialProfiles.names[index]
}

// ResolveInitialProfile keeps a born endpoint in the same named class after an edit.
func (links DirectionalLinks) ResolveInitialProfile(name string) (DirectionalLinks, bool) {
	if links.initialProfiles == nil {
		return links, name == ""
	}
	index := slices.Index(links.initialProfiles.names, name)
	if index < 0 {
		return DirectionalLinks{}, false
	}
	return links.initialProfiles.choices[index], true
}

// NetworkEqual compares prepared choices by value, rather than pointer identity.
func NetworkEqual(left, right DirectionalLinks) bool {
	if left.ToLoadBalancer != right.ToLoadBalancer || left.FromLoadBalancer != right.FromLoadBalancer {
		return false
	}
	if left.initialProfiles == nil || right.initialProfiles == nil {
		return left.initialProfiles == right.initialProfiles
	}
	a, b := left.initialProfiles, right.initialProfiles
	if a.distribution != b.distribution || !slices.Equal(a.names, b.names) || len(a.choices) != len(b.choices) {
		return false
	}
	for index := range a.choices {
		if !NetworkEqual(a.choices[index], b.choices[index]) {
			return false
		}
	}
	return true
}
