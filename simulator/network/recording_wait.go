package network

import (
	"math"
	"math/bits"
	"time"
)

// queueWaitCounter integrates only packets waiting in one FIFO. Reads add a
// partial interval to a copy and therefore do not alter modeled events/state.
type queueWaitCounter struct {
	at       time.Duration
	total    uint64
	overflow bool
}

func (counter *queueWaitCounter) account(now time.Duration, queued int) {
	elapsed := now - counter.at
	if !counter.overflow && elapsed > 0 && queued > 0 {
		high, low := bits.Mul64(uint64(elapsed), uint64(queued))
		if high != 0 || math.MaxUint64-counter.total < low {
			counter.overflow = true
		} else {
			counter.total += low
		}
	}
	counter.at = now
}

func (counter queueWaitCounter) snapshot(now time.Duration, queued int) (uint64, bool) {
	counter.account(now, queued)
	return counter.total, counter.overflow
}

func addQueueWait(stats *Stats, total uint64, overflow bool) {
	if overflow || stats.QueueWaitOverflow || math.MaxUint64-stats.QueueWaitNanoseconds < total {
		stats.QueueWaitOverflow = true
		return
	}
	stats.QueueWaitNanoseconds += total
}
