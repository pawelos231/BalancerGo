package client

import (
	"testing"
	"time"

	"load-balancer/engine"
)

// Repeated readiness checks keep the same draw; a new send chooses the next gap.
func TestVariableStreamSamplesGapOnlyForNewSegments(t *testing.T) {
	e := engine.New(time.Second)
	draws := 0
	stream := &variableStream{
		finiteStream: newFiniteStream(2048, 0, e.EndTime()),
		engine:       e,
		timing: StreamTiming{SampleGap: func() time.Duration {
			draws++
			return time.Duration(draws) * 10 * time.Millisecond
		}},
	}
	stream.Start(0)
	for range 5 {
		at, ready := stream.NextSendAt()
		if !ready || at != 10*time.Millisecond {
			t.Fatalf("first deadline = %s, ready=%v", at, ready)
		}
	}
	if draws != 1 {
		t.Fatalf("readiness checks consumed %d draws", draws)
	}

	// TCP sent later than the first deadline: the new 20-ms gap starts at 30 ms.
	stream.Sent(1024, 30*time.Millisecond)
	at, ready := stream.NextSendAt()
	if !ready || at != 50*time.Millisecond || draws != 2 {
		t.Fatalf("second deadline = %s, ready=%v, draws=%d", at, ready, draws)
	}
	stream.Sent(1024, 50*time.Millisecond)
	if draws != 2 {
		t.Fatal("a drained source sampled another unused gap")
	}
}

// Five active milliseconds followed by ten silent milliseconds wake the source at 15 ms.
func TestVariableSourceActivityUsesVirtualPeriods(t *testing.T) {
	e := engine.New(time.Second)
	wakes := 0
	stream := &variableStream{
		finiteStream: newFiniteStream(4096, 4*time.Millisecond, e.EndTime()),
		engine:       e,
		timing:       StreamTiming{ActiveTime: 5 * time.Millisecond, IdleTime: 10 * time.Millisecond},
		wake:         func() { wakes++ },
	}
	stream.Start(0)
	if err := e.RunUntil(4 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	stream.Sent(1024, e.Now())

	if err := e.RunUntil(6 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	at, ready := stream.NextSendAt()
	if !ready || at != 15*time.Millisecond || wakes != 0 {
		t.Fatalf("silent source = deadline %s, ready=%v, wakes=%d", at, ready, wakes)
	}
	if err := e.RunUntil(15 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if wakes != 1 {
		t.Fatalf("active period produced %d wakeups", wakes)
	}
	stream.stop()
	if e.Pending() != 0 {
		t.Fatal("stopping the source retained its next phase")
	}
}

// Releasing a phase event never samples or wakes the source, even during silence.
func TestClearDiscardsSourcePhaseWithoutAdvancing(t *testing.T) {
	e := engine.New(time.Second)
	draws, wakes, changes := 0, 0, 0
	stream := &variableStream{
		finiteStream: newFiniteStream(1024, 0, e.EndTime()),
		engine:       e,
		timing: StreamTiming{
			SampleActiveTime: func() time.Duration { draws++; return 5 * time.Millisecond },
			IdleTime:         10 * time.Millisecond,
		},
		wake: func() { wakes++ },
	}
	stream.SetStateObserver(func() { changes++ })
	stream.Start(0)
	if err := e.RunUntil(5 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	before := changes
	e.Clear()
	if stream.phaseEvent != 0 || e.Pending() != 0 {
		t.Fatal("clearing left the source phase timer owned")
	}
	if !stream.idle || stream.stopped || draws != 1 || wakes != 0 || changes != before {
		t.Fatal("discarding the phase event advanced or notified the source")
	}
}
