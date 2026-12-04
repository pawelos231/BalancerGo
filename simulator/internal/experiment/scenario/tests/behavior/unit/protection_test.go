package scenario_test

import (
	"encoding/json"
	"strings"
	"testing"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// protectionDocument inserts native protection JSON into a complete valid backend declaration.
func protectionDocument(t *testing.T, protection string) []byte {
	t.Helper()
	encoded, err := scenario.EncodeDocument(exampleScenario())
	if err != nil {
		t.Fatal(err)
	}
	return []byte(strings.Replace(string(encoded), `"id":"backend"`, `"id":"backend","protection":`+protection, 1))
}

// Omitted and nullable blocks retain the default handshake cap with disabled packet rate limits.
func TestBackendProtectionDefaultsAndNativeNullScopes(t *testing.T) {
	want := models.NormalizedProtectionConfig{HandshakeLimit: 100, SYNCookies: "off"}
	resolved, err := scenario.Normalize(exampleScenario())
	if err != nil || resolved.States[0].Backends[0].Protection != want {
		t.Fatalf("omitted protection changed handshake or packet rate defaults: %v", err)
	}
	for _, source := range []string{
		`null`, `{}`, `{"rateLimits":null}`, `{"rateLimits":{}}`, `{"rateLimits":{"ip":null,"global":null}}`,
	} {
		input, err := scenario.DecodeDocument(protectionDocument(t, source))
		if err != nil {
			t.Fatal(err)
		}
		resolved, err := scenario.Normalize(input)
		if err != nil || resolved.States[0].Backends[0].Protection != want {
			t.Fatalf("nullable native protection %s changed defaults: %v", source, err)
		}
		encoded, err := scenario.EncodeNormalizedDocument(resolved)
		if err != nil {
			t.Fatal(err)
		}
		state := documentObject(t, encoded)["states"].([]any)[0].(map[string]any)
		backend := state["backends"].([]any)[0].(map[string]any)
		protection := backend["protection"].(map[string]any)
		scopes := protection["rateLimits"].(map[string]any)
		if len(protection) != 3 || protection["synCookies"] != "off" || protection["handshakeLimit"] != json.Number("100") ||
			len(scopes) != 2 || scopes["ip"] != nil || scopes["global"] != nil {
			t.Fatalf("normalized disabled scopes were not native nulls: %+v", protection)
		}
	}
}

// Both required uint32 boundaries remain numeric and exact, with independently disabled scopes.
func TestBackendProtectionEnabledScopesRoundTrip(t *testing.T) {
	input, err := scenario.DecodeDocument(protectionDocument(t,
		`{"rateLimits":{"ip":{"packetsPerSecond":4294967295,"burstPackets":1},`+
			`"global":{"packetsPerSecond":1,"burstPackets":4294967295}}}`))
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
	if err != nil {
		t.Fatal(err)
	}
	protection := resolved.States[0].Backends[0].Protection
	if protection.RateLimits.IP != (models.NormalizedRateLimitConfig{Enabled: true, PacketsPerSecond: 4294967295, BurstPackets: 1}) ||
		protection.RateLimits.Global != (models.NormalizedRateLimitConfig{Enabled: true, PacketsPerSecond: 1, BurstPackets: 4294967295}) {
		t.Fatalf("enabled uint32 scopes changed during round trip: %+v", protection)
	}
	protection.RateLimits.Global = models.NormalizedRateLimitConfig{}
	encoded, err = json.Marshal(protection)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"rateLimits":{"ip":{"packetsPerSecond":4294967295,"burstPackets":1},"global":null},` +
		`"handshakeLimit":100,"synCookies":"off"}`
	if string(encoded) != want {
		t.Fatalf("comparable config exposed an enabled flag or changed native null/number shapes: %s", encoded)
	}
}

// Enabled scopes never infer missing fields, and strict native decoding rejects aliases and invalid integer tokens.
func TestBackendProtectionRejectsIncompleteAndInvalidScopes(t *testing.T) {
	for _, example := range []struct {
		source string
		field  string
	}{
		{`{"rateLimits":{"ip":{}}}`, "ip.packetsPerSecond"},
		{`{"rateLimits":{"ip":{"packetsPerSecond":1}}}`, "ip.burstPackets"},
		{`{"rateLimits":{"ip":{"packetsPerSecond":null,"burstPackets":1}}}`, "ip.packetsPerSecond"},
		{`{"rateLimits":{"ip":{"packetsPerSecond":0,"burstPackets":1}}}`, "ip.packetsPerSecond"},
		{`{"rateLimits":{"ip":{"packetsPerSecond":1,"burstPackets":0}}}`, "ip.burstPackets"},
		{`{"rateLimits":{"ip":{"packetsPerSecond":-1,"burstPackets":1}}}`, "ip.packetsPerSecond"},
		{`{"rateLimits":{"ip":{"packetsPerSecond":1.5,"burstPackets":1}}}`, "ip.packetsPerSecond"},
		{`{"rateLimits":{"ip":{"packetsPerSecond":4294967296,"burstPackets":1}}}`, "ip.packetsPerSecond"},
		{`{"rateLimits":{"global":{"packetsPerSecond":1,"burstPackets":4294967296}}}`, "global.burstPackets"},
		{`{"rateLimits":{"global":{"packetsPerSecond":0,"burstPackets":1}}}`, "global.packetsPerSecond"},
		{`{"rateLimits":{"ip":{"packetsPerSecond":1,"burst":1}}}`, "ip.burst"},
		{`{"rateLimits":{"perIP":null}}`, "perIP"},
		{`{"rateLimits":{"ip":{"packetsPerSecond":1,"packetsPerSecond":2,"burstPackets":1}}}`, "ip.packetsPerSecond"},
	} {
		input, err := scenario.DecodeDocument(protectionDocument(t, example.source))
		if err == nil {
			_, err = scenario.Compile(input)
		}
		if err == nil || !strings.Contains(err.Error(), ".protection.rateLimits."+example.field) {
			t.Fatalf("invalid scope lost its native field path %s: %v", example.field, err)
		}
	}
	for _, source := range []string{`{"enabled":false}`, `{"handshake":{}}`} {
		if _, err := scenario.DecodeDocument(protectionDocument(t, source)); err == nil {
			t.Fatalf("unsupported protection shape was accepted: %s", source)
		}
	}
}

// Effective protection changes produce their own update flag and detach every raw and returned value.
func TestBackendProtectionTimelineChangesAndDetachedValues(t *testing.T) {
	input := exampleScenario()
	active := input.States["0"]
	active.Resources.Backends = append([]models.BackendStateConfig(nil), active.Resources.Backends...)
	active.Resources.Backends[0].Protection = &models.ProtectionConfig{RateLimits: &models.RateLimitsConfig{
		IP: &models.RateLimitConfig{PacketsPerSecond: pointer(uint32(100)), BurstPackets: pointer(uint32(2))},
	}}
	input.States["1"] = active
	disabled := input.States["0"]
	disabled.Resources.Backends = append([]models.BackendStateConfig(nil), disabled.Resources.Backends...)
	disabled.Resources.Backends[0].Protection = &models.ProtectionConfig{RateLimits: &models.RateLimitsConfig{}}
	input.States["2"] = disabled
	input.States["3"] = input.States["0"] // Omission and an empty block are the same effective configuration.
	plan := compileTimeline(t, input)
	changes := plan.Transitions()
	if len(changes) != 2 {
		t.Fatalf("effective enable/disable should create two transitions, got %d", len(changes))
	}
	for _, transition := range changes {
		if len(transition.Backends.Updated) != 1 {
			t.Fatal("protection edit did not update its retained backend")
		}
		update := transition.Backends.Updated[0]
		if !update.ProtectionChanged || update.LinksChanged || update.HostChanged || update.NameChanged ||
			update.AvailabilityChanged || update.AdmissionChanged || update.WeightChanged {
			t.Fatalf("protection edit changed unrelated resource flags: %+v", update)
		}
	}
	*active.Resources.Backends[0].Protection.RateLimits.IP.PacketsPerSecond = 999
	changes[0].Backends.Updated[0].Config.Protection.RateLimits.IP.PacketsPerSecond = 888
	view := plan.Normalized()
	view.States[1].Backends[0].Protection.RateLimits.IP.BurstPackets = 777
	state, err := plan.StateAt(1)
	if err != nil || state.Backends[0].Protection.RateLimits.IP.PacketsPerSecond != 100 ||
		state.Backends[0].Protection.RateLimits.IP.BurstPackets != 2 ||
		plan.Transitions()[0].Backends.Updated[0].Config.Protection.RateLimits.IP.PacketsPerSecond != 100 {
		t.Fatalf("raw input or inspection mutations reached compiled protection values: %v", err)
	}
}
