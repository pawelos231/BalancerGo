package network

import "load-balancer/model"

// PacketOwner identifies the original endpoint instance retained by a delivery.
type PacketOwner = model.PacketOwner

// PacketReceiver receives an immutable packet and its final CE mark separately.
// The receiver applies the mark to its local packet copy.
type PacketReceiver interface {
	DeliverPacket(packet *model.Packet, owner PacketOwner, marked bool)
}

// PacketDelivery carries one hop's packet and its existing endpoint instances.
// Packet must be nonnil and remain immutable after submission.
// Owner may be nil when the receiver already retains the original client.
type PacketDelivery struct {
	Receiver PacketReceiver
	Owner    PacketOwner
	Packet   *model.Packet
}

// PacketTransmitter is a queue that accepts packets and their delivery targets.
// Links, shared inputs and LB outputs all provide this admission method.
type PacketTransmitter interface {
	TransmitDelivery(int, ECNState, PacketDelivery) bool
}

// TransmitPacket enqueues the same read-only packet with its current ECN marking.
// The receiver runs after transmission and travel, rather than during admission.
func TransmitPacket(
	link PacketTransmitter,
	packet *model.Packet,
	receiver PacketReceiver,
	owner PacketOwner,
) bool {
	state := Capable
	switch packet.ECN.Codepoint {
	case model.NotECT:
		state = NotCapable
	case model.CE:
		state = AlreadyMarked
	}

	return link.TransmitDelivery(packet.WireSize(), state, PacketDelivery{
		Packet:   packet,
		Receiver: receiver,
		Owner:    owner,
	})
}

// packetArrival shares queue admission between callbacks and packet deliveries.
type packetArrival struct {
	target packetArrivalTarget
	packet *model.Packet
}

// packetArrivalTarget keeps the action and congestion mark for one physical copy.
type packetArrivalTarget struct {
	receiver     PacketReceiver
	owner        PacketOwner
	onArrival    func()
	onArrivalECN func(bool)
	input        *Input
	marked       bool
}

// setDelivery initializes a zero-valued arrival with a validated delivery.
func (arrival *packetArrival) setDelivery(delivery PacketDelivery) {
	if delivery.Packet == nil {
		panic("network: packet must not be nil")
	}
	if delivery.Receiver == nil {
		panic("network: packet receiver must not be nil")
	}
	arrival.packet = delivery.Packet
	arrival.target.receiver = delivery.Receiver
	arrival.target.owner = delivery.Owner
}

func (arrival *packetArrival) validate() {
	if arrival.target.receiver == nil && arrival.target.onArrival == nil && arrival.target.onArrivalECN == nil {
		panic("network: arrival callback must not be nil")
	}
}

func (target packetArrivalTarget) deliver(packet *model.Packet, sizeBytes int) {
	if target.input != nil {
		target.input.stats.TravellingPackets--
		target.input.stats.DeliveredPackets++
		target.input.stats.DeliveredBytes += uint64(sizeBytes)
	}
	if target.receiver != nil {
		target.receiver.DeliverPacket(packet, target.owner, target.marked)
	} else if target.onArrivalECN != nil {
		target.onArrivalECN(target.marked)
	} else {
		target.onArrival()
	}
}
