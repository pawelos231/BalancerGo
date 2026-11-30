package server

import (
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/model"
)

func TestClearDiscardsPruneWithoutChangingAdmissionState(t *testing.T) {
	e := engine.New(2 * time.Second)
	s := NewServer(e, "backend", "Backend", "10.0.0.1", 80, 0, 1, 100)
	t.Cleanup(s.Shutdown)
	s.SetRateLimits(model.RateLimitsConfig{
		IP: model.RateLimitConfig{PacketsPerSecond: 1, BurstPackets: 1},
	})
	ip := model.IPv4FromOctets(192, 0, 2, 1)
	if !s.admitTCP(ip) || s.admission.prune == 0 {
		t.Fatal("admission did not schedule IP state pruning")
	}
	id := s.admission.prune
	before := s.AdmissionStats()
	source := s.admission.ips[ip]
	e.Clear()
	s.HandleEvent(id, rateLimitPruneEvent)
	if s.admission.prune != 0 || s.AdmissionStats() != before ||
		s.admission.ips[ip] != source || e.Pending() != 0 {
		t.Fatal("discard pruned admission state or changed its counters")
	}
}
