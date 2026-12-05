package presentation

import (
	"testing"

	"load-balancer/internal/experiment/simulation"
	"load-balancer/internal/network/protocols/tcp"
)

// Completed BBR streams retain phase and model estimates, while live metrics
// expose the same bandwidth and propagation RTT values.
func TestBBRv1ModelReporting(t *testing.T) {
	definition := projectionScenario()
	mode, enabled := "bbr", true
	definition.Fixed.TCP.CongestionControl.Mode, definition.Fixed.TCP.SACKEnabled = &mode, &enabled
	definition.Fixed.Workload.Defaults.Bytes = 128 * 1024
	definition.Fixed.Workload.Defaults.PacketGap = 0
	world := projectionWorld(t, definition)
	advanceProjection(t, world, world.EndTime())
	report := BuildResult(world, 0)
	if report.CompletedStreams == 0 {
		t.Fatal("BBRv1 report fixture did not complete")
	}
	for _, client := range report.ClientCongestion {
		model := client.State.BBR
		if client.State.Mode != "bbr" || model == nil || model.Version != "bbr-v1-linux-v4.19" ||
			model.BandwidthBytesPerSecond <= 0 || model.MinRTTNanoseconds <= 0 {
			t.Fatalf("BBRv1 report lost its model: %+v", client)
		}
		if model.ModelTargetBytes == 0 ||
			client.State.SlowStartThresholdBytes != tcp.DefaultCongestionConfig().InitialSlowStartThresholdBytes {
			t.Fatal("BBRv1 report mixed its model target with the dormant configured ssthresh")
		}
	}
	native := tcp.CongestionState{
		Mode: tcp.CongestionBBR,
		BBR:  &tcp.BBRState{BandwidthBytesPerSecond: 1000, ModelTargetBytes: 4096},
	}
	metrics := metricValues(clientMetrics(simulation.ClientObservation{State: tcp.ClientState{Congestion: native}}))
	if metrics["bbrBandwidthBytesPerSecond"] != 1000 || metrics["bbrModelTargetBytes"] != 4096 {
		t.Fatal("live telemetry omitted the BBR bandwidth estimate or model target")
	}
	if _, exists := metrics["slowStartThresholdBytes"]; exists {
		t.Fatal("BBRv1 live metrics displayed a classical ssthresh")
	}
}
