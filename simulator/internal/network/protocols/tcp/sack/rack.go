package sack

import (
	"slices"
	"time"

	packetmodel "load-balancer/internal/network/packet"
)

// RACK implements the lost-retransmission rule used by the ns-3 reference.
// If a fresh SACK covers data sent strictly later than an outstanding retry,
// that retry can be lost too. This profile uses a zero reordering window.
// RFC 8985 also describes time-based detection of original losses and TLP.
// Here the existing RFC 6675 rules still decide when to enter fast recovery.
type RACK struct {
	pending []timedRange // Disjoint, sorted by sequence, latest copy only.
}

type copyState uint8

const (
	original copyState = iota
	retry
	lostRetry
	replacement // A retry after RACK declared the previous copy lost.
)

type timedRange struct {
	packetmodel.SACKBlock
	sentAt time.Duration
	state  copyState
}

// SentData only needs timestamps from the first retry onwards. Everything
// sent before it is too old to supply evidence against any current retry.
func (r *RACK) SentData(start, end uint64, at time.Duration) {
	if len(r.pending) != 0 {
		r.pending = append(r.pending, timedRange{packetmodel.SACKBlock{Start: start, End: end}, at, original})
	}
}

// SentRetry replaces precisely the bytes emitted, even if pacing or a byte
// budget allowed only part of the selected hole to be sent.
func (r *RACK) SentRetry(block packetmodel.SACKBlock, at time.Duration) {
	if n := len(r.pending); n == 0 || block.Start >= r.pending[n-1].End {
		r.pending = append(r.pending, timedRange{block, at, retry})
		return
	}
	index, _, lost := r.remove(block.Start, block.End)
	state := retry
	if lost {
		state = replacement
	}
	r.pending = slices.Insert(r.pending, index, timedRange{block, at, state})
}

// remove cuts [start,end) out of the history and returns the insertion point
// for a replacement. A partial report can leave both a prefix and a suffix.
func (r *RACK) remove(start, end uint64) (index int, latest time.Duration, lost bool) {
	for index < len(r.pending) && r.pending[index].End <= start {
		index++
	}
	last := index
	for last < len(r.pending) && r.pending[last].Start < end {
		span := r.pending[last]
		latest = max(latest, span.sentAt)
		lost = lost || span.state == lostRetry || span.state == replacement
		last++
	}
	if index == last {
		return
	}
	left, right := r.pending[index], r.pending[last-1]
	if left.Start < start {
		r.pending[index].End = start
		index++
	}
	if right.End > end {
		right.Start = end
		if index == last {
			r.pending = slices.Insert(r.pending, index, right)
			return
		}
		last--
		r.pending[last] = right
	}
	r.pending = slices.Delete(r.pending, index, last)
	return
}

// Observe runs after the scoreboard accepted the ACK. Cumulative progress
// retires timestamps without providing SACK evidence. Previously reported
// bytes have already left pending, so a repeated SACK cannot trigger a retry.
func (r *RACK) Observe(ack uint64, board *Scoreboard, newSACK bool) {
	if len(r.pending) == 0 {
		return
	}
	r.remove(0, ack)
	if !newSACK {
		return
	}
	var latest time.Duration
	for _, block := range board.ranges {
		_, sentAt, _ := r.remove(block.Start, block.End)
		latest = max(latest, sentAt)
	}
	highest := board.HighestReportedEnd()
	for i := range r.pending {
		span := &r.pending[i]
		if span.Start >= highest {
			break
		}
		if (span.state == retry || span.state == replacement) && span.sentAt < latest {
			span.state = lostRetry
		}
	}
}

// NextLost does not consume a range. A send budget may shrink it, or a later
// ACK may retire it before a paced sender can transmit.
func (r *RACK) NextLost() (packetmodel.SACKBlock, bool) {
	for _, span := range r.pending {
		if span.state == lostRetry {
			return span.SACKBlock, true
		}
	}
	return packetmodel.SACKBlock{}, false
}

// LostBytes releases only the missing retry copies from post-timeout flight.
func (r *RACK) LostBytes() (total uint64) {
	for _, span := range r.pending {
		if span.state == lostRetry {
			total += span.End - span.Start
		}
	}
	return
}

// Pipe starts with the RFC 6675 estimate for original transmissions. A single
// high-water mark cannot distinguish a lost retry from other copies in flight.
func (r *RACK) Pipe(board *Scoreboard, ack, sentEnd, mss uint64) uint64 {
	pipe := board.Pipe(ack, sentEnd, ack, mss)
	for _, span := range r.pending {
		size := span.End - span.Start
		if span.state == retry || span.state == replacement {
			pipe += size
		}
		// If even a speculative retry was lost, its older original no longer
		// counts either. IsLost may already have excluded it above.
		if (span.state == lostRetry || span.state == replacement) && !board.IsLost(span.Start, mss) {
			pipe -= size
		}
	}
	return pipe
}

func (r *RACK) Reset() {
	r.pending = r.pending[:0]
}
