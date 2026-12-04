package live

import (
	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
)

// ResultStore exposes only the I/O repository; HTTP never receives live models.
func (api *scenarioAPI) ResultStore() *storage.Store { return api.storage }

func (api *scenarioAPI) RecordingProgress(runID string) (recording.Progress, bool) {
	if api.recording != nil {
		if progress, exists := api.recording.Status(runID); exists {
			return progress, true
		}
	}
	if record := api.control.currentRun(); record != nil && record.RunID == runID && record.RecordingError != "" {
		return recording.Progress{RunID: runID, Status: "error", Message: record.RecordingError}, true
	}
	return recording.Progress{}, false
}
