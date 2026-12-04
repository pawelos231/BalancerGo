// Package hosttest adapts callbacks to CPU work in tests.
// Production owners keep typed state and implement the receiver directly.
package hosttest

import "load-balancer/internal/host"

type action struct {
	callback func()
}

func (action *action) HandleWork(host.WorkToken, host.WorkKind) {
	callback := action.callback
	action.callback = nil
	callback()
}

func (action *action) DiscardWork(host.WorkToken, host.WorkKind) {
	action.callback = nil
}

func NewReceiver(callback func()) host.WorkReceiver {
	if callback == nil {
		panic("hosttest: callback must not be nil")
	}
	return &action{callback: callback}
}

type packetSubmitter interface {
	Submit(host.WorkReceiver, host.WorkKind, host.WorkToken) bool
}

type taskSubmitter interface {
	SubmitTask(host.WorkReceiver, host.WorkKind, host.WorkToken) bool
}

func Submit(cpu packetSubmitter, callback func()) bool {
	receiver := NewReceiver(callback)
	if !cpu.Submit(receiver, 0, host.WorkToken{}) {
		receiver.DiscardWork(host.WorkToken{}, 0)
		return false
	}
	return true
}

func Task(cpu taskSubmitter, callback func()) bool {
	receiver := NewReceiver(callback)
	if !cpu.SubmitTask(receiver, 0, host.WorkToken{}) {
		receiver.DiscardWork(host.WorkToken{}, 0)
		return false
	}
	return true
}
