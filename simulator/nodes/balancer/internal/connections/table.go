package connections

import (
	"errors"
	"fmt"
	"time"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/balancer/internal/output"
	"load-balancer/nodes/client"
	"load-balancer/nodes/server"
)

// Registration groups the current packet path under one stable key address.
// Keeping the pointers together avoids separate tuple hashes for client, route
// and output during packet processing.
type Registration struct {
	Client     *client.Client
	Server     *server.Server
	Connection *State
	Output     *output.PacketOutput
}

// Table keeps endpoint registration separate from its current pinned route.
// The engine's owner goroutine alone may use or change the table.
type Table struct {
	clients       map[packetmodel.ClientKey]*client.Client
	byKeyRef      map[*packetmodel.ClientKey]Registration
	clientOrder   []*client.Client
	connTable     map[*server.Server][]*client.Client
	byKey         map[packetmodel.ClientKey]*server.Server
	states        map[packetmodel.ClientKey]*State
	clientOutputs map[packetmodel.ClientKey]*output.PacketOutput
}

func New() Table {
	return Table{
		clients:       make(map[packetmodel.ClientKey]*client.Client),
		byKeyRef:      make(map[*packetmodel.ClientKey]Registration),
		connTable:     make(map[*server.Server][]*client.Client),
		byKey:         make(map[packetmodel.ClientKey]*server.Server),
		states:        make(map[packetmodel.ClientKey]*State),
		clientOutputs: make(map[packetmodel.ClientKey]*output.PacketOutput),
	}
}

// AddClient replaces an idle registration while preserving registration order.
// A pinned route rejects replacement without changing any existing indexes.
func (table *Table) AddClient(cl *client.Client, destination *output.PacketOutput) error {
	if cl == nil || cl.IsTerminated() || !destination.ValidFor(output.ToClient) {
		return errors.New("balancer: cannot add client")
	}

	key := cl.Key()
	if table.byKey[key] != nil {
		return fmt.Errorf("balancer: duplicate client key: %v", key)
	}
	previous := table.clients[key]
	if previous != nil {
		// Pending deliveries from the replaced instance must fail immediately.
		delete(table.byKeyRef, previous.KeyRef())
	}
	table.clients[key] = cl
	table.byKeyRef[cl.KeyRef()] = Registration{
		Client: cl, Server: table.byKey[key], Connection: table.states[key],
	}
	table.SetClientOutput(key, destination)
	if previous != nil {
		for i, existing := range table.clientOrder {
			if existing == previous {
				table.clientOrder[i] = cl
				return nil
			}
		}
	}
	table.clientOrder = append(table.clientOrder, cl)
	return nil
}

// HasClient checks the exact instance using a pointer hash instead of its tuple.
func (table *Table) HasClient(cl *client.Client) bool {
	return cl != nil && table.byKeyRef[cl.KeyRef()].Client == cl
}

func (table *Table) GetClient(key packetmodel.ClientKey) *client.Client { return table.clients[key] }

// GetClientByKeyRef also resolves foreign key copies by value.
func (table *Table) GetClientByKeyRef(key *packetmodel.ClientKey) *client.Client {
	if key == nil {
		return nil
	}
	if registration := table.byKeyRef[key]; registration.Client != nil {
		return registration.Client
	}
	return table.clients[*key]
}

// RegistrationForKey uses the sender's key address for ordinary packet traffic.
// Equal keys stored elsewhere fall back by value; their addresses are not cached.
func (table *Table) RegistrationForKey(key *packetmodel.ClientKey) Registration {
	if key == nil {
		return Registration{}
	}
	registration := table.byKeyRef[key]
	if registration.Client != nil {
		return registration
	}
	if cl := table.clients[*key]; cl != nil {
		return table.byKeyRef[cl.KeyRef()]
	}

	// Route may pin an unregistered client. Keep its value-keyed state without
	// registering that client or changing packet CPU admission.
	return Registration{
		Server: table.byKey[*key], Connection: table.states[*key],
		Output: table.clientOutputs[*key],
	}
}

// RegisteredClient validates the exact instance and returns its current route.
func (table *Table) RegisteredClient(cl *client.Client) (Registration, bool) {
	if cl == nil {
		return Registration{}, false
	}
	registration := table.byKeyRef[cl.KeyRef()]
	return registration, registration.Client == cl
}

// SetClientOutput updates value lookup and the current packet path together.
// Already delayed packets retain their captured output.
func (table *Table) SetClientOutput(key packetmodel.ClientKey, destination *output.PacketOutput) {
	table.clientOutputs[key] = destination
	if cl := table.clients[key]; cl != nil {
		ref := cl.KeyRef()
		registration := table.byKeyRef[ref]
		registration.Output = destination
		table.byKeyRef[ref] = registration
	}
}

