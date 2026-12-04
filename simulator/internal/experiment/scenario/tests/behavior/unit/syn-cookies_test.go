package scenario_test

import (
	"strings"
	"testing"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/network/protocols/tcp"
)

// Cookie mode is an exact selector with an off default and no implicit enabled spelling.
func TestSYNCookieModeDefaultsAndStrictNativeConfiguration(t *testing.T) {
	for _, example := range []struct {
		source string
		mode   tcp.SYNCookieMode
	}{
		{`null`, tcp.SYNCookiesOff},
		{`{}`, tcp.SYNCookiesOff},
		{`{"synCookies":null}`, tcp.SYNCookiesOff},
		{`{"synCookies":"off"}`, tcp.SYNCookiesOff},
		{`{"synCookies":"on-overflow"}`, tcp.SYNCookiesOnOverflow},
	} {
		definition, err := scenario.DecodeDocument(protectionDocument(t, example.source))
		if err != nil {
			t.Fatal(err)
		}
		plan := compileTimeline(t, definition)
		if plan.Normalized().States[0].Backends[0].Protection.SYNCookies != example.mode {
			t.Fatalf("cookie selector lost its default or explicit mode: %s", example.source)
		}
	}
	for _, source := range []string{`{"synCookies":true}`, `{"cookies":"on-overflow"}`} {
		if _, err := scenario.DecodeDocument(protectionDocument(t, source)); err == nil {
			t.Fatalf("invalid cookie type or alias was accepted: %s", source)
		}
	}
	for _, mode := range []string{"", "on", "always", "ON-OVERFLOW"} {
		definition, err := scenario.DecodeDocument(protectionDocument(t, `{"synCookies":"`+mode+`"}`))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := scenario.Compile(definition); err == nil || !strings.Contains(err.Error(), ".synCookies") {
			t.Fatalf("invalid cookie selector lost its field error: %s, %v", mode, err)
		}
	}
}

// A cookie-only edit owns no input pointer and preserves its other protection settings.
func TestSYNCookieTimelineDiffAndDetachedValues(t *testing.T) {
	definition, err := scenario.DecodeDocument(protectionDocument(t,
		`{"handshakeLimit":7,"rateLimits":{"global":{"packetsPerSecond":12,"burstPackets":3}}}`))
	if err != nil {
		t.Fatal(err)
	}
	future := definition.States["0"]
	future.Resources.Backends = append([]models.BackendStateConfig(nil), future.Resources.Backends...)
	mode := tcp.SYNCookiesOnOverflow
	protection := *future.Resources.Backends[0].Protection
	protection.SYNCookies = &mode
	future.Resources.Backends[0].Protection = &protection
	definition.States["1"] = future
	plan := compileTimeline(t, definition)
	update := plan.Transitions()[0].Backends.Updated[0]
	if !update.ProtectionChanged || update.HostChanged || update.WeightChanged || update.LinksChanged ||
		update.Config.Protection.HandshakeLimit != 7 || update.Config.Protection.RateLimits.Global.BurstPackets != 3 {
		t.Fatal("cookie-only change altered another protection or unrelated resource")
	}
	mode = tcp.SYNCookiesOff
	view := plan.Normalized()
	view.States[1].Backends[0].Protection.SYNCookies = tcp.SYNCookiesOff
	state, err := plan.StateAt(1)
	if err != nil || state.Backends[0].Protection.SYNCookies != tcp.SYNCookiesOnOverflow {
		t.Fatal("raw or normalized caller mutation changed the compiled cookie mode")
	}
}
