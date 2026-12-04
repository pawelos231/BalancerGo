package scenario_test

import (
	"strings"
	"testing"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// A null limit selects 100, while explicit zero and the uint32 maximum retain their exact declared values.
func TestHandshakeLimitDefaultsAndExactNativeRoundTrip(t *testing.T) {
	for _, example := range []struct {
		source string
		want   uint32
	}{
		{`{"handshakeLimit":null}`, 100},
		{`{"handshakeLimit":0}`, 0},
		{`{"handshakeLimit":4294967295}`, 4294967295},
	} {
		input, err := scenario.DecodeDocument(protectionDocument(t, example.source))
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := scenario.EncodeDocument(input)
		if err != nil {
			t.Fatal(err)
		}
		restored, err := scenario.DecodeDocument(encoded)
		if err != nil {
			t.Fatal(err)
		}
		resolved, err := scenario.Normalize(restored)
		if err != nil || resolved.States[0].Backends[0].Protection.HandshakeLimit != example.want {
			t.Fatalf("handshake limit %s lost its default or exact value: %v", example.source, err)
		}
		if example.want != 100 && restored.States["0"].Resources.Backends[0].Protection.HandshakeLimit == nil {
			t.Fatal("an explicit handshake limit became an omitted declaration")
		}
	}
	for _, source := range []string{
		`{"handshakeLimit":-1}`, `{"handshakeLimit":1.5}`, `{"handshakeLimit":4294967296}`,
		`{"handshakeLimit":0,"handshakeLimit":1}`, `{"maxHalfOpen":100}`,
	} {
		if _, err := scenario.DecodeDocument(protectionDocument(t, source)); err == nil {
			t.Fatalf("invalid handshake limit token or alias was accepted: %s", source)
		}
	}
}

// Handshake capacity changes independently from packet rate settings and owns no raw input pointers.
func TestHandshakeLimitTimelineDiffAndDetachedValues(t *testing.T) {
	input, err := scenario.DecodeDocument(protectionDocument(t,
		`{"rateLimits":{"global":{"packetsPerSecond":7,"burstPackets":3}}}`))
	if err != nil {
		t.Fatal(err)
	}
	future := input.States["0"]
	future.Resources.Backends = append([]models.BackendStateConfig(nil), future.Resources.Backends...)
	future.Resources.Backends[0].Protection = &models.ProtectionConfig{
		RateLimits: future.Resources.Backends[0].Protection.RateLimits, HandshakeLimit: pointer(uint32(0)),
	}
	input.States["1"] = future
	plan := compileTimeline(t, input)
	changes := plan.Transitions()
	if len(changes) != 1 || len(changes[0].Backends.Updated) != 1 {
		t.Fatal("handshake-only change did not update its retained backend")
	}
	update := changes[0].Backends.Updated[0]
	protection := update.Config.Protection
	if !update.ProtectionChanged || update.LinksChanged || update.HostChanged || update.NameChanged ||
		update.AvailabilityChanged || update.AdmissionChanged || update.WeightChanged || protection.HandshakeLimit != 0 ||
		!protection.RateLimits.Global.Enabled || protection.RateLimits.Global.PacketsPerSecond != 7 ||
		protection.RateLimits.Global.BurstPackets != 3 {
		t.Fatalf("handshake-only change altered packet limits or unrelated flags: %+v", update)
	}
	*future.Resources.Backends[0].Protection.HandshakeLimit = 55
	changes[0].Backends.Updated[0].Config.Protection.HandshakeLimit = 66
	view := plan.Normalized()
	view.States[1].Backends[0].Protection.HandshakeLimit = 77
	state, err := plan.StateAt(1)
	if err != nil || state.Backends[0].Protection.HandshakeLimit != 0 ||
		plan.Transitions()[0].Backends.Updated[0].Config.Protection.HandshakeLimit != 0 {
		t.Fatalf("raw or inspection mutation changed a compiled handshake limit: %v", err)
	}
	initial, err := plan.StateAt(0)
	if err != nil || initial.Backends[0].Protection.HandshakeLimit != 100 {
		t.Fatal("a later handshake edit changed the earlier default state")
	}
	// Packet rate scopes still require their explicit values when handshake admission is unlimited.
	invalid := `{"handshakeLimit":0,"rateLimits":{"global":{"packetsPerSecond":7}}}`
	decoded, err := scenario.DecodeDocument(protectionDocument(t, invalid))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scenario.Compile(decoded); err == nil || !strings.Contains(err.Error(), ".rateLimits.global.burstPackets") {
		t.Fatalf("unlimited handshakes silently supplied a missing rate-limit field: %v", err)
	}
}