// Pin reserves a new mapping before observers or another backend choice can run.
// The caller chooses the backend and checks that this key is not already pinned.
// The supplied instance may be unregistered or share a registered client's key.
func (table *Table) Pin(cl *client.Client, backend *server.Server, now time.Duration) *State {
	key := cl.Key()
	table.connTable[backend] = append(table.connTable[backend], cl)
	table.byKey[key] = backend
	connection := &State{LastActivity: now, Phase: HalfOpen}
	table.states[key] = connection
	table.updateRegisteredRoute(key, backend, connection)
	return connection
}

// Forget releases the mapping and returns its former backend for output cleanup.
// Backend membership and outgoing backend queues belong to the caller.
func (table *Table) Forget(key packetmodel.ClientKey) *server.Server {
	cl := table.clients[key]
	backend := table.byKey[key]
	if backend != nil {
		list := table.connTable[backend]
		for i, entry := range list {
			if entry == cl {
				copy(list[i:], list[i+1:])
				list[len(list)-1] = nil
				table.connTable[backend] = list[:len(list)-1]
				break
			}
		}
	}
	delete(table.byKey, key)
	delete(table.states, key)
	table.updateRegisteredRoute(key, nil, nil)
	return backend
}

// updateRegisteredRoute publishes the mapping before observers can reenter.
// Unregistered Route callers retain only their existing value-keyed mapping.
func (table *Table) updateRegisteredRoute(key packetmodel.ClientKey, backend *server.Server, connection *State) {
	if cl := table.clients[key]; cl != nil {
		ref := cl.KeyRef()
		registration := table.byKeyRef[ref]
		registration.Server = backend
		registration.Connection = connection
		table.byKeyRef[ref] = registration
	}
}

func (table *Table) Count(backend *server.Server) int { return len(table.connTable[backend]) }

// DropEmptyBackend releases an empty list after its backend has been retired.
func (table *Table) DropEmptyBackend(backend *server.Server) {
	if len(table.connTable[backend]) == 0 {
		delete(table.connTable, backend)
	}
}

// ClearRoutes leaves registered endpoints and their outgoing queues intact.
func (table *Table) ClearRoutes() {
	clear(table.connTable)
	clear(table.byKey)
	clear(table.states)
	for ref, registration := range table.byKeyRef {
		registration.Server = nil
		registration.Connection = nil
		table.byKeyRef[ref] = registration
	}
}

// Clear releases all registrations, outputs and pinned routes.
func (table *Table) Clear() {
	table.ClearRoutes()
	clear(table.clients)
	clear(table.byKeyRef)
	clear(table.clientOutputs)
	table.clientOrder = nil
}

func (table *Table) Connection(key packetmodel.ClientKey) *State { return table.states[key] }

func (table *Table) Backend(key packetmodel.ClientKey) *server.Server { return table.byKey[key] }

func (table *Table) ClientOutput(key packetmodel.ClientKey) *output.PacketOutput {
	return table.clientOutputs[key]
}

// Reference reads only the pointer-key index, without a tuple fallback.
func (table *Table) Reference(key *packetmodel.ClientKey) Registration { return table.byKeyRef[key] }

// RegisteredClients exposes registration order for owner-side cleanup.
// The returned slice is read-only and remains valid only until the table changes.
func (table *Table) RegisteredClients() []*client.Client { return table.clientOrder }

// Snapshot detaches the map and its lists while preserving endpoint pointers.
func (table *Table) Snapshot() map[*server.Server][]*client.Client {
	result := make(map[*server.Server][]*client.Client, len(table.connTable))
	for backend, clients := range table.connTable {
		result[backend] = append([]*client.Client(nil), clients...)
	}
	return result
}

// VisitRoutes preserves backend order and each backend's connection order.
func (table *Table) VisitRoutes(backends []*server.Server, visit func(string, packetmodel.ClientKey)) {
	for _, backend := range backends {
		for _, cl := range table.connTable[backend] {
			visit(backend.ID, cl.Key())
		}
	}
}

func (table *Table) ClientCount() int    { return len(table.clients) }
func (table *Table) RouteCount() int     { return len(table.byKey) }
func (table *Table) StateCount() int     { return len(table.states) }
func (table *Table) OutputCount() int    { return len(table.clientOutputs) }
func (table *Table) ReferenceCount() int { return len(table.byKeyRef) }
func (table *Table) BackendCount() int   { return len(table.connTable) }
