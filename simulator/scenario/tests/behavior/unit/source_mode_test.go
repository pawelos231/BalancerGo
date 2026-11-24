package scenario_test

import (
	"strings"
	"testing"
	"time"

	"load-balancer/scenario"
)

// Omitted/null sources stay TCP, while exact selectors propagate to resolved client settings.
func TestClientSourceModesDefaultAndStrictJSON(t *testing.T) {
	input := exampleScenario()
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "sourceMode") {
		t.Fatal("an omitted source mode gained a synthetic raw declaration")
	}
	for _, example := range []struct {
		declaration string
		mode        scenario.ClientSourceMode
	}{
		{"", scenario.SourceTCP}, {`,"sourceMode":null`, scenario.SourceTCP},
		{`,"sourceMode":"tcp"`, scenario.SourceTCP}, {`,"sourceMode":"syn-only"`, scenario.SourceSYNOnly},
	} {
		source := strings.Replace(string(encoded), `"id":"clients"`, `"id":"clients"`+example.declaration, 1)
		decoded, err := scenario.DecodeDocument([]byte(source))
		if err != nil {
			t.Fatal(err)
		}
		resolved, err := scenario.Normalize(decoded)
		if err != nil {
			t.Fatal(err)
		}
		group := resolved.States[0].ClientGroups[0]
		client, err := group.Client(0)
		if err != nil || group.SourceMode != example.mode || client.SourceMode != example.mode {
			t.Fatalf("source selector did not reach resolved group/client: %s, %s, %v", group.SourceMode, client.SourceMode, err)
		}
	}
	for _, declaration := range []string{
		`,"mode":"syn-only"`, `,"sourceMode":1`, `,"sourceMode":"tcp","sourceMode":"syn-only"`,
	} {
		source := strings.Replace(string(encoded), `"id":"clients"`, `"id":"clients"`+declaration, 1)
		if _, err := scenario.DecodeDocument([]byte(source)); err == nil {
			t.Fatalf("invalid native source declaration was accepted: %s", declaration)
		}
	}
	for _, mode := range []scenario.ClientSourceMode{"", "synOnly", "udp", "SYN-only"} {
		editInitialState(&input, func(state *scenario.StateConfig) { state.Workload.ClientGroups[0].SourceMode = &mode })
		if _, err := scenario.Compile(input); err == nil || !strings.Contains(err.Error(), ".sourceMode") {
			t.Fatalf("invalid source mode %q lost its field error: %v", mode, err)
		}
	}
}

// Every nonnil workload patch is invalid for a SYN-only group, even when it declares zero or an empty object.
func TestSYNOnlyRejectsExplicitGroupAndOverrideStreams(t *testing.T) {
	for _, example := range []struct {
		field string
		patch scenario.StreamPatch
	}{
		{"packets", scenario.StreamPatch{Packets: pointer(0)}},
		{"bytes", scenario.StreamPatch{Bytes: pointer(0)}},
		{"packetGapNanoseconds", scenario.StreamPatch{PacketGap: pointer(time.Duration(0))}},
		{"bytesProfile", scenario.StreamPatch{BytesProfile: pointer("")}},
		{"packetGapProfile", scenario.StreamPatch{PacketGapProfile: pointer("")}},
		{"holdOpenNanoseconds", scenario.StreamPatch{HoldOpen: pointer(time.Duration(0))}},
		{"holdOpenProfile", scenario.StreamPatch{HoldOpenProfile: pointer("")}},
		{"disconnectAfterNanoseconds", scenario.StreamPatch{DisconnectAfter: pointer(time.Duration(0))}},
		{"disconnectAfterProfile", scenario.StreamPatch{DisconnectAfterProfile: pointer("")}},
		{"activity", scenario.StreamPatch{Activity: &scenario.SourceActivityConfig{}}},
	} {
		for _, override := range []bool{false, true} {
			input := exampleScenario()
			path := `states["0"].workload.clientGroups[0]`
			editInitialState(&input, func(state *scenario.StateConfig) {
				group := &state.Workload.ClientGroups[0]
				group.SourceMode = pointer(scenario.SourceSYNOnly)
				if override {
					group.Overrides = []scenario.ClientOverride{{Index: 0, Stream: example.patch}}
					path += ".overrides[0]"
				} else {
					group.Stream = example.patch
				}
			})
			_, err := scenario.Compile(input)
			if err == nil || !strings.Contains(err.Error(), path+".stream."+example.field) ||
				!strings.Contains(err.Error(), "syn-only") {
				t.Fatalf("explicit SYN-only workload lost its restriction or field path: %v", err)
			}
		}
	}
}

