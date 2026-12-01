package network

// ArrivalEventKind selects an operation owned by the receiver, such as a probe reply.
// Zero is reserved for TCP packet delivery; receivers define their own nonzero kinds.
type ArrivalEventKind uint8

// ArrivalReceiver handles a control message after its link transmission and travel.
// Its saved data must remain valid for every physical copy, including duplicates.
type ArrivalReceiver interface {
	HandleArrival(kind ArrivalEventKind, marked bool)
}

// ArrivalDelivery identifies an operation and the receiver that retains its data.
// For example, a probe receiver keeps the original backend and probe ID.
type ArrivalDelivery struct {
	Receiver ArrivalReceiver
	Kind     ArrivalEventKind
}

// setArrival checks a control delivery before it enters any queue.
func (arrival *packetArrival) setArrival(delivery ArrivalDelivery) {
	if delivery.Receiver == nil {
		panic("network: arrival receiver must not be nil")
	}
	if delivery.Kind == 0 {
		panic("network: arrival kind zero is reserved for packet delivery")
	}
	arrival.target.receiver = delivery.Receiver
	arrival.target.kind = delivery.Kind
}

// Callback adapters keep the convenience API out of each packet's stored target.
// Kind 1 is local to these adapters; other receivers can use it for another action.
const callbackArrivalKind ArrivalEventKind = 1

type arrivalCallback func()

func (callback arrivalCallback) HandleArrival(ArrivalEventKind, bool) { callback() }

type ecnArrivalCallback func(bool)

func (callback ecnArrivalCallback) HandleArrival(_ ArrivalEventKind, marked bool) {
	callback(marked)
}

// Leave a nil callback's receiver empty so normal admission still rejects it.
func callbackArrival(callback func()) packetArrival {
	var arrival packetArrival
	if callback != nil {
		arrival.target.receiver = arrivalCallback(callback)
	}
	arrival.target.kind = callbackArrivalKind
	return arrival
}

// The ECN adapter passes the final mark to the caller without storing another field.
func ecnCallbackArrival(callback func(bool)) packetArrival {
	var arrival packetArrival
	if callback != nil {
		arrival.target.receiver = ecnArrivalCallback(callback)
	}
	arrival.target.kind = callbackArrivalKind
	return arrival
}
