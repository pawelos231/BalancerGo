package scenario_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

type presetBaseline struct {
	BaselineRevision string                       `json:"baselineRevision"`
	Presets          map[string]presetFingerprint `json:"presets"`
}

type presetFingerprint struct {
	NormalizedSHA256      string  `json:"normalizedSha256"`
	SelectorsSHA256       string  `json:"selectorsSha256"`
	OriginalPlaybackSpeed float64 `json:"originalPlaybackSpeed"`
}

// The fixture was frozen from the actual UI factories at 72ba400, before their
// replacement with language sources. Compare its original fields and check current defaults.
func TestPresetSourcesPreserveNativeConfiguration(t *testing.T) {
	fixturePath := filepath.Join("..", "..", "fixtures", "preset-normalized-baseline.json")
	document, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	var baseline presetBaseline
	if err := json.Unmarshal(document, &baseline); err != nil {
		t.Fatal(err)
	}
	if baseline.BaselineRevision != "72ba400" || len(baseline.Presets) != 37 {
		t.Fatalf("expected the 37 presets frozen at 72ba400, got revision %q and %d presets", baseline.BaselineRevision, len(baseline.Presets))
	}

	root := filepath.Join("..", "..", "..", "..", "..", "..", "..")
	ids := make([]string, 0, len(baseline.Presets))
	for id := range baseline.Presets {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	// A source added or removed from the catalog needs an explicit parity decision.
	sourcePaths, err := filepath.Glob(filepath.Join(root, "visualizer", "src", "scenarios", "presets", "sources", "*.lb"))
	if err != nil {
		t.Fatal(err)
	}
	sourceIDs := make([]string, 0, len(sourcePaths))
	for _, path := range sourcePaths {
		sourceIDs = append(sourceIDs, strings.TrimSuffix(filepath.Base(path), ".lb"))
	}
	sort.Strings(sourceIDs)
	if !reflect.DeepEqual(sourceIDs, ids) {
		t.Fatalf("preset source IDs differ from the frozen baseline:\n sources: %v\n baseline: %v", sourceIDs, ids)
	}

	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			document, err := os.ReadFile(filepath.Join(root, "examples", "scenarios", id+".json"))
			if err != nil {
				t.Fatal(err)
			}
			input, err := scenario.DecodeDocument(document)
			if err != nil {
				t.Fatal(err)
			}
			if input.Fixed.Execution.Speed != 0 {
				t.Fatal("preset playback must run without pacing by default")
			}
			resolved, err := scenario.Normalize(input)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := scenario.EncodeNormalizedDocument(resolved)
			if err != nil {
				t.Fatal(err)
			}
			expected := baseline.Presets[id]
			historicalShape := originalPresetShape(t, encoded, expected.OriginalPlaybackSpeed)
			if actual := presetSHA256(historicalShape); actual != expected.NormalizedSHA256 {
				t.Errorf("complete normalized configuration changed from %s: SHA256 %s, want %s", baseline.BaselineRevision, actual, expected.NormalizedSHA256)
			}

			// Normalization resolves profiles and patches. Preserve their native
			// selectors separately so equivalent numbers cannot hide their loss.
			selectors, err := presetSelectors(input)
			if err != nil {
				t.Fatal(err)
			}
			if actual := presetSHA256(selectors); actual != expected.SelectorsSHA256 {
				t.Errorf("native profiles, network selectors or stream patches changed from %s: SHA256 %s, want %s", baseline.BaselineRevision, actual, expected.SelectorsSHA256)
			}
		})
	}
}

