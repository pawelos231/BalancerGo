package presentation

import (
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/simulation"
)

func transferSource(client simulation.ClientObservation) bool {
	return client.Config.SourceMode != scenariomodels.SourceSYNOnly
}

func sourceMode(client simulation.ClientObservation) string {
	if client.Config.SourceMode == scenariomodels.SourceSYNOnly {
		return string(scenariomodels.SourceSYNOnly)
	}
	return string(scenariomodels.SourceTCP)
}
