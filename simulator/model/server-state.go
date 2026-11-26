package model

import "load-balancer/host"

type ServerState struct {
	Admission               AdmissionStats
	ID                      string
	Name                    string
	Address                 string
	Port                    uint16
	Active                  bool
	Draining                bool
	HealthTCP               bool
	ActiveConnections       uint32
	HalfOpenConnections     uint32
	MaxHalfOpen             uint32
	PeakHalfOpenConnections uint32
	LatencyP95Milli         uint32
	NumberOfHandledPackets  uint32
	ReceivedPayloadBytes    uint64
	ReceivedDataPackets     uint64
	CpuUsage                float64 // Mean modeled core utilization in virtual time, in 0..1.
	Host                    host.Stats
	ECN                     ECNState
	ACK                     ACKState
}
