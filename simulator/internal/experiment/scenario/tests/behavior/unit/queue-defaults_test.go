package scenario_test

import (
	"encoding/json"
	"testing"

	"load-balancer/internal/experiment/scenario"
)

// Native JSON may omit queue capacity, but an explicit zero means no waiting slots.
func TestDocumentQueuesInheritWithoutReplacingExplicitZero(t *testing.T) {
	cases := []struct {
		name    string
		global  *int
		ingress *int
		want    int
	}{
		{name: "built-in default", want: 1024},
		{name: "inherit 256", global: pointer(256), want: 256},
		{name: "local override", global: pointer(256), ingress: pointer(64), want: 64},
		{name: "local zero", global: pointer(256), ingress: pointer(0), want: 0},
		{name: "inherited zero", global: pointer(0), want: 0},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			// Start from a complete valid document, then omit only the queue fields.
			encoded, err := json.Marshal(exampleScenario())
			if err != nil {
				t.Fatal(err)
			}
			document := documentObject(t, encoded)
			fixed := document["fixed"].(map[string]any)
			defaults := fixed["network"].(map[string]any)["defaults"].(map[string]any)
			state := document["states"].(map[string]any)["0"].(map[string]any)
			lb := state["resources"].(map[string]any)["loadBalancer"].(map[string]any)
			ingress := lb["ingress"].(map[string]any)
			setQueue := func(object map[string]any, value *int) {
				delete(object, "queueCapacity")
				if value != nil {
					object["queueCapacity"] = *value
				}
			}
			setQueue(defaults, item.global)
			setQueue(ingress, item.ingress)

			data, err := json.Marshal(document)
			if err != nil {
				t.Fatal(err)
			}
			input, err := scenario.DecodeDocument(data)
			if err != nil {
				t.Fatal(err)
			}
			resolved, err := scenario.Normalize(input)
			if err != nil {
				t.Fatal(err)
			}

			lbConfig := resolved.States[0].LoadBalancer
			if lbConfig.Ingress.QueueCapacity != item.want {
				t.Fatalf("ingress waiting slots = %d, want %d", lbConfig.Ingress.QueueCapacity, item.want)
			}
			if lbConfig.Host.QueueCapacity != 1024 {
				t.Fatal("network defaults changed the independent CPU waiting queue")
			}
			if lbConfig.Ingress.PacketTravelTime != 0 {
				t.Fatal("queue inheritance also changed independent ingress travel")
			}
		})
	}
}
