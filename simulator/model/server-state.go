package model

import "load-balancer/host"

type ServerState struct {
	Host                    host.Stats
	Admission               AdmissionStats
	ECN                     ECNState
	ACK                     ACKState
	ID                      string
	Name                    string
	Address                 string
	ReceivedPayloadBytes    uint64
	ReceivedDataPackets     uint64
	CpuUsage                float64 // Mean modeled core utilization in virtual time, in 0..1.
	ActiveConnections       uint32
	HalfOpenConnections     uint32
	MaxHalfOpen             uint32
	PeakHalfOpenConnections uint32
	LatencyP95Milli         uint32
	NumberOfHandledPackets  uint32
	Port                    uint16
	Active                  bool
	Draining                bool
	HealthTCP               bool
}
