package model_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"load-balancer/model"
)

// For example, an internal FIN_WAIT_1 byte still appears as "finWait1" in JSON.
// Include the unset zero value so an absent state never turns into "closed".
func TestTCPStateKeepsReadableNames(t *testing.T) {
	for _, example := range []struct {
		state model.TCPState
		name  string
	}{
		{0, ""},
		{model.TCPClosed, "closed"},
		{model.TCPSynSent, "synSent"},
		{model.TCPSynReceived, "synReceived"},
		{model.TCPEstablished, "established"},
		{model.TCPFinWait1, "finWait1"},
		{model.TCPFinWait2, "finWait2"},
		{model.TCPCloseWait, "closeWait"},
		{model.TCPClosing, "closing"},
		{model.TCPLastAck, "lastAck"},
		{model.TCPTimeWait, "timeWait"},
	} {
		if example.state.String() != example.name || fmt.Sprintf("%s", example.state) != example.name {
			t.Fatalf("state %d lost its readable name %q", example.state, example.name)
		}

		// Check the state inside its real containing type, not just on its own.
		original := model.CloseState{State: example.state}
		encoded, err := json.Marshal(original)
		if err != nil {
			t.Fatal(err)
		}
		var names struct{ State string }
		if err := json.Unmarshal(encoded, &names); err != nil || names.State != example.name {
			t.Fatalf("state JSON=%s, err=%v", encoded, err)
		}

		var decoded model.CloseState
		if err := json.Unmarshal(encoded, &decoded); err != nil || decoded != original {
			t.Fatalf("state did not round-trip: JSON=%s, decoded=%+v, err=%v", encoded, decoded, err)
		}
	}
}

// The compact representation must not make numeric JSON part of the public contract.
// A rejected value leaves the previous established state untouched.
func TestTCPStateJSONRejectsInvalidValues(t *testing.T) {
	for _, encoded := range []string{`"unknown"`, `"ESTABLISHED"`, `1`, `255`, `true`, `{}`} {
		state := model.TCPEstablished
		if err := json.Unmarshal([]byte(encoded), &state); err == nil || state != model.TCPEstablished {
			t.Fatalf("input %s changed state to %v, err=%v", encoded, state, err)
		}
	}

	if _, err := json.Marshal(model.TCPState(255)); err == nil {
		t.Fatal("an invalid internal state was serialized")
	}
}

// Match the old string behavior: null keeps an existing state; "" clears it.
func TestTCPStateJSONPreservesNullAndEmptyNames(t *testing.T) {
	state := model.TCPEstablished
	if err := json.Unmarshal([]byte(`null`), &state); err != nil || state != model.TCPEstablished {
		t.Fatalf("null changed state to %v, err=%v", state, err)
	}

	if err := json.Unmarshal([]byte(`""`), &state); err != nil || state != 0 {
		t.Fatalf("empty name did not clear the state: state=%v, err=%v", state, err)
	}
}
