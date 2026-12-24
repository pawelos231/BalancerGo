package controlplane

import "time"

// ProbeToken distinguishes resolved outcomes, including results at the same virtual instant.
type ProbeToken struct {
	ReplyCount   uint64
	TimeoutCount uint64
}

type probeSample struct {
	token        ProbeToken
	responseTime time.Duration
	timedOut     bool
}

// freshProbeSample excludes optimistic initial health and preserves valid zero RTT.
func freshProbeSample(backend Backend) (probeSample, bool) {
	probe := backend.LatencyProbe
	if !backend.LatencyProbeFresh || (probe.ReplyCount == 0 && probe.TimeoutCount == 0) {
		return probeSample{}, false
	}
	return probeSample{
		token:        ProbeToken{ReplyCount: probe.ReplyCount, TimeoutCount: probe.TimeoutCount},
		responseTime: probe.LastResponseTime,
		timedOut:     !probe.LastResultSucceeded,
	}, true
}
