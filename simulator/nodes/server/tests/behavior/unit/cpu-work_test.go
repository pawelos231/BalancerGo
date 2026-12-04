package server_test

import (
	"testing"
	"time"

	"load-balancer/internal/host"
	"load-balancer/nodes/server"
	"load-balancer/internal/test-support/host-test"
)

func collectTestResourceReport(s *server.Server, valid func() bool, collect func(host.Stats)) bool {
	receiver := hosttest.NewReceiver(func() {
		if valid == nil || valid() {
			collect(s.HostStats())
		}
	})
	return s.CollectResourceReport(receiver, 0, host.WorkToken{})
}

type resourceWorkReceiver struct {
	work      host.WorkStore[int]
	handled   []int
	discarded []int
}

func (r *resourceWorkReceiver) HandleWork(token host.WorkToken, _ host.WorkKind) {
	if value, ok := r.work.Take(token); ok {
		r.handled = append(r.handled, value)
	}
}

func (r *resourceWorkReceiver) DiscardWork(token host.WorkToken, _ host.WorkKind) {
	if value, ok := r.work.Take(token); ok {
		r.discarded = append(r.discarded, value)
	}
}

func TestResourceCollectionRejectionAndStopReleaseOnlyOwnedWork(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	h.server.SetHostConfig(host.Config{
		Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 1,
	})
	r := &resourceWorkReceiver{}
	for _, value := range []int{1, 2} {
		if !h.server.CollectResourceReport(r, 7, r.work.Put(value)) {
			t.Fatal("available CPU slots did not admit collection")
		}
	}
	rejected := r.work.Put(3)
	if h.server.CollectResourceReport(r, 7, rejected) {
		t.Fatal("full CPU queue admitted collection")
	}
	if value, ok := r.work.Take(rejected); !ok || value != 3 || len(r.handled) != 0 || len(r.discarded) != 0 {
		t.Fatal("rejection consumed caller data or called a work receiver")
	}
	h.server.Shutdown()
	h.runUntil(30 * time.Microsecond)
	if len(r.handled) != 0 || len(r.discarded) != 2 || r.discarded[0]+r.discarded[1] != 3 {
		t.Fatalf("Stop did not release each admitted report exactly once: handled=%v discarded=%v", r.handled, r.discarded)
	}
}
