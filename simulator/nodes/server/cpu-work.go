package server

import (
	"load-balancer/internal/control-plane/measurements"
	"load-balancer/internal/host"
	packetmodel "load-balancer/internal/network/packet"
)

const (
	packetCPUWork host.WorkKind = iota + 1
	ownedPacketCPUWork
	probeCPUWork
	resourceReportCPUWork
)

type packetWork struct {
	owner  packetmodel.PacketOwner
	packet *packetmodel.Packet
	valid  func() bool
}

type probeWork struct {
	probe measurements.Probe
	valid func() bool
}

type resourceReportWork struct {
	receiver host.WorkReceiver
	token    host.WorkToken
	kind     host.WorkKind
}

// HandleWork releases saved arguments before calling guards, TCP or another receiver.
func (s *Server) HandleWork(token host.WorkToken, kind host.WorkKind) {
	switch kind {
	case packetCPUWork, ownedPacketCPUWork:
		work, ok := s.packetWork.Take(token)
		if !ok || s.Killed || !s.Active {
			return
		}
		if kind == ownedPacketCPUWork {
			if work.owner == nil || !s.deliveryValidator.AllowsDelivery(work.owner) {
				return
			}
		} else if work.valid != nil && !work.valid() {
			return
		}
		s.processPacket(work.packet)
	case probeCPUWork:
		work, ok := s.probeWork.Take(token)
		if !ok || s.Killed || !s.Active || (work.valid != nil && !work.valid()) {
			return
		}
		if s.probeSender != nil {
			s.probeSender(work.probe)
		}
	case resourceReportCPUWork:
		work, ok := s.reportWork.Take(token)
		if !ok {
			return
		}
		if s.Killed || !s.Active {
			work.receiver.DiscardWork(work.token, work.kind)
			return
		}
		work.receiver.HandleWork(work.token, work.kind)
	}
}

// DiscardWork only releases pending data, including a forwarded report request.
func (s *Server) DiscardWork(token host.WorkToken, kind host.WorkKind) {
	switch kind {
	case packetCPUWork, ownedPacketCPUWork:
		s.packetWork.Take(token)
	case probeCPUWork:
		s.probeWork.Take(token)
	case resourceReportCPUWork:
		if work, ok := s.reportWork.Take(token); ok {
			work.receiver.DiscardWork(work.token, work.kind)
		}
	}
}
