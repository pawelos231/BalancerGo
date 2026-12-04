package balancer

import (
	"testing"
	"time"

	"load-balancer/internal/host"
	measurements "load-balancer/internal/control-plane/measurements"
)

// Receipt is a CPU boundary; missing data, delivered zero load and aged data stay distinct.
func TestResourceReportCacheUsesDetachedDeliveredValues(t *testing.T) {
	lb, backends := routingBackends(t, 0)
	backend := backends[0]
	lb.SetHostConfig(host.Config{Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 8})
	initial, ok := lb.ResourceReport(backend)
	if !ok || initial.HasReport {
		t.Fatal("new backend invented a delivered resource measurement")
	}
	runBalancerCPU(t, lb, time.Millisecond)
	report := measurements.Report{Sequence: 1, WindowStart: 0, MeasuredAt: time.Millisecond}
	callbacks := 0
	lb.SetResourceReportObserver(func(id string, value measurements.Observation) {
		current, known := lb.ResourceReport(backend)
		if id != backend.ID || !known || current != value {
			t.Fatal("observer ran before the delivered cache was consistent")
		}
		callbacks++
	})
	lb.HandleResourceReport(backend, report)
	runBalancerCPU(t, lb, time.Millisecond+9*time.Microsecond)
	if value, _ := lb.ResourceReport(backend); value.HasReport {
		t.Fatal("resource data became visible before LB processing completed")
	}
	runBalancerCPU(t, lb, time.Millisecond+10*time.Microsecond)
	want := measurements.Observation{Report: report, DeliveredAt: time.Millisecond + 10*time.Microsecond, HasReport: true}
	value, _ := lb.ResourceReport(backend)
	if value != want || callbacks != 1 {
		t.Fatalf("delivered resource data = %+v, want %+v", value, want)
	}
	value.Report.ReceiveBytes = 99
	lb.VisitBackends(func(view BackendView) { view.ResourceReport.Report.ReceiveBytes = 88 })
	runBalancerCPU(t, lb, 2*time.Millisecond)
	if again, _ := lb.ResourceReport(backend); again != want {
		t.Fatal("editing a view or aging the measurement changed the frozen resource data")
	}

	// Duplicates and older measurements still consume CPU, without replacing fresh data.
	newer := measurements.Report{Sequence: 2, WindowStart: time.Millisecond, MeasuredAt: 2 * time.Millisecond}
	lb.HandleResourceReport(backend, newer)
	lb.HandleResourceReport(backend, report)
	lb.HandleResourceReport(backend, measurements.Report{
		Sequence: 3, WindowStart: time.Millisecond, MeasuredAt: 1500 * time.Microsecond,
	})
	runBalancerCPU(t, lb, 2*time.Millisecond+30*time.Microsecond)
	value, _ = lb.ResourceReport(backend)
	if value.Report != newer || value.DeliveredAt != 2*time.Millisecond+10*time.Microsecond ||
		callbacks != 2 || lb.HostStats().ProcessedPackets != 4 {
		t.Fatal("reordered reports replaced fresh data or escaped physical processing")
	}
}

// An observer may remove its resource during receipt; old queued work cannot revive it.
func TestResourceReportObserverAndQueuedDeliveryRespectLifetime(t *testing.T) {
	for _, shutdown := range []bool{false, true} {
		name := "retire"
		if shutdown {
			name = "shutdown"
		}
		t.Run(name, func(t *testing.T) {
			lb, backends := routingBackends(t, 0)
			backend := backends[0]
			lb.SetHostConfig(host.Config{Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 2})
			runBalancerCPU(t, lb, time.Millisecond)
			calls := 0
			lb.SetResourceReportObserver(func(id string, value measurements.Observation) {
				calls++
				if id != backend.ID || !value.HasReport {
					t.Fatal("observer lost the resource identity or committed delivery")
				}
				if shutdown {
					lb.Shutdown()
				} else {
					lb.RetireServer(backend)
				}
			})
			report := measurements.Report{Sequence: 1, MeasuredAt: time.Millisecond}
			lb.HandleResourceReport(backend, report)
			lb.HandleResourceReport(backend, report)
			runBalancerCPU(t, lb, time.Millisecond+30*time.Microsecond)
			if _, ok := lb.ResourceReport(backend); ok || calls != 1 {
				t.Fatal("removed resource data stayed accessible or a queued copy invoked its observer")
			}
		})
	}
}
