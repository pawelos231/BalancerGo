package balancer

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/balancer/internal/connections"
	"load-balancer/nodes/client"
)

// TimeoutConfig chooses how long each kind of idle mapping stays in the LB.
// Zero disables cleanup for that phase; these limits are independent of endpoint TCP.
type TimeoutConfig = connections.TimeoutConfig

// PreparedTimeoutConfig binds checked cleanup limits without changing mapping ages.
type PreparedTimeoutConfig struct {
	config TimeoutConfig
	lb     *LoadBalancer
}

// PrepareMappingTimeouts checks limits before a timeline starts executing.
func (lb *LoadBalancer) PrepareMappingTimeouts(config TimeoutConfig) PreparedTimeoutConfig {
	validLimits := config.HalfOpen >= 0 && config.Established >= 0 &&
		config.Closing >= 0 && config.Reset >= 0

	if !validLimits {
		panic("balancer: mapping timeouts must be nonnegative")
	}
	return PreparedTimeoutConfig{lb: lb, config: config}
}

// Apply installs limits for the next normal sweep, leaving current mappings intact.
func (update PreparedTimeoutConfig) Apply() {
	update.lb.timeouts = update.config
}

// SetMappingTimeouts changes cleanup limits without running cleanup immediately.
func (lb *LoadBalancer) SetMappingTimeouts(config TimeoutConfig) {
	lb.PrepareMappingTimeouts(config).Apply()
}

// GetClientByKeyRef uses the sender's stable key address, with a value fallback.
func (lb *LoadBalancer) GetClientByKeyRef(key *packetmodel.ClientKey) *client.Client {
	return lb.connections.GetClientByKeyRef(key)
}
