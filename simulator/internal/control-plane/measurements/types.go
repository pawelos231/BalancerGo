// Package telemetry describes resource measurements independently from control policies.
package measurements

import "time"

// ReportWireSizeBytes includes the fixed resource payload and modeled control headers.
const ReportWireSizeBytes = 256

// Config selects a virtual sampling interval when resource reports are requested.
type Config struct {
	Interval time.Duration
}

// Report contains one completed local sampling window, frozen before transmission.
// CPU queues use time-weighted values; return-link queues are point observations.
type Report struct {
	Sequence               uint64
	WindowStart            time.Duration
	MeasuredAt             time.Duration
	CPUUtilization         float64
	MeanQueuedPackets      float64
	MeanQueueCapacity      float64
	QueueOccupancy         float64
	QueueFullTime          time.Duration
	CPUQueuedPackets       int
	CPUQueueCapacity       int
	OfferedPackets         uint64
	ProcessedPackets       uint64
	CPUQueueDroppedPackets uint64
	CPUDiscardedPackets    uint64

	// Physical traffic and the return queue; these include control packets.
	ReceiveBytes              uint64
	TransmitBytes             uint64
	ReturnQueuedPackets       int
	ReturnQueueCapacity       int
	ReturnOfferedPackets      uint64
	ReturnQueueDroppedPackets uint64
	ReturnLostPackets         uint64

	// Whether CPU measurements were enabled and available in this window.
	CPUEnabled        bool
	HasCPUUtilization bool
	HasQueueOccupancy bool
}

// Observation separates missing delivery from a delivered report containing zero load.
// DeliveredAt is recorded only after the LB finishes processing the report.
type Observation struct {
	Report      Report
	DeliveredAt time.Duration
	HasReport   bool
}
