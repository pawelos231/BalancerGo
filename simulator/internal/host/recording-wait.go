package host

import (
	"math"
	"math/bits"
	"time"
)

// Each packet contributes only while queued, including unfinished/abandoned
// waits. A copied Stats can add a partial interval without mutating the host.
func addPacketQueueWait(stats *Stats, elapsed time.Duration, queued int) {
	if stats.PacketQueueWaitOverflow || elapsed <= 0 || queued == 0 {
		return
	}
	high, low := bits.Mul64(uint64(elapsed), uint64(queued))
	if high != 0 || math.MaxUint64-stats.PacketQueueWaitNanoseconds < low {
		stats.PacketQueueWaitOverflow = true
		return
	}
	stats.PacketQueueWaitNanoseconds += low
}
