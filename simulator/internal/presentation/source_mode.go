package presentation

import (
	"load-balancer/internal/simulation"
	"load-balancer/scenario"
)

func transferSource(client simulation.ClientObservation) bool {
	return client.Config.SourceMode != scenario.SourceSYNOnly
}

func sourceMode(client simulation.ClientObservation) string {
	if client.Config.SourceMode == scenario.SourceSYNOnly {
		return string(scenario.SourceSYNOnly)
	}
	return string(scenario.SourceTCP)
}
