package simulation

import (
	"load-balancer/engine"
	"load-balancer/internal/control-plane"
	"load-balancer/internal/host"
)

const (
	controlDecisionCPUWork host.WorkKind = iota + 1
	resourceCollectionCPUWork
)

const (
	clientArrivalEvent engine.EventKind = iota + 1
	cpuAvailabilityEvent
	backendAvailabilityEvent
	controlRequestEvent
	controlTickEvent
	resourceReportEvent
	configurationCommitEvent
	configurationResumeEvent
	controlProbeTickEvent
	controlProbeTimeoutEvent
)

func (group *runtimeClientGroup) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if kind != clientArrivalEvent || id == 0 || group.ArrivalEventID != id {
		return
	}
	group.ArrivalEventID = 0
	s := group.world
	if s.stopped {
		return
	}
	group.hasPendingArrivalGap = false
	index := group.NextIndex
	group.NextIndex++
	s.birthClient(group, index, group.AddressBase+index)
	s.planClientArrival(group, s.Now())
}

func (group *runtimeClientGroup) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if kind == clientArrivalEvent && group.ArrivalEventID == id {
		group.ArrivalEventID = 0
	}
}

func (current *cpuAvailabilityRuntime) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if kind != cpuAvailabilityEvent || id == 0 || current.event != id {
		return
	}
	current.event = 0
	s := current.world
	if s.stopped || s.cpuAvailability[current.id] != current {
		return
	}
	current.limited = !current.limited
	s.applyCPUCapacity(current)
	s.planCPUPhase(current)
}

func (current *cpuAvailabilityRuntime) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if kind == cpuAvailabilityEvent && current.event == id {
		current.event = 0
	}
}

func (current *backendAvailabilityRuntime) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if kind != backendAvailabilityEvent || id == 0 || current.event != id {
		return
	}
	current.event = 0
	s := current.world
	if s.stopped || s.backendAvailability[current.key] != current {
		return
	}
	current.down = !current.down
	s.applyBackendPhase(current)
	s.planBackendPhase(current)
}

func (current *backendAvailabilityRuntime) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if kind == backendAvailabilityEvent && current.event == id {
		current.event = 0
	}
}

func (current *controlPlaneRuntime) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 {
		return
	}
	switch kind {
	case controlRequestEvent:
		if current.request != id {
			return
		}
		current.request = 0
		s := current.world
		if s.stopped || s.controlPlane != current {
			return
		}
		accepted := s.lb.SubmitControlDecision(current, controlDecisionCPUWork, host.WorkToken{})
		if !accepted && s.controlPlane == current {
			current.pending = false
			s.controlSummary.CPUAdmissionDrops++
			s.recordControlGlobalHold(controlplane.ReasonDecisionCPURejected)
		}
	case controlTickEvent:
		if current.tick != id {
			return
		}
		current.tick = 0
		s := current.world
		if s.stopped || s.controlPlane != current {
			return
		}
		s.scheduleControlDecision(current)
		s.requestControlDecision()
	}
}

func (current *controlPlaneRuntime) HandleWork(_ host.WorkToken, kind host.WorkKind) {
	if kind == controlDecisionCPUWork && !current.world.stopped && current.world.controlPlane == current {
		current.world.completeControlDecision(current)
	}
}

func (current *controlPlaneRuntime) DiscardWork(host.WorkToken, host.WorkKind) {}

func (current *controlPlaneRuntime) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	switch kind {
	case controlRequestEvent:
		if current.request == id {
			current.request = 0
		}
	case controlTickEvent:
		if current.tick == id {
			current.tick = 0
		}
	}
}

func (current *backendResourceReports) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if kind != resourceReportEvent || id == 0 || current.tick != id {
		return
	}
	current.tick = 0
	s, backend := current.world, current.backend
	if s.stopped || !backend.present || backend.resourceReports != current {
		return
	}
	s.scheduleResourceReport(current)
	s.collectResourceReport(backend, current)
}

func (current *backendResourceReports) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if kind == resourceReportEvent && current.tick == id {
		current.tick = 0
	}
}

func (commit *configurationCommit) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 {
		return
	}
	switch kind {
	case configurationCommitEvent:
		if commit.commitEvent != id {
			return
		}
		commit.commitEvent = 0
		commit.world.commitConfiguration(commit)
	case configurationResumeEvent:
		if commit.resumeEvent != id {
			return
		}
		commit.resumeEvent = 0
		for _, change := range commit.hosts {
			change.prepared.Resume()
		}
	}
}

func (commit *configurationCommit) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	switch kind {
	case configurationCommitEvent:
		if commit.commitEvent == id {
			commit.commitEvent = 0
		}
	case configurationResumeEvent:
		if commit.resumeEvent == id {
			commit.resumeEvent = 0
		}
	}
}