// Inherited workload profiles are irrelevant, while arrival sampling and individual links remain active.
func TestSYNOnlyIgnoresInheritedWorkloadAndRetainsArrivalAndNetworkSettings(t *testing.T) {
	input := workloadProfileInput()
	input.Fixed.Workload.Defaults = scenario.StreamConfig{
		BytesProfile: "size", PacketGapProfile: "unused-gap", HoldOpenProfile: "unused-hold",
		DisconnectAfterProfile: "unused-disconnect",
		Activity:               scenario.SourceActivityConfig{ActiveTimeProfile: "unused-active", IdleTimeProfile: "unused-idle"},
	}
	editInitialState(&input, func(state *scenario.StateConfig) {
		group := &state.Workload.ClientGroups[0]
		group.SourceMode = pointer(scenario.SourceSYNOnly)
		group.ClientGapProfile = pointer("time")
		group.Overrides = []scenario.ClientOverride{{Index: 0, Network: scenario.EndpointNetworkConfig{
			ToLoadBalancer: scenario.LinkPatch{QueueCapacity: pointer(0)},
		}}}
	})
	plan := compileTimeline(t, input)
	if plan.RandomSampler("time") == nil || plan.RandomSampler("size") != nil {
		t.Fatal("SYN-only groups skipped their arrival sampler or prepared an inherited workload sampler")
	}
	state, err := plan.StateAt(0)
	if err != nil {
		t.Fatal(err)
	}
	group := state.ClientGroups[0]
	client, err := group.Client(0)
	if err != nil || group.Stream != (scenario.StreamConfig{}) || client.Stream != (scenario.StreamConfig{}) ||
		client.SourceMode != scenario.SourceSYNOnly || client.Network.ToLoadBalancer.QueueCapacity != 0 {
		t.Fatalf("SYN-only settings retained workload or lost their override: %+v, %v", client, err)
	}
	editInitialState(&input, func(state *scenario.StateConfig) {
		state.Workload.ClientGroups[0].ClientGapProfile = pointer("missing-arrivals")
	})
	if _, err := scenario.Compile(input); err == nil || !strings.Contains(err.Error(), ".clientGapProfile") {
		t.Fatalf("SYN-only arrival profile was not validated: %v", err)
	}
	editInitialState(&input, func(state *scenario.StateConfig) {
		state.Workload.ClientGroups[0].ClientGapProfile = nil
		state.Workload.ClientGroups[0].Count = 0
		state.Workload.ClientGroups[0].Overrides = nil
	})
	if _, err := scenario.Compile(input); err != nil {
		t.Fatalf("a zero-count SYN-only source was rejected: %v", err)
	}
}

// Nullable patch fields inherit; stream:null and source selectors on individual overrides retain strict rejection.
func TestSYNOnlyNullPatchFieldsAndOverrideModeRejection(t *testing.T) {
	input := exampleScenario()
	editInitialState(&input, func(state *scenario.StateConfig) {
		group := &state.Workload.ClientGroups[0]
		group.SourceMode = pointer(scenario.SourceSYNOnly)
		group.Overrides = []scenario.ClientOverride{{Index: 0}}
	})
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	withNullFields := strings.ReplaceAll(string(encoded), `"stream":{}`, `"stream":{"bytes":null,"activity":null}`)
	decoded, err := scenario.DecodeDocument([]byte(withNullFields))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scenario.Compile(decoded); err != nil {
		t.Fatalf("null workload patch fields did not inherit: %v", err)
	}
	for _, source := range []string{
		strings.Replace(string(encoded), `"stream":{}`, `"stream":null`, 1),
		strings.Replace(string(encoded), `"index":0`, `"index":0,"sourceMode":"tcp"`, 1),
	} {
		if _, err := scenario.DecodeDocument([]byte(source)); err == nil {
			t.Fatalf("strict stream/override shape was accepted: %s", source)
		}
	}
}

// A mode-only update affects future births and preserves the arrival plan and already resolved clients.
func TestSourceModeOnlyTimelineChangeKeepsArrivalsAndFrozenClientSettings(t *testing.T) {
	input := exampleScenario()
	input.Fixed.Workload.Defaults = scenario.StreamConfig{}
	future := input.States["0"]
	future.Workload.ClientGroups = append([]scenario.ClientGroup(nil), future.Workload.ClientGroups...)
	future.Workload.ClientGroups[0].SourceMode = pointer(scenario.SourceSYNOnly)
	input.States["1"] = future
	plan := compileTimeline(t, input)
	initial, err := plan.StateAt(0)
	if err != nil {
		t.Fatal(err)
	}
	born, err := initial.ClientGroups[0].Client(0)
	if err != nil {
		t.Fatal(err)
	}
	changes := plan.Transitions()
	if len(changes) != 1 || len(changes[0].ClientGroups.Updated) != 1 {
		t.Fatal("mode-only change did not produce a retained group update")
	}
	update := changes[0].ClientGroups.Updated[0]
	if !update.StreamChanged || update.ReplanArrivals || update.LinksChanged || update.Config.SourceMode != scenario.SourceSYNOnly {
		t.Fatalf("mode-only change replanned arrivals or lost future settings: %+v", update)
	}
	newClient, err := update.Config.Client(0)
	if err != nil || born.SourceMode != scenario.SourceTCP || newClient.SourceMode != scenario.SourceSYNOnly {
		t.Fatal("source change altered the previously resolved client or failed to reach future clients")
	}
	*future.Workload.ClientGroups[0].SourceMode = scenario.SourceTCP
	changes[0].ClientGroups.Updated[0].Config.SourceMode = scenario.SourceTCP
	if plan.Transitions()[0].ClientGroups.Updated[0].Config.SourceMode != scenario.SourceSYNOnly {
		t.Fatal("mutable input or a returned group update changed the compiled source mode")
	}
}
