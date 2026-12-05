package presentation

import (
	"testing"

	"load-balancer/internal/network/protocols/tcp"
)

// Completed clients retain the selected RFC variant; a peer rejecting SACK
// instead names classic recovery and explains why it replaced the request.
func TestRecoveryReportNamesRequestedAndEffectivePolicies(t *testing.T) {
	definition := projectionScenario()
	mode, enabled := "prr", true
	definition.Fixed.TCP.Recovery, definition.Fixed.TCP.SACKEnabled = &mode, &enabled
	world := projectionWorld(t, definition)
	advanceProjection(t, world, world.EndTime())
	report := BuildResult(world, 0)
	if report.TCP.Recovery != "prr" || report.CreatedClients == 0 ||
		len(report.ClientRecovery) != report.CreatedClients {
		t.Fatal("requested recovery or completed clients were omitted from the report")
	}
	for _, client := range report.ClientRecovery {
		state := client.State
		if state.Requested != "prr" || state.Mode != "prr" ||
			state.Variant != "prr-rfc9937" || state.FallbackReason != "" {
			t.Fatalf("reported recovery=%+v", client)
		}
	}
	fallback := recoveryState(tcp.RecoveryState{
		Requested:      tcp.RecoveryPRR,
		Mode:           tcp.RecoveryClassic,
		FallbackReason: "peer did not negotiate SACK",
	})
	if fallback.Mode != "classic" || fallback.Requested != "prr" || fallback.FallbackReason == "" {
		t.Fatal("fallback report concealed the procedure actually selected")
	}
	if recoveryState(tcp.RecoveryState{}) != nil {
		t.Fatal("legacy default added recovery metadata")
	}
}
