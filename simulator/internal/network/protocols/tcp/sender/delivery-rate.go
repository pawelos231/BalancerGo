package sender

import (
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
	"load-balancer/internal/network/protocols/tcp/sack"
)

// Delivery metadata is allocated only for BBR. Packet and ordinary pendingSegment
// stay unchanged; classic senders allocate neither this state nor its records.
type deliveryRecord struct {
	start, end, deliveredAtSend, covered uint64
	sentAt, firstSentAt, deliveredAt     time.Duration
	applicationLimited, retransmitted    bool
}

type bbrSenderState struct {
	// Sampling history is independent of the resettable loss scoreboard.
	records                      []deliveryRecord
	deliveredRanges              sack.Scoreboard
	observer                     congestioncontrol.DeliveryRateObserver
	firstPending                 int
	totalDelivered, limitedUntil uint64
	firstSentAt, deliveredAt     time.Duration

	// Queued retry identity remains fixed while its pacing deadline moves.
	retryEvent        engine.EventID
	retryAt           time.Duration
	retryEnd          uint64
	retryKind         uint8
	restartRetryTimer bool
}

func (c *Sender) observeDeliveryConstraints(state congestioncontrol.SenderState) {
	if c.bbr == nil {
		return
	}
	window := c.congestion.sendState().WindowBytes
	flight := state.FlightBytes - c.sack.board.ReceivedBytes()
	if c.sack.active {
		flight = c.sack.pipeBytes
	} else if c.sack.negotiated && c.timeoutRecovery.active {
		flight = c.timeoutFlightBytes()
	}
	spare := flight < window
	limited := !state.HasData || state.ReadyAt > state.At || state.ReceiveWindowBytes < window
	if spare && limited {
		c.bbr.limitedUntil = max(c.bbr.totalDelivered+flight, 1)
	}
}

func (c *Sender) recordDeliverySend(start uint64, bytes int, retransmission bool) {
	sampler := c.bbr
	if sampler == nil {
		return
	}
	now := c.engine.Now()
	// This hook runs before the first new segment enters the ordinary send buffer.
	if !retransmission && c.bytesInFlight() == 0 {
		sampler.firstSentAt, sampler.deliveredAt = now, now
	}
	end := start + uint64(bytes)
	record := deliveryRecord{
		start: start, end: end, deliveredAtSend: sampler.totalDelivered,
		sentAt: now, firstSentAt: sampler.firstSentAt, deliveredAt: sampler.deliveredAt,
		applicationLimited: sampler.limitedUntil != 0, retransmitted: retransmission,
	}
	if !retransmission {
		sampler.records = append(sampler.records, record)
		return
	}
	for index := sampler.firstPending; index < len(sampler.records); index++ {
		old := &sampler.records[index]
		if old.start >= end {
			break
		}
		if old.end > start {
			// A partial retry makes RTT ambiguous for the original record. Keep
			// its coverage, while rate snapshots describe this newer transmission.
			record.start, record.end, record.covered = old.start, old.end, old.covered
			*old = record
		}
	}
}

// observeDelivery counts each byte once, even when SACK is later covered by ACK.
// The freshest newly delivered record bounds ACK compression by its send interval.
func (c *Sender) observeDelivery(ack uint64, blocks ...packetmodel.SACKBlock) {
	sampler := c.bbr
	if sampler == nil {
		return
	}
	sampler.deliveredRanges.Update(ack, c.nextSendSeq, blocks)
	now := c.engine.Now()
	var selected deliveryRecord
	var newly uint64
	var rtt time.Duration
	haveSample := false
	coveredEnd := max(ack, sampler.deliveredRanges.HighestReportedEnd())
	for index := sampler.firstPending; index < len(sampler.records); index++ {
		record := &sampler.records[index]
		// Later records cannot gain coverage from this ACK or any retained SACK.
		if record.start >= coveredEnd {
			break
		}
		length := record.end - record.start
		if record.covered == length {
			continue
		}
		cumulative := min(max(ack, record.start), record.end) - record.start
		covered := cumulative + sampler.deliveredRanges.CoveredBytes(max(ack, record.start), record.end)
		if covered <= record.covered {
			continue
		}
		newly += covered - record.covered
		record.covered = covered
		if !haveSample || record.deliveredAtSend > selected.deliveredAtSend ||
			record.deliveredAtSend == selected.deliveredAtSend && record.sentAt > selected.sentAt {
			selected, haveSample = *record, true
		}
		if !record.retransmitted && now > record.sentAt && (rtt == 0 || now-record.sentAt < rtt) {
			rtt = now - record.sentAt
		}
	}
	if newly == 0 {
		sampler.acknowledgeRecords(ack)
		return
	}
	sampler.totalDelivered += newly
	if sampler.limitedUntil != 0 && sampler.totalDelivered > sampler.limitedUntil {
		sampler.limitedUntil = 0
	}
	sampler.deliveredAt = now
	interval := max(now-selected.deliveredAt, selected.sentAt-selected.firstSentAt)
	sampler.firstSentAt = selected.sentAt
	flight := c.nextSendSeq - ack - c.sack.board.ReceivedBytes()
	if c.sack.active {
		flight = c.sack.pipeBytes
	} else if c.sack.negotiated && c.timeoutRecovery.active {
		flight = c.timeoutFlightAt(ack)
	} else if c.sack.negotiated {
		flight = c.sack.board.Pipe(ack, c.nextSendSeq, max(ack, c.sack.retransmittedEnd), uint64(c.mssBytes))
	}
	sampler.observer.OnRateSample(congestioncontrol.RateSample{
		At: now, Interval: interval, RTT: rtt,
		NewlyDelivered: newly, Delivered: sampler.totalDelivered - selected.deliveredAtSend,
		PriorDelivered: selected.deliveredAtSend, TotalDelivered: sampler.totalDelivered,
		FlightBytes: flight, PriorFlightBytes: flight + newly,
		ApplicationLimited: selected.applicationLimited,
	})
	sampler.acknowledgeRecords(ack)
}

func (sampler *bbrSenderState) acknowledgeRecords(ack uint64) {
	for sampler.firstPending < len(sampler.records) && sampler.records[sampler.firstPending].end <= ack {
		sampler.firstPending++
	}
	remaining := len(sampler.records) - sampler.firstPending
	if remaining == 0 {
		sampler.records = sampler.records[:0]
		sampler.firstPending = 0
	} else if sampler.firstPending >= remaining {
		copy(sampler.records, sampler.records[sampler.firstPending:])
		sampler.records = sampler.records[:remaining]
		sampler.firstPending = 0
	}
}
