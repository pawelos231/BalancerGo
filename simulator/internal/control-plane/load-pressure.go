package controlplane

import (
	"math"

	measurements "load-balancer/internal/control-plane/measurements"
)

// LoadPressure takes the largest known resource ratio and clamps it to [0,1].
// Zero denominators are unknown; measured zero remains valid recovery evidence.
func LoadPressure(report measurements.Report) (float64, bool) {
	pressure, known := 0.0, false
	include := func(ratio float64) {
		if math.IsNaN(ratio) || math.IsInf(ratio, 0) || ratio < 0 {
			return
		}
		known = true
		pressure = max(pressure, min(1, ratio))
	}
	if report.HasCPUUtilization {
		include(report.CPUUtilization)
	}
	if report.HasQueueOccupancy {
		include(report.QueueOccupancy)
	}
	if report.ReturnQueueCapacity > 0 {
		include(float64(report.ReturnQueuedPackets) / float64(report.ReturnQueueCapacity))
	}
	if report.OfferedPackets > 0 {
		include(float64(report.CPUQueueDroppedPackets) / float64(report.OfferedPackets))
	}
	if report.ReturnOfferedPackets > 0 {
		include(float64(report.ReturnQueueDroppedPackets) / float64(report.ReturnOfferedPackets))
	}
	return pressure, known
}

type loadSample struct {
	sequence uint64
	pressure float64
}

// freshLoadSample reads only the delivered report and leaves unknown pressure unconsumed.
func freshLoadSample(backend Backend) (loadSample, bool) {
	observation := backend.ResourceReport
	if !backend.ResourceReportFresh || !observation.HasReport || observation.Report.Sequence == 0 {
		return loadSample{}, false
	}
	pressure, known := LoadPressure(observation.Report)
	return loadSample{sequence: observation.Report.Sequence, pressure: pressure}, known
}
