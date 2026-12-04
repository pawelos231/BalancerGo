package balancer

import "load-balancer/internal/host"

// SetHostConfig gives both directions one shared CPU pool before packets arrive.
func (lb *LoadBalancer) SetHostConfig(config host.Config) {
	if lb.closed {
		panic("balancer: host configuration must be set before traffic starts")
	}
	lb.cpu.SetConfig(config)
}

func (lb *LoadBalancer) HostStats() host.Stats { return lb.cpu.Stats() }

// SetAvailableCores changes only the packet-processing capacity owned by this LB.
func (lb *LoadBalancer) SetAvailableCores(cores int, enabled bool) {
	lb.cpu.SetAvailableCores(cores, enabled)
}

// PrepareHostConfig edits CPU limits while preserving packet work and counters.
func (lb *LoadBalancer) PrepareHostConfig(config host.Config) host.PreparedConfig {
	return lb.cpu.PrepareConfig(config)
}
