package models

import "encoding/json"

const DefaultNetworkQueueCapacity = 1024

// Only presence matters here: the strict document decoder already checked values.
// A raw token preserves the difference between an omitted queue and queueCapacity: 0.
type documentQueuePresence struct {
	QueueCapacity json.RawMessage `json:"queueCapacity"`
}

type documentStateQueues struct {
	Resources struct {
		LoadBalancer struct {
			Ingress documentQueuePresence `json:"ingress"`
		} `json:"loadBalancer"`
	} `json:"resources"`
}

// resolveDocumentQueues fills missing network queues before ordinary normalization.
// For example, defaults=256 and an omitted ingress queue resolve to 256; explicit 0 stays 0.
func resolveDocumentQueues(data []byte, input *Scenario) error {
	var presence struct {
		Fixed struct {
			Network struct {
				Defaults documentQueuePresence `json:"defaults"`
			} `json:"network"`
		} `json:"fixed"`
		States map[string]documentStateQueues `json:"states"`
	}
	if err := json.Unmarshal(data, &presence); err != nil {
		return err
	}

	defaults := &input.Fixed.Network.Defaults
	if len(presence.Fixed.Network.Defaults.QueueCapacity) == 0 {
		defaults.QueueCapacity = DefaultNetworkQueueCapacity
	}

	for at, state := range input.States {
		if len(presence.States[at].Resources.LoadBalancer.Ingress.QueueCapacity) == 0 {
			state.Resources.LoadBalancer.Ingress.QueueCapacity = defaults.QueueCapacity
			input.States[at] = state
		}
	}
	return nil
}
