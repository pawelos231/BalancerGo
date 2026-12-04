package recording

import (
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/simulation"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/internal/results/metrics"
)

func (s *Sampler) clientCreated(client simulation.ClientObservation) {
	s.clientBoundary(client, metrics.SampleClientStart)
}

func (s *Sampler) clientEnded(client simulation.ClientObservation) {
	s.clientBoundary(client, metrics.SampleClientEnd)
	if s.recorder.CanCollect() {
		s.recordTransfer(client)
	}
	delete(s.routes, client.State.Key)
}

// Boundary records preserve clients whose whole lifetime fits between two ticks.
func (s *Sampler) clientBoundary(client simulation.ClientObservation, kind string) {
	for _, section := range s.sections {
		if section.kind == metrics.KindClient && selected(section.config.Select, client.ID, client.GroupID) && s.recorder.CanCollect() {
			s.offerSample(section, client.ID, client.GroupID, kind, s.world.Now(), clientValues(client))
		}
	}
}

// recordTransfer freezes completed phases. For example, 2 ms of payload stays
// 2 ms even if the connection spends another minute in TIME_WAIT.
func (s *Sampler) recordTransfer(client simulation.ClientObservation) {
	if client.Config.SourceMode == scenariomodels.SourceSYNOnly {
		return
	}
	transfer := client.State.Transfer
	created, started := int64(client.CreatedAt), int64(client.CreatedAt)
	measurement := metrics.TransferMeasurement{
		TransferID: client.ID, ClientID: client.ID, ClientGroupID: client.GroupID,
		BackendID: s.routes[client.State.Key], Outcome: string(transfer.Status),
		FailureReason: string(transfer.FailureReason), ObservedAtNanoseconds: int64(s.world.Now()),
		ClientCreatedAtNanoseconds: created, TransferStartedAtNanoseconds: &started,
	}
	if transfer.HandshakeCompleted {
		duration := int64(transfer.HandshakeDuration)
		completed := started + duration
		measurement.HandshakeDurationNanoseconds = &duration
		measurement.HandshakeCompletedAtNanoseconds = &completed
	}
	if transfer.Status == tcp.TransferSucceeded {
		duration, payload := int64(transfer.Elapsed), int64(transfer.PayloadDuration)
		completed := started + duration
		measurement.TransferDurationNanoseconds = &duration
		measurement.PayloadDurationNanoseconds = &payload
		measurement.FinalDataACKAtNanoseconds = &completed
	}
	if !client.Active {
		ended := int64(client.EndedAt)
		lifetime := ended - created
		measurement.ClientEndedAtNanoseconds = &ended
		measurement.ConnectionLifetimeNanoseconds = &lifetime
	}
	s.recorder.Offer(metrics.Record{Transfer: &measurement})
}
