package engine_test

import (
	"strconv"
	"testing"
	"time"

	"load-balancer/engine"
)

type reuseReceiver struct {
	handled uint64
}

func (receiver *reuseReceiver) HandleEvent(engine.EventID, engine.EventKind) {
	receiver.handled++
}

func (*reuseReceiver) DiscardEvent(engine.EventID, engine.EventKind) {}

// Keep a fixed number of future events and reuse one existing receiver.
// Warm the queue before measuring so -benchmem reports steady event costs.
func BenchmarkReceiverEventReuse(b *testing.B) {
	for _, window := range []int{1, 128} {
		b.Run(strconv.Itoa(window), func(b *testing.B) {
			e := engine.New(time.Duration(b.N+window+2) * time.Nanosecond)
			receiver := &reuseReceiver{}
			for i := 1; i <= window; i++ {
				e.ScheduleAt(time.Duration(i)*time.Nanosecond, receiver, 1)
			}
			if err := e.RunUntil(time.Nanosecond); err != nil {
				b.Fatal(err)
			}
			e.ScheduleAfter(time.Duration(window)*time.Nanosecond, receiver, 1)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := e.RunUntil(e.Now() + time.Nanosecond); err != nil {
					b.Fatal(err)
				}
				e.ScheduleAfter(time.Duration(window)*time.Nanosecond, receiver, 1)
			}
			b.StopTimer()
			if receiver.handled != uint64(b.N+1) || e.Pending() != window {
				b.Fatal("the fixed event window did not remain full")
			}
		})
	}
}