// Check current defaults before projecting documented migrations to the frozen format.
func originalPresetShape(t *testing.T, document []byte, originalSpeed float64) []byte {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.UseNumber()
	var object map[string]any
	if err := decoder.Decode(&object); err != nil {
		t.Fatal(err)
	}

	fixed := object["fixed"].(map[string]any)
	rto := fixed["tcp"].(map[string]any)["rto"].(map[string]any)
	if rto["minimumTimeoutNanoseconds"] != json.Number("1000000000") {
		t.Fatalf("preset minimum TCP RTO = %v, want 1 s", rto["minimumTimeoutNanoseconds"])
	}
	// The default minimum is now 1 s. Preserve the historical 200 ms value only
	// for the frozen hash, after verifying the preset uses the migrated default.
	rto["minimumTimeoutNanoseconds"] = json.Number("200000000")
	balancer := fixed["loadBalancer"].(map[string]any)
	if balancer["egressPolicy"] != "fifo" {
		t.Fatal("a historical preset changed its default TX policy")
	}
	delete(balancer, "egressPolicy")
	// Playback now defaults to zero. Keep the original speed only for the frozen hash.
	// Other network, TCP and workload settings still have to match the old experiment.
	fixed["execution"].(map[string]any)["speed"] = originalSpeed
	baseWeights := fixed["baseWeights"].(map[string]any)
	if len(baseWeights) != 1 || baseWeights["policy"] != "manual" {
		t.Fatal("a historical preset changed its default weight policy")
	}
	// The frozen format predates both the former weights block and its new name.
	delete(fixed, "baseWeights")
	control := fixed["controlPlane"].(map[string]any)
	if len(control) != 5 || control["policy"] != "static" || control["decisionClock"] != "virtual" ||
		control["reportIntervalNanoseconds"] != json.Number("1000000000") ||
		control["decisionIntervalNanoseconds"] != json.Number("0") ||
		control["freshnessWindowNanoseconds"] != json.Number("5000000000") {
		t.Fatal("a historical preset changed its default control-plane settings")
	}
	delete(fixed, "controlPlane")
	health := fixed["healthChecks"].(map[string]any)
	if len(health) != 4 || health["intervalNanoseconds"] != json.Number("2000000000") ||
		health["timeoutNanoseconds"] != json.Number("1000000000") ||
		health["failureThreshold"] != json.Number("3") || health["successThreshold"] != json.Number("2") {
		t.Fatal("a historical preset changed its default health-check policy")
	}
	delete(fixed, "healthChecks")
	for _, item := range object["states"].([]any) {
		state := item.(map[string]any)
		for _, item := range state["clientGroups"].([]any) {
			group := item.(map[string]any)
			if group["sourceMode"] != "tcp" {
				t.Fatal("a historical preset changed its default client source mode")
			}
			delete(group, "sourceMode")
		}
		for _, item := range state["backends"].([]any) {
			backend := item.(map[string]any)
			protection := backend["protection"].(map[string]any)
			rateLimits := protection["rateLimits"].(map[string]any)
			if len(protection) != 3 || protection["synCookies"] != "off" ||
				protection["handshakeLimit"] != json.Number("100") ||
				len(rateLimits) != 2 || rateLimits["ip"] != nil || rateLimits["global"] != nil {
				t.Fatal("a historical preset changed backend admission defaults")
			}
			delete(backend, "protection")
			if backend["weight"] != json.Number("1") || backend["weightDeclared"] != false {
				t.Fatal("a historical preset acquired an explicit or nondefault backend weight")
			}
			if backend["baseWeight"] != json.Number("1") || backend["capacity"] != nil {
				t.Fatal("a historical manual preset acquired a computed capacity or a different effective weight")
			}
			delete(backend, "weight")
			delete(backend, "weightDeclared")
			delete(backend, "baseWeight")
		}
	}
	encoded, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func presetSHA256(document []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(document))
}

// Keep this projection small: the complete normalized hash already covers
// numeric settings, identities, membership, ordering and timeline timestamps.
func presetSelectors(input models.Scenario) ([]byte, error) {
	states := make(map[string]any, len(input.States))
	for at, state := range input.States {
		backends := make([]map[string]any, 0, len(state.Resources.Backends))
		for _, backend := range state.Resources.Backends {
			backends = append(backends, map[string]any{"id": backend.ID, "network": backend.Network})
		}
		groups := make([]map[string]any, 0, len(state.Workload.ClientGroups))
		for _, group := range state.Workload.ClientGroups {
			overrides := make([]map[string]any, 0, len(group.Overrides))
			for _, override := range group.Overrides {
				overrides = append(overrides, map[string]any{
					"index": override.Index, "network": override.Network, "stream": override.Stream,
				})
			}
			groups = append(groups, map[string]any{
				"id": group.ID, "network": group.Network, "stream": group.Stream, "overrides": overrides,
			})
		}
		states[at] = map[string]any{"backends": backends, "clientGroups": groups}
	}
	return json.Marshal(map[string]any{"network": input.Fixed.Network, "states": states})
}
