package receiver

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"time"

	"load-balancer/engine"
)

// ReceiverCallbacks connect TCP to its host without making TCP know about a backend.
// Admission reads current host limits; notifications update host observations immediately.
// Callbacks run synchronously and may stop the receiver or remove a connection.
type ReceiverCallbacks struct {
	Send               func(packetmodel.Packet)
	CanOpen            func() bool
	CanOpenOverflow    func() bool // Positive host confirmation that only the SYN backlog blocks admission.
	OnNewSYNRejected   func(packetmodel.Packet)
	CanEstablish       func() bool
	OnConnectionCounts func(active, halfOpen uint32)
	OnPayloadReceived  func(int)
	OnPeerFIN          func(lifetime time.Duration) // Time since SYN, measured at the first peer FIN.
}

// Receiver owns accepted TCP connections, their byte ranges and virtual timers.
// The host decides whether a packet reaches it and whether a reply can leave.
type Receiver struct {
	callbacks            ReceiverCallbacks
	ecnState             tcp.ECNState
	rtoConfig            tcp.RTOConfig
	synCookieKey         [32]byte
	delayedACKConfig     tcp.DelayedACKConfig
	ackState             tcp.ACKState
	synCookieStats       tcp.SYNCookieStats
	closeConfig          tcp.CloseConfig
	synCookieMode        tcp.SYNCookieMode
	engine               *engine.Engine
	connections          map[packetmodel.ClientKey]*receiveConnection
	connectionsByKeyRef  map[*packetmodel.ClientKey]*receiveConnection
	receivedPayloadBytes uint64
	synCookieEpoch       uint64

	halfOpenIdleTimeout    time.Duration
	establishedIdleTimeout time.Duration

	activeConnections   uint32
	halfOpenConnections uint32
	receiveBufferBytes  uint32
	windowScaling       bool
	stopped             bool
	trafficStarted      bool
	sackEnabled         bool
	hasSYNCookieKey     bool
}

func NewReceiver(e *engine.Engine, callbacks ReceiverCallbacks) *Receiver {
	if e == nil {
		panic("tcp: receiver requires an engine")
	}
	return &Receiver{
		engine:                 e,
		callbacks:              callbacks,
		connections:            make(map[packetmodel.ClientKey]*receiveConnection),
		connectionsByKeyRef:    make(map[*packetmodel.ClientKey]*receiveConnection),
		receiveBufferBytes:     tcp.DefaultReceiveBufferBytes,
		closeConfig:            tcp.DefaultCloseConfig(),
		rtoConfig:              tcp.DefaultRTOConfig(),
		delayedACKConfig:       tcp.DefaultDelayedACKConfig(),
		synCookieMode:          tcp.SYNCookiesOff,
		halfOpenIdleTimeout:    tcp.DefaultBackendHalfOpenIdleTimeout,
		establishedIdleTimeout: tcp.DefaultBackendEstablishedIdleTimeout,
	}
}

// connectionForKey keeps value-equal packet keys compatible without retaining aliases.
func (r *Receiver) connectionForKey(key *packetmodel.ClientKey) *receiveConnection {
	if key == nil {
		return nil
	}
	if conn := r.connectionsByKeyRef[key]; conn != nil {
		return conn
	}
	return r.connections[*key]
}

func (r *Receiver) isCurrentConnection(conn *receiveConnection) bool {
	return r.connectionsByKeyRef[conn.key] == conn
}

func (r *Receiver) registerConnection(conn *receiveConnection) {
	r.connections[*conn.key] = conn
	r.connectionsByKeyRef[conn.key] = conn
}

func (r *Receiver) removeConnection(conn *receiveConnection) {
	delete(r.connections, *conn.key)
	delete(r.connectionsByKeyRef, conn.key)
}

// SetReceiveBufferBytes sets each connection's capacity before any packet arrives.
func (r *Receiver) SetReceiveBufferBytes(capacity int) {
	maximum := tcp.DefaultReceiveBufferBytes
	if r.windowScaling {
		maximum = tcp.MaxReceiveBufferBytes
	}
	if capacity < 1 || capacity > maximum {
		panic("tcp: receive buffer exceeds the configured window scaling limit")
	}
	if r.trafficStarted || len(r.connections) != 0 {
		panic("tcp: receive buffer capacity must be set before traffic")
	}
	r.receiveBufferBytes = uint32(capacity)
}

// SetWindowScalingEnabled enables mutual SYN negotiation before traffic starts.
func (r *Receiver) SetWindowScalingEnabled(enabled bool) {
	if r.trafficStarted || len(r.connections) != 0 {
		panic("tcp: window scaling must be configured before traffic")
	}
	if !enabled && r.receiveBufferBytes > tcp.DefaultReceiveBufferBytes {
		panic("tcp: disabling window scaling requires a receive buffer at most 65535 bytes")
	}
	r.windowScaling = enabled
}

// Shutdown releases only this endpoint's state, without notifying remote peers.
func (r *Receiver) Shutdown() {
	if r.stopped {
		return
	}
	r.stopped = true
	r.ResetConnections()
}

// ResetConnections discards local flows and timers while preserving configuration and counters.
func (r *Receiver) ResetConnections() {
	r.invalidateSYNCookies()
	for key := range r.connections {
		r.ForgetConnection(key)
	}
}

func (r *Receiver) ReceivedPayloadBytes() uint64 {
	return r.receivedPayloadBytes
}

// notifyConnectionCounts runs at the same moment TCP reserves or releases a slot.
func (r *Receiver) notifyConnectionCounts() {
	if r.callbacks.OnConnectionCounts != nil {
		r.callbacks.OnConnectionCounts(r.activeConnections, r.halfOpenConnections)
	}
}

func (r *Receiver) recordPeerFIN(elapsed time.Duration) {
	if r.callbacks.OnPeerFIN != nil {
		r.callbacks.OnPeerFIN(elapsed)
	}
}

func (r *Receiver) emit(packet packetmodel.Packet) {
	if !r.stopped && r.callbacks.Send != nil {
		r.callbacks.Send(packet)
	}
}
