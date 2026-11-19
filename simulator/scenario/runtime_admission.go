package scenario

import (
	"encoding/json"
	"fmt"
)

// Shared declarations arrive before their runtime integrations. Reject pending
// bindings explicitly until their respective stage wires them into the world.
func validateImplementedRuntimeBindings(input Scenario) error {
	data, err := json.Marshal(input)
	if err != nil {
		return err
	}
	var document any
	if err := json.Unmarshal(data, &document); err != nil {
		return err
	}
	stages := map[string]int{
		"clientGapProfile": 16, "bytesProfile": 17, "packetGapProfile": 18,
		"activity": 18, "packetTravelTimeProfile": 19, "initialProfileSelection": 20,
		"bandwidthProcess": 22, "lossProcess": 23, "holdOpenNanoseconds": 25,
		"holdOpenProfile": 25, "disconnectAfterNanoseconds": 26,
		"disconnectAfterProfile": 26, "duplication": 27,
	}
	var active func(any) bool
	active = func(value any) bool {
		switch value := value.(type) {
		case nil:
			return false
		case string:
			return value != ""
		case float64:
			return value != 0
		case bool:
			return value
		case map[string]any:
			for _, child := range value {
				if active(child) {
					return true
				}
			}
			return false
		case []any:
			return len(value) != 0
		}
		return true
	}
	var visit func(any, string, string) error
	visit = func(value any, location, parent string) error {
		switch value := value.(type) {
		case map[string]any:
			for key, child := range value {
				if key == "randomProfiles" {
					continue
				}
				required := stages[key]
				if key == "availability" {
					required = 24
					if parent == "host" {
						required = 21
					}
				}
				if required > 15 && active(child) {
					return fmt.Errorf("%s.%s: runtime binding is not available until E5.%d", location, key, required)
				}
				if err := visit(child, location+"."+key, key); err != nil {
					return err
				}
			}
		case []any:
			for index, child := range value {
				if err := visit(child, fmt.Sprintf("%s[%d]", location, index), parent); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return visit(document, "scenario", "")
}
