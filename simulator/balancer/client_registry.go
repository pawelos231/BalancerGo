package balancer

import (
	"load-balancer/client"
	"load-balancer/model"
	"load-balancer/server"
)

// clientRegistration groups the current packet path under one stable key address.
// Keeping the pointers together avoids separate tuple hashes for client, route and output.
type clientRegistration struct {
	client     *client.Client
	server     *server.Server
	connection *connectionState
	output     *PacketOutput
}

// registrationForKey uses the sender's key address for ordinary packet traffic.
// Equal keys in separate storage fall back by value; their addresses are not cached.
func (lb *LoadBalancer) registrationForKey(key *model.ClientKey) clientRegistration {
	if key == nil {
		return clientRegistration{}
	}
	registration := lb.clientsByKeyRef[key]
	if registration.client != nil {
		return registration
	}
	if cl := lb.clients[*key]; cl != nil {
		return lb.clientsByKeyRef[cl.KeyRef()]
	}

	// Route also accepts unregistered clients. Retain its value-keyed state without
	// accidentally registering that client or skipping the existing CPU admission.
	return clientRegistration{
		server:     lb.byKey[*key],
		connection: lb.connections[*key],
		output:     lb.clientOutputs[*key],
	}
}

// registeredClient validates the exact instance and returns its current route.
// A queued packet from a replaced client cannot borrow the replacement's mapping.
func (lb *LoadBalancer) registeredClient(cl *client.Client) (clientRegistration, bool) {
	if lb.closed || cl == nil {
		return clientRegistration{}, false
	}
	registration := lb.clientsByKeyRef[cl.KeyRef()]
	return registration, registration.client == cl
}

// GetClientByKeyRef avoids copying the tuple carried by a normal reply packet.
// Foreign key copies still resolve to the same registered client by value.
func (lb *LoadBalancer) GetClientByKeyRef(key *model.ClientKey) *client.Client {
	if key == nil {
		return nil
	}
	if registration := lb.clientsByKeyRef[key]; registration.client != nil {
		return registration.client
	}
	return lb.clients[*key]
}

// setClientOutput keeps value-based lookup and the current packet path in sync.
// Already delayed packets retain their captured output, just as before.
func (lb *LoadBalancer) setClientOutput(key model.ClientKey, output *PacketOutput) {
	lb.clientOutputs[key] = output
	if cl := lb.clients[key]; cl != nil {
		ref := cl.KeyRef()
		registration := lb.clientsByKeyRef[ref]
		registration.output = output
		lb.clientsByKeyRef[ref] = registration
	}
}

// updateRegisteredRoute publishes the mapping before observers can reenter the LB.
// Unregistered Route callers keep only their existing value-keyed mapping.
func (lb *LoadBalancer) updateRegisteredRoute(
	key model.ClientKey,
	backend *server.Server,
	connection *connectionState,
) {
	if cl := lb.clients[key]; cl != nil {
		ref := cl.KeyRef()
		registration := lb.clientsByKeyRef[ref]
		registration.server = backend
		registration.connection = connection
		lb.clientsByKeyRef[ref] = registration
	}
}
